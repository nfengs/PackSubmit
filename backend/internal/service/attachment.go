package service

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"

	"packsubmit/internal/model"
	"packsubmit/internal/pkg/auth"
	"packsubmit/internal/pkg/resp"
	"packsubmit/internal/pkg/ulidx"
)

const maxFileSize = 10 << 20

var allowedExt = map[string]struct{}{
	"pdf": {}, "dwg": {}, "xlsx": {}, "docx": {},
	"png": {}, "jpg": {}, "jpeg": {}, "webp": {}, "gif": {}, "bmp": {}, "tif": {}, "tiff": {},
}

var imageExt = map[string]struct{}{
	"png": {}, "jpg": {}, "jpeg": {}, "webp": {}, "gif": {}, "bmp": {}, "tif": {}, "tiff": {},
}

type AttachmentService struct {
	DB       *gorm.DB
	Root     string
	OpenList *OpenListClient
}

func NewAttachmentService(db *gorm.DB, root string, openlist *OpenListClient) *AttachmentService {
	return &AttachmentService{DB: db, Root: root, OpenList: openlist}
}

// exists 统一判断物理文件是否仍存在（OpenList 或本地磁盘）
func (s *AttachmentService) exists(filePath string) bool {
	if filePath == "" {
		return false
	}

	if s.OpenList.Enabled() {
		return s.OpenList.Exists(filePath)
	}

	abs, err := s.Absolute(filePath)
	if err != nil {
		return false
	}

	info, err := os.Stat(abs)

	return err == nil && !info.IsDir()
}

// RemoteURL 返回 OpenList 临时签名直链；本地模式返回空串
func (s *AttachmentService) RemoteURL(attachment *model.Attachment) (string, error) {
	if attachment == nil || !s.OpenList.Enabled() || attachment.FilePath == "" {
		return "", nil
	}

	info, err := s.OpenList.Get(attachment.FilePath)
	if err != nil {
		return "", err
	}

	if info.RawURL != "" {
		return info.RawURL, nil
	}

	return s.OpenList.PublicURL(attachment.FilePath), nil
}

// Content 读取附件内容；在线预览需要服务端取回签名文件后按 MIME 内联输出
func (s *AttachmentService) Content(attachment *model.Attachment, abs string) ([]byte, error) {
	if s.OpenList.Enabled() {
		return s.OpenList.Download(attachment.FilePath)
	}

	return os.ReadFile(abs)
}

// Absolute 把相对路径解析为绝对路径，并限制在附件根目录内
func (s *AttachmentService) Absolute(rel string) (string, error) {
	rel = strings.TrimSpace(rel)

	if rel == "" || strings.Contains(rel, "..") || filepath.IsAbs(rel) {
		return "", resp.Biz("附件路径不合法")
	}

	root, err := filepath.Abs(s.Root)
	if err != nil {
		return "", err
	}

	abs := filepath.Join(root, filepath.FromSlash(rel))

	if !strings.HasPrefix(abs, root+string(os.PathSeparator)) {
		return "", resp.Biz("附件路径不合法")
	}

	return abs, nil
}

func (s *AttachmentService) Upload(user *model.User, header *multipart.FileHeader, proposalID, attachType string) (*model.Attachment, bool, error) {
	if user.Role == auth.RoleReviewer || user.Role == auth.RoleViewer {
		return nil, false, resp.Forbidden("评审员和查看者不能上传附件")
	}

	if attachType == "" {
		attachType = model.AttachOther
	}

	if _, ok := model.AttachTypeText[attachType]; !ok {
		return nil, false, resp.Biz("附件类型不正确")
	}

	fileName := header.Filename
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(header.Filename), "."))
	if _, ok := allowedExt[ext]; !ok {
		return nil, false, resp.Biz("仅支持 pdf、dwg、xlsx、docx、png、jpg、webp、gif、bmp、tiff 格式")
	}

	limit := int64(maxFileSize)
	if isImageExt(ext) {
		limit = maxImageInputSize
	}

	if header.Size > limit {
		return nil, false, resp.Biz(uploadLimitMessage(ext))
	}

	if isImageType(attachType) && !isImageExt(ext) {
		return nil, false, resp.Biz("图片分类仅支持上传 png、jpg、webp、gif、bmp、tiff 图片")
	}

	file, err := header.Open()
	if err != nil {
		return nil, false, resp.Biz("读取上传文件失败")
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, false, resp.Biz("读取上传文件失败")
	}

	if len(data) == 0 {
		return nil, false, resp.Biz("上传文件为空")
	}

	if int64(len(data)) > limit {
		return nil, false, resp.Biz(uploadLimitMessage(ext))
	}

	mimeType := "application/octet-stream"

	// 图片按内容识别真实格式，统一转成 PNG（保留透明），并压缩到 2MB 内
	if _, ok := imageExt[ext]; ok {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
			return nil, false, resp.Biz("文件内容不是有效的图片，仅支持 png、jpg、webp、gif、bmp、tiff 格式")
		}

		if cfg.Width*cfg.Height > maxImagePixels {
			return nil, false, resp.Biz("图片分辨率过大，请压缩后再上传")
		}

		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, false, resp.Biz("文件内容不是有效的图片，仅支持 png、jpg、webp、gif、bmp、tiff 格式")
		}

		encoded, err := encodePNGWithinLimit(img, maxImageSize)
		if err != nil {
			return nil, false, resp.New(resp.CodeBiz, err.Error())
		}

		data = encoded
		ext = "png"
		mimeType = "image/png"
		fileName = pngFileName(header.Filename)
	}

	var proposal *model.Proposal

	if proposalID != "" {
		var found model.Proposal
		if err := s.DB.First(&found, "id = ?", proposalID).Error; err != nil {
			return nil, false, resp.Biz("方案不存在或已被删除")
		}

		if err := proposalServiceForAttachment(s.DB).AssertEditable(&found, user); err != nil {
			return nil, false, err
		}

		if isImageType(attachType) {
			var count int64
			s.DB.Model(&model.Attachment{}).
				Where("proposal_id = ? AND attach_type = ?", proposalID, attachType).
				Count(&count)

			if count > 0 {
				return nil, false, resp.Biz(model.AttachTypeText[attachType] + "只能上传 1 张图片，请先删除原图片")
			}
		}

		proposal = &found
	}

	imageNameFallback := fileName
	if isImageType(attachType) && proposal != nil {
		imageNameFallback = imageAttachmentName(proposal, attachType, ext)
	}

	sum := md5.Sum(data)
	md5Text := hex.EncodeToString(sum[:])

	relativePath := ""
	reused := false

	// MD5 去重：只复用物理文件仍存在的记录
	var candidates []model.Attachment
	s.DB.Where("md5 = ?", md5Text).Order("created_at ASC").Find(&candidates)

	for _, candidate := range candidates {
		if s.exists(candidate.FilePath) {
			relativePath = candidate.FilePath
			reused = true
			break
		}
	}

	if isImageType(attachType) {
		// 重复上传的图片沿用第一次上传时的名称
		fileName = imageNameFallback
		for _, candidate := range candidates {
			if candidate.FileName != "" && isImageType(candidate.AttachType) {
				fileName = candidate.FileName
				break
			}
		}
	}

	if !reused {
		month := time.Now().Format("200601")
		fileName := time.Now().Format("20060102150405") + "_" + ulidx.New() + "." + ext

		if s.OpenList.Enabled() {
			relativePath = s.OpenList.JoinPath(month + "/" + fileName)

			if err := s.OpenList.Put(relativePath, data); err != nil {
				return nil, false, resp.New(resp.CodeServer, "保存附件到 OpenList 失败："+err.Error())
			}
		} else {
			dir := filepath.Join(s.Root, month)

			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, false, resp.New(resp.CodeServer, "创建上传目录失败")
			}

			relativePath = month + "/" + fileName

			abs, err := s.Absolute(relativePath)
			if err != nil {
				return nil, false, err
			}

			if err := os.WriteFile(abs, data, 0o644); err != nil {
				return nil, false, resp.New(resp.CodeServer, "保存附件失败")
			}
		}
	}

	attachment := model.Attachment{
		ID:         ulidx.New(),
		AttachType: attachType,
		UploadedBy: user.ID,
		FileName:   fileName,
		FilePath:   relativePath,
		FileExt:    ext,
		FileSize:   int64(len(data)),
		MimeType:   mimeType,
		MD5:        md5Text,
	}

	if proposalID != "" {
		attachment.ProposalID = &proposalID
	}

	if err := s.DB.Create(&attachment).Error; err != nil {
		return nil, false, resp.New(resp.CodeServer, "保存附件记录失败")
	}

	if proposal != nil {
		_ = Record(s.DB, AuditEntry{
			ProposalID: &proposal.ID, UserID: user.ID, Action: "upload",
			Version: proposal.Version,
			Content: fmt.Sprintf("上传附件：%s%s", attachment.FileName, map[bool]string{true: "（复用已有文件）"}[reused]),
		})
	}

	return &attachment, reused, nil
}

// Bind 把暂存附件绑定到方案
func (s *AttachmentService) Bind(user *model.User, attachmentID, proposalID string) error {
	var attachment model.Attachment
	if err := s.DB.First(&attachment, "id = ?", attachmentID).Error; err != nil {
		return resp.ErrNotFound
	}

	if attachment.ProposalID != nil {
		return resp.Biz("该附件已绑定方案")
	}

	if user.Role != auth.RoleAdmin && attachment.UploadedBy != user.ID {
		return resp.Forbidden("只能绑定自己上传的附件")
	}

	var proposal model.Proposal
	if err := s.DB.First(&proposal, "id = ?", proposalID).Error; err != nil {
		return resp.Biz("方案不存在或已被删除")
	}

	if err := proposalServiceForAttachment(s.DB).AssertEditable(&proposal, user); err != nil {
		return err
	}

	updates := map[string]any{"proposal_id": proposalID}

	if isImageType(attachment.AttachType) {
		var count int64
		s.DB.Model(&model.Attachment{}).
			Where("proposal_id = ? AND attach_type = ?", proposalID, attachment.AttachType).
			Count(&count)

		if count > 0 {
			return resp.Biz(model.AttachTypeText[attachment.AttachType] + "只能上传 1 张图片")
		}

		name := imageAttachmentName(&proposal, attachment.AttachType, attachment.FileExt)

		var first model.Attachment
		if err := s.DB.Where("md5 = ? AND id <> ? AND attach_type IN ?", attachment.MD5, attachment.ID, model.ImageAttachTypes).
			Order("created_at ASC, id ASC").First(&first).Error; err == nil && first.FileName != "" {
			name = first.FileName
		}

		updates["file_name"] = name
	}

	return s.DB.Model(&attachment).Updates(updates).Error
}

func (s *AttachmentService) Delete(user *model.User, id, ip string) error {
	var attachment model.Attachment
	if err := s.DB.First(&attachment, "id = ?", id).Error; err != nil {
		return resp.ErrNotFound
	}

	if user.Role != auth.RoleAdmin && attachment.UploadedBy != user.ID {
		return resp.Forbidden("只能删除自己上传的附件")
	}

	if attachment.ProposalID != nil {
		var proposal model.Proposal
		if err := s.DB.First(&proposal, "id = ?", *attachment.ProposalID).Error; err != nil {
			return resp.Biz("方案不存在或已被删除")
		}

		if err := proposalServiceForAttachment(s.DB).AssertEditable(&proposal, user); err != nil {
			return err
		}

		if err := Record(s.DB, AuditEntry{
			ProposalID: &proposal.ID, UserID: user.ID, Action: "delete_attachment",
			Version: proposal.Version, Content: "删除附件：" + attachment.FileName, IP: ip,
		}); err != nil {
			return err
		}
	}

	if err := s.DB.Delete(&attachment).Error; err != nil {
		return err
	}

	// 引用计数：仅当没有其他附件引用同一物理文件时才真正删除
	var refs int64
	s.DB.Model(&model.Attachment{}).Where("file_path = ?", attachment.FilePath).Count(&refs)

	if refs == 0 {
		if s.OpenList.Enabled() {
			_ = s.OpenList.Remove(attachment.FilePath)
		} else if abs, err := s.Absolute(attachment.FilePath); err == nil {
			_ = os.Remove(abs)
		}
	}

	return nil
}

// Resolve 校验访问权限并返回绝对路径
func (s *AttachmentService) Resolve(user *model.User, id string) (*model.Attachment, string, error) {
	var attachment model.Attachment
	if err := s.DB.First(&attachment, "id = ?", id).Error; err != nil {
		return nil, "", resp.ErrNotFound
	}

	if attachment.ProposalID == nil {
		if user.Role != auth.RoleAdmin && attachment.UploadedBy != user.ID {
			return nil, "", resp.Forbidden("无权访问该附件")
		}
	} else {
		var proposal model.Proposal
		if err := s.DB.First(&proposal, "id = ?", *attachment.ProposalID).Error; err != nil {
			return nil, "", resp.Biz("方案不存在或已被删除")
		}

		if err := proposalServiceForAttachment(s.DB).AssertViewable(&proposal, user); err != nil {
			return nil, "", err
		}
	}

	if s.OpenList.Enabled() {
		if !s.exists(attachment.FilePath) {
			return nil, "", resp.New(resp.CodeBiz, "附件文件不存在或已被清理")
		}

		return &attachment, "", nil
	}

	abs, err := s.Absolute(attachment.FilePath)
	if err != nil {
		return nil, "", err
	}

	if _, err := os.Stat(abs); err != nil {
		return nil, "", resp.New(resp.CodeBiz, "附件文件不存在或已被清理")
	}

	return &attachment, abs, nil
}

func (s *AttachmentService) ByProposal(proposalID string) ([]model.Attachment, error) {
	items := make([]model.Attachment, 0)
	err := s.DB.Where("proposal_id = ?", proposalID).Order("created_at ASC").Find(&items).Error

	return items, err
}

func (s *AttachmentService) ImagePaths(proposalID, attachType string) []string {
	var items []model.Attachment
	s.DB.Where("proposal_id = ? AND attach_type = ?", proposalID, attachType).
		Order("created_at ASC").Find(&items)

	paths := make([]string, 0, len(items))

	for _, item := range items {
		if s.OpenList.Enabled() {
			if item.FilePath != "" {
				if info, err := s.OpenList.Get(item.FilePath); err == nil && info.RawURL != "" {
					paths = append(paths, info.RawURL)
				} else {
					paths = append(paths, s.OpenList.PublicURL(item.FilePath))
				}
			}
			continue
		}

		if abs, err := s.Absolute(item.FilePath); err == nil {
			paths = append(paths, abs)
		}
	}

	return paths
}

func proposalServiceForAttachment(db *gorm.DB) *ProposalService {
	return &ProposalService{DB: db}
}

func isImageType(attachType string) bool {
	for _, item := range model.ImageAttachTypes {
		if item == attachType {
			return true
		}
	}

	return false
}

var imageNameReplacer = strings.NewReplacer(
	"/", "-", "\\", "-", ":", "-", "*", "-", "?", "-", "\"", "-", "<", "-", ">", "-", "|", "-",
)

// 图片库命名：项目车型-零件名称-图片分类.扩展名
func imageAttachmentName(proposal *model.Proposal, attachType, ext string) string {
	project := strings.TrimSpace(proposal.ProjectModel)
	if project == "" {
		project = "未知车型"
	}

	part := strings.TrimSpace(proposal.PartName)
	if part == "" {
		part = strings.TrimSpace(proposal.PartNo)
	}
	if part == "" {
		part = "未知零件"
	}

	category := model.AttachTypeText[attachType]
	if category == "" {
		category = "其他图片"
	}

	base := strings.Join([]string{
		cleanImageNamePart(project),
		cleanImageNamePart(part),
		cleanImageNamePart(category),
	}, "-")

	if runes := []rune(base); len(runes) > 240 {
		base = string(runes[:240])
	}

	ext = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(ext)), ".")
	if ext == "" {
		ext = "png"
	}

	return base + "." + ext
}

func cleanImageNamePart(value string) string {
	value = imageNameReplacer.Replace(strings.TrimSpace(value))
	value = strings.Join(strings.Fields(value), " ")

	if value == "" {
		return "-"
	}

	return value
}

func isImageExt(ext string) bool {
	_, ok := imageExt[ext]

	return ok
}

func uploadLimitMessage(ext string) string {
	if isImageExt(ext) {
		return fmt.Sprintf("单个图片不能超过 %dMB", maxImageInputSize>>20)
	}

	return "单个文件不能超过 10MB"
}

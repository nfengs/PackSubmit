package service

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"packsubmit/internal/model"
)

// ImageLibraryItem 图片库中的一张图片（按 MD5 去重，取第一次上传的记录）
type ImageLibraryItem struct {
	ID              string    `json:"id" gorm:"column:id"`
	FileName        string    `json:"file_name" gorm:"column:file_name"`
	AttachType      string    `json:"attach_type" gorm:"column:attach_type"`
	AttachTypeLabel string    `json:"attach_type_label" gorm:"-"`
	FileExt         string    `json:"file_ext" gorm:"column:file_ext"`
	FileSize        int64     `json:"file_size" gorm:"column:file_size"`
	ProposalID      string    `json:"proposal_id" gorm:"column:proposal_id"`
	ProjectModel    string    `json:"project_model" gorm:"column:project_model"`
	PartNo          string    `json:"part_no" gorm:"column:part_no"`
	PartName        string    `json:"part_name" gorm:"column:part_name"`
	SupplierName    string    `json:"supplier_name" gorm:"column:supplier_name"`
	UsageCount      int64     `json:"usage_count" gorm:"column:usage_count"`
	CreatedAt       time.Time `json:"created_at" gorm:"column:created_at"`
}

type ImageLibraryFilter struct {
	Page         Page
	Keyword      string
	AttachType   string
	ProjectModel string
	PartNo       string
	PartName     string
	SupplierName string
	FileName     string
}

type ImageLibraryService struct {
	DB *gorm.DB
}

func NewImageLibraryService(db *gorm.DB) *ImageLibraryService {
	return &ImageLibraryService{DB: db}
}

const imageTypeSQL = "'part','inner','final','packaging'"

func (s *ImageLibraryService) List(filter ImageLibraryFilter) ([]ImageLibraryItem, int64, error) {
	page := filter.Page.Page
	if page < 1 {
		page = 1
	}

	size := filter.Page.PageSize
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}

	where := []string{"p.deleted_at IS NULL"}
	args := make([]any, 0, 5)

	if attachType := strings.TrimSpace(filter.AttachType); attachType != "" {
		valid := false
		for _, item := range model.ImageAttachTypes {
			if item == attachType {
				valid = true
				break
			}
		}

		if valid {
			where = append(where, "r.attach_type = ?")
			args = append(args, attachType)
		}
	}

	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		where = append(where, "(p.project_model LIKE ? OR p.part_name LIKE ? OR p.part_no LIKE ? OR p.supplier_name LIKE ? OR r.file_name LIKE ?)")
		args = append(args, like, like, like, like, like)
	}

	for _, item := range []struct {
		column string
		value  string
	}{
		{"p.project_model", filter.ProjectModel},
		{"p.part_no", filter.PartNo},
		{"p.part_name", filter.PartName},
		{"p.supplier_name", filter.SupplierName},
		{"r.file_name", filter.FileName},
	} {
		if value := strings.TrimSpace(item.value); value != "" {
			where = append(where, item.column+" LIKE ?")
			args = append(args, "%"+value+"%")
		}
	}

	// 每张图片只取最早的一条附件记录；相关子查询兼容 MySQL 5.7
	base := fmt.Sprintf(`
FROM attachments r
JOIN proposals p ON p.id = r.proposal_id AND p.deleted_at IS NULL
WHERE r.attach_type IN (%s)
  AND r.id = (
    SELECT b.id
    FROM attachments b
    JOIN proposals bp ON bp.id = b.proposal_id AND bp.deleted_at IS NULL
    WHERE b.md5 = r.md5
      AND b.attach_type IN (%s)
    ORDER BY b.created_at ASC, b.id ASC
    LIMIT 1
  )
`, imageTypeSQL, imageTypeSQL)

	var total int64
	if err := s.DB.Raw("SELECT COUNT(*) "+base+" AND "+strings.Join(where, " AND "), args...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	listArgs := append(append([]any{}, args...), size, (page-1)*size)
	rows := make([]ImageLibraryItem, 0, size)

	query := "SELECT r.id, r.file_name, r.attach_type, r.file_ext, r.file_size, " +
		"r.proposal_id, p.project_model, p.part_no, p.part_name, p.supplier_name, r.created_at, " +
		fmt.Sprintf("(SELECT COUNT(*) FROM attachments x WHERE x.md5 = r.md5 AND x.attach_type IN (%s)) AS usage_count ", imageTypeSQL) +
		base + " AND " + strings.Join(where, " AND ") +
		" ORDER BY r.created_at DESC, r.id DESC LIMIT ? OFFSET ?"

	if err := s.DB.Raw(query, listArgs...).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}

	return rows, total, nil
}

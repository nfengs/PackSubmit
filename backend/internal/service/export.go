package service

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"

	"packsubmit/internal/model"
	"packsubmit/internal/pkg/resp"
)

// 模板中需要清空的数据单元格
var clearCells = []string{
	"BH4", "BF13",
	"Q5", "Q7", "Q9", "BB9", "Q11", "BB11",
	"Q14", "BH14", "Q16", "Q18", "BB18", "Q20", "BB20",
	"CL5", "CL7", "CL9", "CL11", "CL17", "CL20", "CS20", "CZ20",
	"CL14", "DL16", "DV16", "DL18", "DV18", "CL23", "DL23", "DV23",
	"CL26", "CS26", "CZ26", "CL29", "DL29", "DV29",
	"BB44", "BJ44", "BR44", "BB48", "BN48", "BB51",
	"Q54",
}

// 图片占位：锚点、附件类型；尺寸与位置按模板单元格实时计算
var imageSlots = []struct {
	Anchor     string
	AttachType string
}{
	{"DK6", model.AttachPart},
	{"E26", model.AttachInner},
	{"AR26", model.AttachFinal},
	{"H40", model.AttachPackaging},
}

func isImageSlot(cell string) bool {
	for _, slot := range imageSlots {
		if slot.Anchor == cell {
			return true
		}
	}

	return false
}

var illegalFileName = regexp.MustCompile(`[\\/:*?"<>|\r\n\t]+`)

type ExportService struct {
	DB           *gorm.DB
	Attachments  *AttachmentService
	TemplatePath string
	LogoPath     string
}

func NewExportService(db *gorm.DB, attachments *AttachmentService, templatePath, logoPath string) *ExportService {
	return &ExportService{DB: db, Attachments: attachments, TemplatePath: templatePath, LogoPath: logoPath}
}

// Excel 按包装确认单模板生成 xlsx，返回文件字节与建议文件名
func (s *ExportService) Excel(proposal *model.Proposal) ([]byte, string, error) {
	// 以只读字节打开模板，避免任何情况下回写模板文件
	template, err := os.ReadFile(s.TemplatePath)
	if err != nil {
		return nil, "", err
	}

	book, err := excelize.OpenReader(bytes.NewReader(template))
	if err != nil {
		return nil, "", resp.New(resp.CodeServer, "读取导出模板失败："+err.Error())
	}
	defer book.Close()

	sheets := book.GetSheetList()
	if len(sheets) == 0 {
		return nil, "", resp.New(resp.CodeServer, "导出模板缺少工作表")
	}

	sheet := sheets[0]

	// 仅保留主表
	for i := len(sheets) - 1; i >= 1; i-- {
		_ = book.DeleteSheet(sheets[i])
	}

	for _, cell := range clearCells {
		_ = book.SetCellValue(sheet, cell, "")
	}

	// 只清除四个示例图片位；模板里的 logo 等其它图片必须保留
	if cells, err := book.GetPictureCells(sheet); err == nil {
		for _, cell := range cells {
			if isImageSlot(cell) {
				_ = book.DeletePicture(sheet, cell)
			}
		}
	}

	// 配置 logo 文件时，插入到左上角
	if logoPath := strings.TrimSpace(s.LogoPath); logoPath != "" {
		if data, err := os.ReadFile(logoPath); err == nil {
			ext := strings.ToLower(filepath.Ext(logoPath))
			if ext == "" {
				ext = ".png"
			}

			_ = book.AddPictureFromBytes(sheet, "A1", &excelize.Picture{
				Extension: ext,
				File:      data,
				Format: &excelize.GraphicOptions{
					ScaleX:  0.5,
					ScaleY:  0.5,
					OffsetX: 8,
					OffsetY: 8,
				},
			})
		}
	}

	texts := map[string]string{
		"BH4":  proposal.WriteDate,
		"BF13": proposal.WriteDate,

		"Q5":   proposal.CustomerName,
		"Q7":   proposal.CustomerAddress,
		"Q9":   proposal.CustomerContact,
		"BB9":  proposal.CustomerEmail,
		"Q11":  proposal.CustomerPhone,
		"BB11": proposal.CustomerFax,

		"Q14":  proposal.SupplierName,
		"BH14": proposal.SupplierCode,
		"Q16":  proposal.SupplierAddress,
		"Q18":  proposal.Contact,
		"BB18": proposal.SupplierEmail,
		"Q20":  proposal.Phone,
		"BB20": proposal.SupplierFax,

		"CL5":  proposal.ProjectModel,
		"CL7":  proposal.PartName,
		"CL9":  proposal.PartNo,
		"CL11": proposal.PartMaterial,
		"CL14": proposal.PackBoxNo,
		"Q54":  proposal.PackagingInstruction,
	}

	for cell, value := range texts {
		_ = book.SetCellStr(sheet, cell, value)
	}

	numbers := map[string]float64{
		"CL17": proposal.PartWeight,
		"CL20": proposal.PartSizeL,
		"CS20": proposal.PartSizeW,
		"CZ20": proposal.PartSizeH,
		"CL23": float64(proposal.PackingQty),
		"CL26": proposal.BoxSizeL,
		"CS26": proposal.BoxSizeW,
		"CZ26": proposal.BoxSizeH,
		"CL29": proposal.GrossWeight,

		"BB44": proposal.PalletSizeL,
		"BJ44": proposal.PalletSizeW,
		"BR44": proposal.PalletSizeH,
		"BB48": float64(proposal.PalletLayerQty),
		"BN48": float64(proposal.PalletLayerCount),
		"BB51": float64(proposal.PalletPartsQty),
	}

	for cell, value := range numbers {
		_ = book.SetCellFloat(sheet, cell, value, -1, 64)
	}

	// 包装箱材料勾选
	materialChecks := map[string]string{
		"plastic": "DL16",
		"metal":   "DV16",
		"carton":  "DL18",
		"other":   "DV18",
	}

	if cell, ok := materialChecks[proposal.PackMaterial]; ok {
		_ = book.SetCellStr(sheet, cell, "√")
	}

	if proposal.Returnable != nil {
		cell := "DV23"
		if *proposal.Returnable == 1 {
			cell = "DL23"
		}
		_ = book.SetCellStr(sheet, cell, "√")
	}

	if proposal.DunnageReturnable != nil {
		cell := "DV29"
		if *proposal.DunnageReturnable == 1 {
			cell = "DL29"
		}
		_ = book.SetCellStr(sheet, cell, "√")
	}

	for _, slot := range imageSlots {
		paths := s.Attachments.ImagePaths(proposal.ID, slot.AttachType)
		if len(paths) == 0 {
			continue
		}

		data, err := readImageSource(paths[0])
		if err != nil {
			continue
		}

		cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
			continue
		}

		areaWidth, areaHeight, err := pictureArea(book, sheet, slot.Anchor)
		if err != nil {
			continue
		}

		usableWidth := float64(areaWidth) - picturePadding*2
		usableHeight := float64(areaHeight) - picturePadding*2

		scale := math.Min(usableWidth/float64(cfg.Width), usableHeight/float64(cfg.Height))
		if scale <= 0 {
			continue
		}

		scaledWidth := float64(cfg.Width) * scale
		scaledHeight := float64(cfg.Height) * scale

		offsetX := picturePadding + (usableWidth-scaledWidth)/2
		offsetY := picturePadding + (usableHeight-scaledHeight)/2

		anchor, cellOffsetX, cellOffsetY, err := placePicture(book, sheet, slot.Anchor, offsetX, offsetY)
		if err != nil {
			continue
		}

		picture := &excelize.Picture{
			Extension: "." + format,
			File:      data,
			Format: &excelize.GraphicOptions{
				OffsetX: cellOffsetX,
				OffsetY: cellOffsetY,
				ScaleX:  scale,
				ScaleY:  scale,
			},
		}

		if err := book.AddPictureFromBytes(sheet, anchor, picture); err != nil {
			continue
		}
	}

	var buffer bytes.Buffer
	if err := book.Write(&buffer); err != nil {
		return nil, "", resp.New(resp.CodeServer, "生成 Excel 失败："+err.Error())
	}

	return buffer.Bytes(), s.FileName(proposal), nil
}

// FileName 包装确认单-供应商-零件号-零件名称.xlsx
func (s *ExportService) FileName(proposal *model.Proposal) string {
	segments := []string{
		safeSegment(proposal.SupplierName),
		safeSegment(proposal.PartNo),
		safeSegment(proposal.PartName),
	}

	return fmt.Sprintf("包装确认单-%s.xlsx", strings.Join(segments, "-"))
}

func safeSegment(value string) string {
	value = strings.TrimSpace(illegalFileName.ReplaceAllString(value, ""))
	if value == "" {
		return "未填写"
	}

	return value
}

// readImageSource 兼容本地路径与 OpenList 公开直链
func readImageSource(location string) ([]byte, error) {
	if strings.HasPrefix(location, "https://") || strings.HasPrefix(location, "http://") {
		client := &http.Client{Timeout: 20 * time.Second}

		res, err := client.Get(location)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()

		if res.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d", res.StatusCode)
		}

		return io.ReadAll(res.Body)
	}

	return os.ReadFile(location)
}

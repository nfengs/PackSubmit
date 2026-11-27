package handler

import (
	"github.com/gin-gonic/gin"

	"packsubmit/internal/model"
	"packsubmit/internal/pkg/resp"
	"packsubmit/internal/service"
)

// AdminImages 图片库：按 MD5 去重，展示所有用户上传的包装图片
func (h *Handler) AdminImages(c *gin.Context) {
	page, size := pageParams(c)

	items, total, err := h.Images.List(service.ImageLibraryFilter{
		Page:         service.Page{Page: page, PageSize: size},
		Keyword:      c.Query("keyword"),
		AttachType:   c.Query("attach_type"),
		ProjectModel: c.Query("project_model"),
		PartNo:       c.Query("part_no"),
		PartName:     c.Query("part_name"),
		SupplierName: c.Query("supplier_name"),
		FileName:     c.Query("file_name"),
	})
	if err != nil {
		resp.Error(c, err)
		return
	}

	for index := range items {
		items[index].AttachTypeLabel = model.AttachTypeText[items[index].AttachType]
	}

	resp.OKPage(c, items, total, page, size)
}

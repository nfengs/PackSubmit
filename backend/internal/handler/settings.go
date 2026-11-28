package handler

import (
	"github.com/gin-gonic/gin"

	"packsubmit/internal/dto"
	"packsubmit/internal/pkg/resp"
	"packsubmit/internal/service"
)

// PublicSettings 登录前读取站点标题与验证码开关
func (h *Handler) PublicSettings(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	resp.OK(c, h.Settings.Public())
}

// CaptchaImage 生成登录图形验证码
func (h *Handler) CaptchaImage(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	if !h.Settings.Get().LoginCaptcha {
		resp.Fail(c, resp.CodeBiz, "登录验证码未启用")
		return
	}

	id, image, err := h.Captcha.Generate()
	if err != nil {
		resp.Fail(c, resp.CodeServer, "生成验证码失败")
		return
	}

	resp.OK(c, gin.H{"captcha_id": id, "image": image})
}

// AdminSettings 读取全部系统设置
func (h *Handler) AdminSettings(c *gin.Context) {
	resp.OK(c, h.Settings.Get())
}

// AdminSettingsUpdate 保存系统设置，登录限流参数立即生效
func (h *Handler) AdminSettingsUpdate(c *gin.Context) {
	var input dto.SettingsInput
	if !bindJSON(c, &input) {
		return
	}

	settings, err := h.Settings.Update(input)
	if err != nil {
		resp.Error(c, err)
		return
	}

	h.Auth.Limiter.UpdateLimits(settings.LoginMaxAttempts, settings.LoginMaxIPAttempts, settings.LoginLockMinutes*60)

	_ = service.Record(h.DB, service.AuditEntry{
		UserID:  currentUser(c).ID,
		Action:  "settings_update",
		Content: "更新系统设置",
		IP:      c.ClientIP(),
	})

	resp.OK(c, settings)
}

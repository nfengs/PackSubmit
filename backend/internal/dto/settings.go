package dto

// SettingsInput 系统设置入参（管理员）
type SettingsInput struct {
	SiteTitle          string `json:"site_title" binding:"required,max=60"`
	SiteSubtitle       string `json:"site_subtitle" binding:"max=100"`
	BrandMark          string `json:"brand_mark" binding:"max=8"`
	LoginCaptcha       bool   `json:"login_captcha"`
	LoginMaxAttempts   int    `json:"login_max_attempts" binding:"gte=1,lte=100"`
	LoginMaxIPAttempts int    `json:"login_max_ip_attempts" binding:"gte=1,lte=1000"`
	LoginLockMinutes   int    `json:"login_lock_minutes" binding:"gte=1,lte=1440"`
}

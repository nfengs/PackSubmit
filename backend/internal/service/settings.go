package service

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"packsubmit/internal/dto"
	"packsubmit/internal/model"
	"packsubmit/internal/pkg/resp"
)

// 站点参数键名（数据库只保存显式保存过的项，其余回退到配置文件默认值）
const (
	settingSiteTitle          = "site_title"
	settingSiteSubtitle       = "site_subtitle"
	settingBrandMark          = "brand_mark"
	settingLoginCaptcha       = "login_captcha"
	settingLoginMaxAttempts   = "login_max_attempts"
	settingLoginMaxIPAttempts = "login_max_ip_attempts"
	settingLoginLockMinutes   = "login_lock_minutes"
)

// SiteSettings 站点完整设置（管理员可读写）
type SiteSettings struct {
	SiteTitle          string `json:"site_title"`
	SiteSubtitle       string `json:"site_subtitle"`
	BrandMark          string `json:"brand_mark"`
	LoginCaptcha       bool   `json:"login_captcha"`
	LoginMaxAttempts   int    `json:"login_max_attempts"`
	LoginMaxIPAttempts int    `json:"login_max_ip_attempts"`
	LoginLockMinutes   int    `json:"login_lock_minutes"`
}

// PublicSettings 登录前可读取的公开设置
type PublicSettings struct {
	SiteTitle    string `json:"site_title"`
	SiteSubtitle string `json:"site_subtitle"`
	BrandMark    string `json:"brand_mark"`
	LoginCaptcha bool   `json:"login_captcha"`
}

// SettingsService 启动时从数据库加载并缓存，保存后立即生效（单实例部署）
type SettingsService struct {
	db       *gorm.DB
	mu       sync.RWMutex
	current  SiteSettings
	defaults SiteSettings
}

func NewSettingsService(db *gorm.DB, maxAttempts, maxIPAttempts, lockSeconds int) *SettingsService {
	defaults := SiteSettings{
		SiteTitle:          "PackSubmit",
		SiteSubtitle:       "YFPOQC包装方案提交评审系统",
		BrandMark:          "PS",
		LoginCaptcha:       false,
		LoginMaxAttempts:   maxAttempts,
		LoginMaxIPAttempts: maxIPAttempts,
		LoginLockMinutes:   lockSeconds / 60,
	}

	defaults.normalize()

	return &SettingsService{db: db, current: defaults, defaults: defaults}
}

// Load 读取全部设置覆盖默认值；表不存在时返回错误，调用方保留默认值即可
func (s *SettingsService) Load() error {
	if s.db == nil {
		return nil
	}

	var rows []model.SystemSetting
	if err := s.db.Find(&rows).Error; err != nil {
		return err
	}

	settings := s.defaults

	for _, row := range rows {
		settings.apply(row.Key, row.Value)
	}

	s.mu.Lock()
	s.current = settings
	s.mu.Unlock()

	return nil
}

func (s *SettingsService) Get() SiteSettings {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.current
}

func (s *SettingsService) Public() PublicSettings {
	settings := s.Get()

	return PublicSettings{
		SiteTitle:    settings.SiteTitle,
		SiteSubtitle: settings.SiteSubtitle,
		BrandMark:    settings.BrandMark,
		LoginCaptcha: settings.LoginCaptcha,
	}
}

// Update 校验并保存全部设置，返回保存后的有效值
func (s *SettingsService) Update(input dto.SettingsInput) (SiteSettings, error) {
	settings := SiteSettings{
		SiteTitle:          strings.TrimSpace(input.SiteTitle),
		SiteSubtitle:       strings.TrimSpace(input.SiteSubtitle),
		BrandMark:          strings.TrimSpace(input.BrandMark),
		LoginCaptcha:       input.LoginCaptcha,
		LoginMaxAttempts:   input.LoginMaxAttempts,
		LoginMaxIPAttempts: input.LoginMaxIPAttempts,
		LoginLockMinutes:   input.LoginLockMinutes,
	}

	if settings.SiteTitle == "" {
		return SiteSettings{}, resp.Param("网站标题不能为空")
	}

	if settings.BrandMark == "" {
		settings.BrandMark = s.defaults.BrandMark
	}

	if settings.LoginMaxAttempts < 1 || settings.LoginMaxAttempts > 100 {
		return SiteSettings{}, resp.Param("账号失败上限需在 1-100 之间")
	}

	if settings.LoginMaxIPAttempts < 1 || settings.LoginMaxIPAttempts > 1000 {
		return SiteSettings{}, resp.Param("同一 IP 失败上限需在 1-1000 之间")
	}

	if settings.LoginLockMinutes < 1 || settings.LoginLockMinutes > 1440 {
		return SiteSettings{}, resp.Param("锁定时长需在 1-1440 分钟之间")
	}

	values := map[string]string{
		settingSiteTitle:          settings.SiteTitle,
		settingSiteSubtitle:       settings.SiteSubtitle,
		settingBrandMark:          settings.BrandMark,
		settingLoginCaptcha:       strconv.FormatBool(settings.LoginCaptcha),
		settingLoginMaxAttempts:   strconv.Itoa(settings.LoginMaxAttempts),
		settingLoginMaxIPAttempts: strconv.Itoa(settings.LoginMaxIPAttempts),
		settingLoginLockMinutes:   strconv.Itoa(settings.LoginLockMinutes),
	}

	now := time.Now()

	if s.db != nil {
		err := s.db.Transaction(func(tx *gorm.DB) error {
			for key, value := range values {
				row := model.SystemSetting{Key: key, Value: value, UpdatedAt: now}
				if err := tx.Save(&row).Error; err != nil {
					return err
				}
			}

			return nil
		})
		if err != nil {
			return SiteSettings{}, resp.New(resp.CodeServer, "保存系统设置失败")
		}
	}

	s.mu.Lock()
	s.current = settings
	s.mu.Unlock()

	return settings, nil
}

func (s *SiteSettings) normalize() {
	if s.LoginMaxAttempts <= 0 {
		s.LoginMaxAttempts = 5
	}

	if s.LoginMaxIPAttempts <= 0 {
		s.LoginMaxIPAttempts = 20
	}

	if s.LoginLockMinutes < 1 {
		s.LoginLockMinutes = 15
	}

	if s.LoginLockMinutes > 1440 {
		s.LoginLockMinutes = 1440
	}
}

func (s *SiteSettings) apply(key, value string) {
	switch key {
	case settingSiteTitle:
		if text := strings.TrimSpace(value); text != "" {
			s.SiteTitle = text
		}
	case settingSiteSubtitle:
		s.SiteSubtitle = strings.TrimSpace(value)
	case settingBrandMark:
		if text := strings.TrimSpace(value); text != "" {
			s.BrandMark = text
		}
	case settingLoginCaptcha:
		s.LoginCaptcha = value == "1" || strings.EqualFold(value, "true")
	case settingLoginMaxAttempts:
		if number, err := strconv.Atoi(value); err == nil && number >= 1 && number <= 100 {
			s.LoginMaxAttempts = number
		}
	case settingLoginMaxIPAttempts:
		if number, err := strconv.Atoi(value); err == nil && number >= 1 && number <= 1000 {
			s.LoginMaxIPAttempts = number
		}
	case settingLoginLockMinutes:
		if number, err := strconv.Atoi(value); err == nil && number >= 1 && number <= 1440 {
			s.LoginLockMinutes = number
		}
	}
}

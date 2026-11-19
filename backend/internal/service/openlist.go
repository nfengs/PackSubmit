package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"

	"packsubmit/internal/config"
)

// OpenListClient OpenList / AList v3 接口客户端。
// BaseURL 为空时未启用，附件仍走本地磁盘（本地开发默认）。
type OpenListClient struct {
	BaseURL    string
	PublicBase string
	Username   string
	Password   string
	Root       string
	HTTP       *http.Client

	mu      sync.Mutex
	token   string
	tokenAt time.Time
}

func NewOpenListClient(cfg config.OpenListConfig) *OpenListClient {
	return &OpenListClient{
		BaseURL:    strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		PublicBase: strings.TrimRight(strings.TrimSpace(cfg.PublicBase), "/"),
		Username:   cfg.Username,
		Password:   cfg.Password,
		Root:       normalizeOpenListRoot(cfg.Root),
		HTTP:       &http.Client{Timeout: 30 * time.Second},
	}
}

func normalizeOpenListRoot(root string) string {
	root = strings.TrimSpace(root)
	if root == "" {
		return "/"
	}

	if !strings.HasPrefix(root, "/") {
		root = "/" + root
	}

	return strings.TrimRight(root, "/")
}

func (c *OpenListClient) Enabled() bool {
	return c != nil && c.BaseURL != ""
}

// JoinPath 返回包含根目录的完整 OpenList 路径
func (c *OpenListClient) JoinPath(rel string) string {
	rel = strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	rel = strings.TrimLeft(rel, "/")

	if rel == "" {
		return c.Root
	}

	if c.Root == "/" {
		return "/" + rel
	}

	return c.Root + "/" + rel
}

// PublicURL 生成 img.msign.cn 上的直链，保留目录层级、逐段编码
func (c *OpenListClient) PublicURL(fullPath string) string {
	fullPath = strings.TrimLeft(strings.ReplaceAll(fullPath, "\\", "/"), "/")
	segments := strings.Split(fullPath, "/")

	for index, segment := range segments {
		segments[index] = url.PathEscape(segment)
	}

	return c.PublicBase + "/" + strings.Join(segments, "/")
}

func (c *OpenListClient) login() error {
	payload, err := json.Marshal(map[string]string{"username": c.Username, "password": c.Password})
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, c.BaseURL+"/api/auth/login", bytes.NewReader(payload))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Token string `json:"token"`
		} `json:"data"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return err
	}

	if result.Code != 200 || result.Data.Token == "" {
		return fmt.Errorf("OpenList 登录失败：%s", result.Message)
	}

	c.token = result.Data.Token
	c.tokenAt = time.Now()

	return nil
}

func (c *OpenListClient) ensureToken(force bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !force && c.token != "" && time.Since(c.tokenAt) < 12*time.Hour {
		return nil
	}

	return c.login()
}

func (c *OpenListClient) jsonRequest(api string, payload any, target any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	for attempt := 0; attempt < 2; attempt++ {
		if err := c.ensureToken(attempt > 0); err != nil {
			return err
		}

		req, err := http.NewRequest(http.MethodPost, c.BaseURL+api, bytes.NewReader(data))
		if err != nil {
			return err
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", c.token)

		res, err := c.HTTP.Do(req)
		if err != nil {
			return err
		}

		var result struct {
			Code    int             `json:"code"`
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		}
		err = json.NewDecoder(res.Body).Decode(&result)
		_ = res.Body.Close()

		if err != nil {
			return err
		}

		if result.Code == 401 {
			continue
		}

		if result.Code != 200 {
			return fmt.Errorf("OpenList %s 失败：%s", api, result.Message)
		}

		if target == nil || len(result.Data) == 0 {
			return nil
		}

		return json.Unmarshal(result.Data, target)
	}

	return fmt.Errorf("OpenList 鉴权失败")
}

// Mkdir 递归创建目录（OpenList 接口本身会创建多级目录）
func (c *OpenListClient) Mkdir(fullPath string) error {
	return c.jsonRequest("/api/fs/mkdir", map[string]any{"path": fullPath}, nil)
}

// Put 写入文件，fullPath 为包含根目录的完整路径
func (c *OpenListClient) Put(fullPath string, data []byte) error {
	dir := path.Dir(fullPath)

	if err := c.Mkdir(dir); err != nil {
		return err
	}

	for attempt := 0; attempt < 2; attempt++ {
		if err := c.ensureToken(attempt > 0); err != nil {
			return err
		}

		req, err := http.NewRequest(http.MethodPut, c.BaseURL+"/api/fs/put", bytes.NewReader(data))
		if err != nil {
			return err
		}

		// AList 要求 File-Path 为 URL 编码后的完整路径（斜杠也要编码）
		req.Header.Set("File-Path", strings.ReplaceAll(url.QueryEscape(fullPath), "+", "%20"))
		req.Header.Set("Authorization", c.token)
		req.Header.Set("Content-Type", "application/octet-stream")
		req.Header.Set("As-Task", "false")

		res, err := c.HTTP.Do(req)
		if err != nil {
			return err
		}

		body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		_ = res.Body.Close()

		var result struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}

		if err := json.Unmarshal(body, &result); err != nil {
			if res.StatusCode == http.StatusOK {
				return nil
			}
			return fmt.Errorf("OpenList 上传失败：%s", string(body))
		}

		if result.Code == 200 {
			return nil
		}

		if result.Code == 401 {
			continue
		}

		return fmt.Errorf("OpenList 上传失败：%s", result.Message)
	}

	return fmt.Errorf("OpenList 鉴权失败")
}

// OpenListFile 文件元信息；raw_url 是存储后端签发的临时直链（通常 5 分钟有效）
type OpenListFile struct {
	Name   string `json:"name"`
	IsDir  bool   `json:"is_dir"`
	RawURL string `json:"raw_url"`
	Sign   string `json:"sign"`
}

// Get 读取文件信息，游客访问关闭时 raw_url 是唯一可用的访问地址
func (c *OpenListClient) Get(fullPath string) (*OpenListFile, error) {
	info := &OpenListFile{}

	if err := c.jsonRequest("/api/fs/get", map[string]any{
		"path": fullPath, "password": "",
	}, info); err != nil {
		return nil, err
	}

	return info, nil
}

// Exists 判断文件是否仍存在
func (c *OpenListClient) Exists(fullPath string) bool {
	info, err := c.Get(fullPath)

	return err == nil && info.Name != "" && !info.IsDir
}

// Remove 删除文件（按所在目录 + 文件名）
func (c *OpenListClient) Remove(fullPath string) error {
	return c.jsonRequest("/api/fs/remove", map[string]any{
		"dir":   path.Dir(fullPath),
		"names": []string{path.Base(fullPath)},
	}, nil)
}

// Download 读取文件内容（导出 Excel 嵌图与在线预览使用）
func (c *OpenListClient) Download(fullPath string) ([]byte, error) {
	info, err := c.Get(fullPath)
	if err != nil {
		return nil, err
	}

	if info.RawURL == "" {
		return nil, fmt.Errorf("OpenList 未返回签名直链：%s", fullPath)
	}

	res, err := c.HTTP.Get(info.RawURL)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("读取 OpenList 文件失败：HTTP %d", res.StatusCode)
	}

	return io.ReadAll(res.Body)
}

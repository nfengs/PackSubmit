package service

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"math/big"
	mrand "math/rand"
	"strings"
	"sync"
	"time"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const (
	captchaChars    = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	captchaLength   = 4
	captchaTTL      = 5 * time.Minute
	maxCaptchaItems = 5000
)

type captchaEntry struct {
	code    string
	expires time.Time
}

// CaptchaService 进程内图形验证码（单实例部署，无需 Redis）
type CaptchaService struct {
	mu    sync.Mutex
	items map[string]captchaEntry
}

func NewCaptchaService() *CaptchaService {
	return &CaptchaService{items: make(map[string]captchaEntry)}
}

// Generate 返回验证码 ID 与 PNG Data URI
func (s *CaptchaService) Generate() (string, string, error) {
	code, err := randomCaptchaCode(captchaLength)
	if err != nil {
		return "", "", err
	}

	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}

	id := hex.EncodeToString(raw)

	s.mu.Lock()
	s.purgeLocked()
	if len(s.items) >= maxCaptchaItems {
		// 极端刷量时整体重置，避免内存无限增长
		s.items = make(map[string]captchaEntry)
	}
	s.items[id] = captchaEntry{code: code, expires: time.Now().Add(captchaTTL)}
	s.mu.Unlock()

	data, err := renderCaptcha(code)
	if err != nil {
		return "", "", err
	}

	return id, "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}

// Verify 校验并立即作废，验证码一次有效
func (s *CaptchaService) Verify(id, code string) bool {
	id = strings.TrimSpace(id)
	code = strings.TrimSpace(code)

	if id == "" || code == "" {
		return false
	}

	s.mu.Lock()
	entry, ok := s.items[id]
	delete(s.items, id)
	s.mu.Unlock()

	if !ok || time.Now().After(entry.expires) {
		return false
	}

	return strings.EqualFold(entry.code, code)
}

func (s *CaptchaService) purgeLocked() {
	now := time.Now()

	for key, entry := range s.items {
		if now.After(entry.expires) {
			delete(s.items, key)
		}
	}
}

func randomCaptchaCode(length int) (string, error) {
	out := make([]byte, length)
	max := big.NewInt(int64(len(captchaChars)))

	for index := range out {
		value, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}

		out[index] = captchaChars[value.Int64()]
	}

	return string(out), nil
}

func renderCaptcha(code string) ([]byte, error) {
	const (
		width  = 120
		height = 40
		scale  = 2
	)

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	xdraw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{R: 246, G: 248, B: 252, A: 255}), image.Point{}, xdraw.Src)

	for index := 0; index < 180; index++ {
		tint := uint8(150 + mrand.Intn(90))
		img.Set(mrand.Intn(width), mrand.Intn(height), color.RGBA{
			R: tint, G: tint, B: uint8(170 + mrand.Intn(70)), A: 255,
		})
	}

	for index := 0; index < 5; index++ {
		drawCaptchaLine(img,
			mrand.Intn(width), mrand.Intn(height), mrand.Intn(width), mrand.Intn(height),
			color.RGBA{
				R: uint8(120 + mrand.Intn(100)),
				G: uint8(140 + mrand.Intn(90)),
				B: uint8(160 + mrand.Intn(80)),
				A: 255,
			})
	}

	x := 10

	for _, char := range code {
		drawer := &font.Drawer{
			Dst: img,
			Src: image.NewUniform(color.RGBA{
				R: uint8(20 + mrand.Intn(50)),
				G: uint8(55 + mrand.Intn(55)),
				B: uint8(105 + mrand.Intn(75)),
				A: 255,
			}),
			Face: basicfont.Face7x13,
			Dot:  fixed.P(x, 24+mrand.Intn(5)),
		}
		drawer.DrawString(string(char))
		x += 26
	}

	out := image.NewRGBA(image.Rect(0, 0, width*scale, height*scale))
	xdraw.NearestNeighbor.Scale(out, out.Bounds(), img, img.Bounds(), xdraw.Src, nil)

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, out); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

func drawCaptchaLine(img *image.RGBA, x0, y0, x1, y1 int, tint color.Color) {
	dx := absInt(x1 - x0)
	dy := -absInt(y1 - y0)
	stepX := -1
	stepY := -1

	if x0 < x1 {
		stepX = 1
	}
	if y0 < y1 {
		stepY = 1
	}

	err := dx + dy

	for {
		if image.Pt(x0, y0).In(img.Bounds()) {
			img.Set(x0, y0, tint)
		}

		if x0 == x1 && y0 == y1 {
			return
		}

		double := 2 * err

		if double >= dy {
			err += dy
			x0 += stepX
		}
		if double <= dx {
			err += dx
			y0 += stepY
		}
	}
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}

	return value
}

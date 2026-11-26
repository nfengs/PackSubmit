package service

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	"image/png"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// 单张图片保存上限 2MB；超过则等比缩小后重新编码为 PNG
const maxImageSize = 2 << 20

// 图片上传的源文件上限（保存前会统一压缩到 maxImageSize）
const maxImageInputSize = 20 << 20

// 防止解压炸弹（例如 2 万 × 2 万的 PNG）
const maxImagePixels = 40_000_000

// pngFileName 把上传文件名统一改成 .png 后缀
func pngFileName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "image.png"
	}

	base := strings.TrimSuffix(name, filepath.Ext(name))
	if base == "" {
		return "image.png"
	}

	return base + ".png"
}

// encodePNGWithinLimit 将图片编码为 PNG（保留 alpha 透明），
// 若超过 limit 字节则逐级等比缩小后重新编码，直到满足上限。
func encodePNGWithinLimit(src image.Image, limit int) ([]byte, error) {
	img := src

	for attempt := 0; attempt < 16; attempt++ {
		var buf bytes.Buffer

		encoder := png.Encoder{CompressionLevel: png.BestCompression}
		if err := encoder.Encode(&buf, img); err != nil {
			return nil, err
		}

		if buf.Len() <= limit {
			return buf.Bytes(), nil
		}

		bounds := img.Bounds()
		width, height := bounds.Dx(), bounds.Dy()

		if width <= 32 || height <= 32 {
			break
		}

		nextWidth := width * 4 / 5
		nextHeight := height * 4 / 5

		if nextWidth < 1 {
			nextWidth = 1
		}
		if nextHeight < 1 {
			nextHeight = 1
		}

		next := image.NewNRGBA(image.Rect(0, 0, nextWidth, nextHeight))
		draw.CatmullRom.Scale(next, next.Bounds(), img, bounds, draw.Src, nil)
		img = next
	}

	return nil, fmt.Errorf("图片超过 2MB，压缩后仍无法满足要求")
}

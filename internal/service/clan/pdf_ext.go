package clan

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
)

// pdfPaperDef 纸张尺寸定义（宽×高，单位 pt，竖版基准）。
type pdfPaperDef struct {
	Code string
	Name string
	W, H float64
}

var pdfPapers = []pdfPaperDef{
	{"A3", "A3 (297×420mm)", 841.89, 1190.55},
	{"A4", "A4 (210×297mm)", 595.28, 841.89},
	{"A5", "A5 (148×210mm)", 419.53, 595.28},
	{"B5", "B5 (176×250mm)", 498.90, 708.66},
	{"大度16开", "大度16开 (210×285mm)", 595.28, 807.87},
	{"正度16开", "正度16开 (185×260mm)", 523.15, 736.06},
	{"大度32开", "大度32开 (140×203mm)", 396.85, 574.80},
	{"正度32开", "正度32开 (130×184mm)", 368.50, 521.57},
	{"A4筒子页半页", "A4筒子页半页 (148.5×210mm)", 420.94, 595.28},
}

func findPaper(code string) pdfPaperDef {
	for _, p := range pdfPapers {
		if p.Code == code {
			return p
		}
	}
	return pdfPapers[1] // A4
}

// pdfImageRef 已注册图片及其原始像素尺寸。
type pdfImageRef struct {
	Name    string
	Width   int
	Height  int
	Loaded  bool
}

// embedFileImage 读取本地图片（JPEG/PNG/GIF）并注册为 PDF XObject。
// JPEG(RGB/Gray) 直接 DCTDecode 嵌入以保留体积；PNG/CMYK 解码为 RGB 后 FlateDecode 嵌入。
func (d *pdfDoc) embedFileImage(path string) (*pdfImageRef, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("无法解析图片 %s: %v", path, err)
	}
	name := fmt.Sprintf("Im%d", len(d.images))
	filter, cs := "FlateDecode", "DeviceRGB"
	stream := raw
	if format == "jpeg" {
		// 通过 ColorModel 判断是否为 CMYK / Gray
		switch {
		case cfg.ColorModel == color.GrayModel:
			cs = "DeviceGray"
		case cfg.ColorModel == color.CMYKModel:
			// CMYK 解码转 RGB 以避免反色
			stream, err = rgbBytesFromImage(path)
			if err != nil {
				return nil, err
			}
		default:
			filter = "DCTDecode"
		}
	} else {
		stream, err = rgbBytesFromImage(path)
		if err != nil {
			return nil, err
		}
	}
	d.addImage(name, filter, cs, cfg.Width, cfg.Height, stream)
	return &pdfImageRef{Name: name, Width: cfg.Width, Height: cfg.Height, Loaded: true}, nil
}

func rgbBytesFromImage(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	rgb := make([]byte, 0, w*h*3)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			rgb = append(rgb, byte(r>>8), byte(g>>8), byte(bl>>8))
		}
	}
	var comp bytes.Buffer
	zw := zlib.NewWriter(&comp)
	if _, err := zw.Write(rgb); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return comp.Bytes(), nil
}

// drawImage 在矩形 (x, y, w, h) 内绘制图片；fit=contain 完整显示留白，fit=cover 填满裁剪。
func (d *pdfDoc) drawImage(ref *pdfImageRef, x, y, w, h float64, fit string) {
	if ref == nil || !ref.Loaded || w <= 0 || h <= 0 {
		return
	}
	iw, ih := float64(ref.Width), float64(ref.Height)
	if iw <= 0 || ih <= 0 {
		return
	}
	scale := 1.0
	if fit == "cover" {
		scale = maxFloat(w/iw, h/ih)
	} else {
		scale = minFloat(w/iw, h/ih)
	}
	dw, dh := iw*scale, ih*scale
	dx, dy := x+(w-dw)/2, y+(h-dh)/2
	clip := ""
	if fit == "cover" {
		clip = fmt.Sprintf("q %.2f %.2f %.2f %.2f re W n\n", x, y, w, h)
	}
	d.cur.content.WriteString(fmt.Sprintf("%s q %.2f 0 0 %.2f %.2f %.2f cm /%s Do Q\n",
		clip, dw, dh, dx, dy, ref.Name))
	if fit == "cover" {
		d.cur.content.WriteString("Q\n")
	}
}

// textVertical 竖排绘制文本（逐字自上而下，从 x 列开始，topY 为顶部基线）。
func (d *pdfDoc) textVertical(x, topY, size, step float64, text string, r, g, b float64, fauxBold bool) {
	if text == "" {
		return
	}
	if step <= 0 {
		step = size * 1.18
	}
	y := topY
	for _, ch := range text {
		gid := d.font.glyphIndex(ch)
		if gid != 0 {
			d.usedGlyphs[gid] = true
		}
		mode := 0
		if fauxBold {
			mode = 2
		}
		// 竖排时标点（，。、：；）整体居中偏右上，简单按字位左移处理
		ox := 0.0
		if strings.ContainsRune("，。、：；！？", ch) {
			ox = size * 0.22
		}
		d.cur.content.WriteString(fmt.Sprintf("q %.3f %.3f %.3f rg %.3f %.3f %.3f RG 0.4 w %d Tr BT /F1 %.2f Tf 1 0 0 1 %.2f %.2f Tm <%04X> Tj ET Q\n",
			r, g, b, r, g, b, mode, size, x+ox, y, gid))
		y -= step
	}
}

// drawCropMarks 按出血位绘制四角裁切标记（在成品尺寸外）。
func (d *pdfDoc) drawCropMarks(bleed float64) {
	if bleed <= 0 {
		return
	}
	mark := 14.0
	gap := 3.0
	r, g, b := 0.0, 0.0, 0.0
	// 左下
	d.line(0, bleed+gap, mark, bleed+gap, 0.5, r, g, b)
	d.line(bleed+gap, 0, bleed+gap, mark, 0.5, r, g, b)
	// 右下
	d.line(d.widthPt-mark, bleed+gap, d.widthPt, bleed+gap, 0.5, r, g, b)
	d.line(d.widthPt-bleed-gap, 0, d.widthPt-bleed-gap, mark, 0.5, r, g, b)
	// 左上
	d.line(0, d.heightPt-bleed-gap, mark, d.heightPt-bleed-gap, 0.5, r, g, b)
	d.line(bleed+gap, d.heightPt-mark, bleed+gap, d.heightPt, 0.5, r, g, b)
	// 右上
	d.line(d.widthPt-mark, d.heightPt-bleed-gap, d.widthPt, d.heightPt-bleed-gap, 0.5, r, g, b)
	d.line(d.widthPt-bleed-gap, d.heightPt-mark, d.widthPt-bleed-gap, d.heightPt, 0.5, r, g, b)
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

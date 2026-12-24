package clan

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// ---------- 零依赖中文 PDF 生成器（嵌入思源宋体 TTF，Type0 / Identity-H）----------

type ttfFont struct {
	raw        []byte
	unitsPerEm uint16
	numGlyphs  uint16
	numHMetric uint16
	hmtxOff    int
	cmapOff    int
	cmapFormat int
}

func loadTTF(path string) (*ttfFont, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) < 12 {
		return nil, fmt.Errorf("字体文件无效")
	}
	numTables := int(binary.BigEndian.Uint16(raw[4:6]))
	tables := map[string][2]int{}
	for i := 0; i < numTables; i++ {
		off := 12 + i*16
		if off+16 > len(raw) {
			break
		}
		tag := string(raw[off : off+4])
		toff := int(binary.BigEndian.Uint32(raw[off+8 : off+12]))
		tlen := int(binary.BigEndian.Uint32(raw[off+12 : off+16]))
		tables[tag] = [2]int{toff, tlen}
	}
	head, ok1 := tables["head"]
	hhea, ok2 := tables["hhea"]
	hmtx, ok3 := tables["hmtx"]
	maxp, ok4 := tables["maxp"]
	cmap, ok5 := tables["cmap"]
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		return nil, fmt.Errorf("字体缺少必要表")
	}
	f := &ttfFont{raw: raw}
	f.unitsPerEm = binary.BigEndian.Uint16(raw[head[0]+18 : head[0]+20])
	f.numHMetric = binary.BigEndian.Uint16(raw[hhea[0]+34 : hhea[0]+36])
	f.numGlyphs = binary.BigEndian.Uint16(raw[maxp[0]+4 : maxp[0]+6])
	f.hmtxOff = hmtx[0]
	// 解析 cmap 选择最佳子表
	base := cmap[0]
	n := int(binary.BigEndian.Uint16(raw[base+2 : base+4]))
	bestScore := -1
	for i := 0; i < n; i++ {
		rec := base + 4 + i*8
		pid := binary.BigEndian.Uint16(raw[rec : rec+2])
		eid := binary.BigEndian.Uint16(raw[rec+2 : rec+4])
		sub := base + int(binary.BigEndian.Uint32(raw[rec+4:rec+8]))
		if sub+2 > len(raw) {
			continue
		}
		format := int(binary.BigEndian.Uint16(raw[sub : sub+2]))
		score := 0
		switch {
		case pid == 3 && eid == 10 && format == 12:
			score = 100
		case pid == 3 && eid == 1 && format == 4:
			score = 90
		case pid == 0 && (format == 4 || format == 12):
			score = 80
		}
		if score > bestScore {
			bestScore = score
			f.cmapOff = sub
			f.cmapFormat = format
		}
	}
	if f.cmapOff == 0 {
		return nil, fmt.Errorf("字体无可用 cmap 子表")
	}
	return f, nil
}

// glyphIndex 查 Unicode 字符对应的 glyph id。
func (f *ttfFont) glyphIndex(r rune) uint16 {
	raw := f.raw
	off := f.cmapOff
	if f.cmapFormat == 12 {
		nGroups := int(binary.BigEndian.Uint32(raw[off+12 : off+16]))
		lo, hi := 0, nGroups-1
		for lo <= hi {
			mid := (lo + hi) / 2
			g := off + 16 + mid*12
			start := binary.BigEndian.Uint32(raw[g : g+4])
			end := binary.BigEndian.Uint32(raw[g+4 : g+8])
			if uint32(r) < start {
				hi = mid - 1
			} else if uint32(r) > end {
				lo = mid + 1
			} else {
				startGid := binary.BigEndian.Uint32(raw[g+8 : g+12])
				return uint16(startGid + uint32(r) - start)
			}
		}
		return 0
	}
	// format 4
	if r > 0xFFFF {
		return 0
	}
	code := uint16(r)
	segCount := int(binary.BigEndian.Uint16(raw[off+6:off+8])) / 2
	endBase := off + 14
	startBase := endBase + segCount*2 + 2
	deltaBase := startBase + segCount*2
	rangeBase := deltaBase + segCount*2
	for i := 0; i < segCount; i++ {
		endCode := binary.BigEndian.Uint16(raw[endBase+i*2 : endBase+i*2+2])
		if endCode < code {
			continue
		}
		startCode := binary.BigEndian.Uint16(raw[startBase+i*2 : startBase+i*2+2])
		if startCode > code {
			return 0
		}
		delta := binary.BigEndian.Uint16(raw[deltaBase+i*2 : deltaBase+i*2+2])
		rangeOff := binary.BigEndian.Uint16(raw[rangeBase+i*2 : rangeBase+i*2+2])
		if rangeOff == 0 {
			return code + delta
		}
		addr := rangeBase + i*2 + int(rangeOff) + int(code-startCode)*2
		if addr+2 > len(raw) {
			return 0
		}
		gid := binary.BigEndian.Uint16(raw[addr : addr+2])
		if gid == 0 {
			return 0
		}
		return gid + delta
	}
	return 0
}

// advanceWidth 取字形宽度（font units）。
func (f *ttfFont) advanceWidth(gid uint16) uint16 {
	if gid >= f.numHMetric {
		gid = f.numHMetric - 1
	}
	off := f.hmtxOff + int(gid)*4
	if off+2 > len(f.raw) {
		return f.unitsPerEm / 2
	}
	return binary.BigEndian.Uint16(f.raw[off : off+2])
}

// PDF 文档构建
type pdfPage struct {
	content  strings.Builder
	noGutter bool
}

type pdfDoc struct {
	font       *ttfFont
	pages      []*pdfPage
	cur        *pdfPage
	usedGlyphs map[uint16]bool
	widthPt    float64
	heightPt   float64
	curY       float64
	images     []*pdfImage
	marginL    float64
	marginR    float64
	marginTop  float64
	marginBot  float64
	headerLine bool
	folioSplit bool  // 筒子页对开：左右半叶交替排版
	slot       int   // 0=左半叶, 1=右半叶
	halfW      float64
}

// left/right 返回当前半叶（或整页）的正文左右边界。
func (d *pdfDoc) left() float64 {
	if d.folioSplit && d.slot == 1 {
		return d.halfW + d.marginL/2
	}
	return d.marginL
}
func (d *pdfDoc) right() float64 {
	if d.folioSplit && d.slot == 0 {
		return d.halfW - d.marginL/2
	}
	return d.widthPt - d.marginR
}

type pdfImage struct {
	name       string // 资源名，如 Im0
	objNum     int
	widthPx    int
	heightPx   int
	filter     string // DCTDecode / FlateDecode
	colorSpace string // DeviceRGB / DeviceCMYK / DeviceGray
	stream     []byte
}

const (
	pdfPageW = 595.28 // A4 宽 pt
	pdfPageH = 841.89 // A4 高 pt
	pdfMarginL = 56.0
	pdfMarginR = 56.0
	pdfMarginTop = 56.0
	pdfMarginBottom = 52.0
)

func newPDFDoc(font *ttfFont) *pdfDoc {
	return newPDFDocWithSize(font, pdfPageW, pdfPageH)
}

// newPDFDocWithSize 支持自定义纸张尺寸的 PDF 文档（单位 pt）。
func newPDFDocWithSize(font *ttfFont, w, h float64) *pdfDoc {
	d := &pdfDoc{
		font: font, usedGlyphs: map[uint16]bool{},
		widthPt: w, heightPt: h,
		marginL: pdfMarginL, marginR: pdfMarginR,
		marginTop: pdfMarginTop, marginBot: pdfMarginBottom,
		headerLine: true,
	}
	d.addPage()
	return d
}

func (d *pdfDoc) addPage() {
	if d.folioSplit && d.slot == 0 {
		d.slot = 1
		d.curY = d.heightPt - d.marginTop
		return
	}
	d.slot = 0
	p := &pdfPage{}
	d.pages = append(d.pages, p)
	d.cur = p
	d.curY = d.heightPt - d.marginTop
	if d.headerLine {
		p.content.WriteString(fmt.Sprintf("0.122 0.267 0.2 RG 0.6 w %.2f %.2f m %.2f %.2f l S\n", d.left(), d.curY+10, d.right(), d.curY+10))
	}
}

// newPageIfNeeded 剩余空间不足时自动换页。
func (d *pdfDoc) ensureSpace(need float64) {
	if d.curY-need < d.marginBot {
		d.addPage()
	}
}

// textWidth 计算文本宽度（pt）。
func (d *pdfDoc) textWidth(text string, size float64) float64 {
	w := 0.0
	for _, r := range text {
		gid := d.font.glyphIndex(r)
		w += float64(d.font.advanceWidth(gid)) * size / float64(d.font.unitsPerEm)
	}
	return w
}

// text 在指定坐标绘制文本（y 为基线，PDF 坐标自底向上）。
func (d *pdfDoc) text(x, y, size float64, text string, r, g, b float64, fauxBold bool) {
	if text == "" {
		return
	}
	var hex strings.Builder
	for _, ch := range text {
		gid := d.font.glyphIndex(ch)
		if gid != 0 {
			d.usedGlyphs[gid] = true
		}
		hex.WriteString(fmt.Sprintf("%04X", gid))
	}
	mode := 0
	if fauxBold {
		mode = 2 // 填充+描边模拟粗体
	}
	d.cur.content.WriteString(fmt.Sprintf("q %.3f %.3f %.3f rg %.3f %.3f %.3f RG 0.4 w %d Tr BT /F1 %.2f Tf 1 0 0 1 %.2f %.2f Tm <%s> Tj ET Q\n",
		r, g, b, r, g, b, mode, size, x, y, hex.String()))
}

// textCentered 居中绘制文本。
func (d *pdfDoc) textCentered(y, size float64, text string, r, g, b float64, fauxBold bool) {
	w := d.textWidth(text, size)
	x := (d.widthPt - w) / 2
	d.text(x, y, size, text, r, g, b, fauxBold)
}

// line 绘制线段。
func (d *pdfDoc) line(x1, y1, x2, y2, width, r, g, b float64) {
	d.cur.content.WriteString(fmt.Sprintf("q %.3f %.3f %.3f RG %.2f w %.2f %.2f m %.2f %.2f l S Q\n", r, g, b, width, x1, y1, x2, y2))
}

// rect 绘制矩形边框。
func (d *pdfDoc) rect(x, y, w, h, width, r, g, b float64) {
	d.cur.content.WriteString(fmt.Sprintf("q %.3f %.3f %.3f RG %.2f w %.2f %.2f %.2f %.2f re S Q\n", r, g, b, width, x, y, w, h))
}

// fillRect 填充矩形。
func (d *pdfDoc) fillRect(x, y, w, h, r, g, b float64) {
	d.cur.content.WriteString(fmt.Sprintf("q %.3f %.3f %.3f rg %.2f %.2f %.2f %.2f re f Q\n", r, g, b, x, y, w, h))
}

// fillRoundRect 填充圆角矩形（用于世代标签等）。
func (d *pdfDoc) fillRoundRect(x, y, w, h, rad, r, g, b float64) {
	if rad > w/2 {
		rad = w / 2
	}
	if rad > h/2 {
		rad = h / 2
	}
	k := 0.55228475 * rad
	d.cur.content.WriteString(fmt.Sprintf(
		"q %.3f %.3f %.3f rg %.2f %.2f m %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c f Q\n",
		r, g, b,
		x+rad, y,
		x+w-rad, y, x+w-rad+k, y, x+w, y+rad-k, x+w, y+rad,
		x+w, y+h-rad, x+w, y+h-rad+k, x+w-rad+k, y+h, x+w-rad, y+h,
		x+rad, y+h, x+rad-k, y+h, x, y+h-rad+k, x, y+h-rad,
		x, y+rad, x, y+rad-k, x+rad-k, y, x+rad, y,
	))
}

// dashedLine 绘制虚线（用于资料来源分隔）。
func (d *pdfDoc) dashedLine(x1, y1, x2, y2, width, dash, r, g, b float64) {
	dx, dy := x2-x1, y2-y1
	length := math.Sqrt(dx*dx + dy*dy)
	if length <= 0 {
		return
	}
	if dash <= 0 {
		dash = 4
	}
	ux, uy := dx/length, dy/length
	step := dash * 2
	for s := 0.0; s < length; s += step {
		e := s + dash
		if e > length {
			e = length
		}
		d.line(x1+ux*s, y1+uy*s, x1+ux*e, y1+uy*e, width, r, g, b)
	}
}

// wrapLines 将文本按指定字号与最大宽度拆成行（不绘制，供卡片高度预估与绘制复用）。
func (d *pdfDoc) wrapLines(text string, size, maxW float64) []string {
	lines := []string{}
	cur := ""
	curW := 0.0
	for _, ch := range text {
		if ch == '\n' {
			lines = append(lines, cur)
			cur, curW = "", 0
			continue
		}
		cw := d.textWidth(string(ch), size)
		if curW+cw > maxW && cur != "" {
			lines = append(lines, cur)
			cur, curW = string(ch), cw
		} else {
			cur += string(ch)
			curW += cw
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// writeParagraph 从当前游标写入自动换行段落。
func (d *pdfDoc) writeParagraph(text string, size, lineGap float64, r, g, b float64, indent float64, fauxBold bool) {
	d.writeParagraphAt(d.left()+indent, d.right()-indent, text, size, lineGap, r, g, b, fauxBold)
}

// writeParagraphAt 在指定左边界与宽度处写入自动换行段落（返回实际行数）。
func (d *pdfDoc) writeParagraphAt(x, maxRight float64, text string, size, lineGap float64, r, g, b float64, fauxBold bool) int {
	maxW := maxRight - x
	lines := []string{}
	cur := ""
	curW := 0.0
	for _, ch := range text {
		if ch == '\n' {
			lines = append(lines, cur)
			cur = ""
			curW = 0
			continue
		}
		cw := d.textWidth(string(ch), size)
		if curW+cw > maxW && cur != "" {
			lines = append(lines, cur)
			cur = string(ch)
			curW = cw
		} else {
			cur += string(ch)
			curW += cw
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	for _, ln := range lines {
		d.ensureSpace(size + lineGap)
		d.text(x, d.curY-size, size, ln, r, g, b, fauxBold)
		d.curY -= size + lineGap
	}
	return len(lines)
}

// addImage 注册图片资源并返回 PDF 资源名（如 Im0）。
func (d *pdfDoc) addImage(name, filter, colorSpace string, w, h int, stream []byte) string {
	img := &pdfImage{
		name: name, widthPx: w, heightPx: h,
		filter: filter, colorSpace: colorSpace, stream: stream,
	}
	d.images = append(d.images, img)
	return name
}

// save 序列化 PDF 字节。
func (d *pdfDoc) save() []byte {
	f := d.font
	var buf bytes.Buffer
	offsets := map[int]int{}
	pageCount := len(d.pages)
	imgBase := 7 + pageCount*2
	for i, img := range d.images {
		img.objNum = imgBase + i
		img.name = fmt.Sprintf("Im%d", i)
	}
	objCount := 6 + pageCount*2 + len(d.images)
	writeObj := func(num int, body string) {
		offsets[num] = buf.Len()
		buf.WriteString(fmt.Sprintf("%d 0 obj\n%s\nendobj\n", num, body))
	}
	buf.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")

	// 1 Catalog
	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	// 2 Pages
	kids := []string{}
	for i := 0; i < len(d.pages); i++ {
		kids = append(kids, fmt.Sprintf("%d 0 R", 7+i))
	}
	writeObj(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(d.pages)))
	// 3 Type0 Font
	writeObj(3, "<< /Type /Font /Subtype /Type0 /BaseFont /SourceHanSerifSC /Encoding /Identity-H /DescendantFonts [4 0 R] >>")
	// 4 CIDFont：W 宽度数组（稀疏，按 gid 排序）
	gids := make([]int, 0, len(d.usedGlyphs))
	for g := range d.usedGlyphs {
		gids = append(gids, int(g))
	}
	sort.Ints(gids)
	var wb strings.Builder
	wb.WriteString("[")
	for i, g := range gids {
		adv := float64(f.advanceWidth(uint16(g))) * 1000 / float64(f.unitsPerEm)
		wb.WriteString(fmt.Sprintf("%d [%d] ", g, int(adv+0.5)))
		_ = i
	}
	wb.WriteString("]")
	writeObj(4, fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /SourceHanSerifSC /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor 5 0 R /DW 1000 /W %s >>", wb.String()))
	// 5 FontDescriptor
	writeObj(5, "<< /Type /FontDescriptor /FontName /SourceHanSerifSC /Flags 4 /FontBBox [-1000 -1000 3000 2000] /ItalicAngle 0 /Ascent 880 /Descent -120 /CapHeight 700 /StemV 80 /FontFile2 6 0 R >>")
	// 6 FontFile2（zlib 压缩嵌入）
	var comp bytes.Buffer
	zw := zlib.NewWriter(&comp)
	_, _ = zw.Write(f.raw)
	_ = zw.Close()
	offsets[6] = buf.Len()
	buf.WriteString(fmt.Sprintf("6 0 obj\n<< /Length %d /Length1 %d /Filter /FlateDecode >>\nstream\n", comp.Len(), len(f.raw)))
	buf.Write(comp.Bytes())
	buf.WriteString("\nendstream\nendobj\n")

	// 页面共享的 XObject 资源字典
	xobj := ""
	if len(d.images) > 0 {
		parts := []string{}
		for _, img := range d.images {
			parts = append(parts, fmt.Sprintf("/%s %d 0 R", img.name, img.objNum))
		}
		xobj = " /XObject << " + strings.Join(parts, " ") + " >>"
	}
	// 页面与内容流
	for i, p := range d.pages {
		pageNum := 7 + i
		contentNum := 7 + pageCount + i
		writeObj(pageNum, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << /F1 3 0 R >>%s >> /Contents %d 0 R >>",
			d.widthPt, d.heightPt, xobj, contentNum))
		content := p.content.String()
		offsets[contentNum] = buf.Len()
		buf.WriteString(fmt.Sprintf("%d 0 obj\n<< /Length %d >>\nstream\n%s\nendstream\nendobj\n", contentNum, len(content), content))
	}
	// 图片 XObject
	for _, img := range d.images {
		offsets[img.objNum] = buf.Len()
		buf.WriteString(fmt.Sprintf("%d 0 obj\n<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /%s /BitsPerComponent 8 /Filter /%s /Length %d >>\nstream\n",
			img.objNum, img.widthPx, img.heightPx, img.colorSpace, img.filter, len(img.stream)))
		buf.Write(img.stream)
		buf.WriteString("\nendstream\nendobj\n")
	}
	// xref
	xrefOff := buf.Len()
	buf.WriteString(fmt.Sprintf("xref\n0 %d\n", objCount+1))
	buf.WriteString("0000000000 65535 f \n")
	for i := 1; i <= objCount; i++ {
		buf.WriteString(fmt.Sprintf("%010d 00000 n \n", offsets[i]))
	}
	buf.WriteString(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", objCount+1, xrefOff))
	return buf.Bytes()
}

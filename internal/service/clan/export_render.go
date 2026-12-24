package clan

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ---------- 成谱 PDF 渲染引擎（版式 / 封面 / 前后置 / 装帧 / 印刷参数）----------

const (
	mmToPt = 72.0 / 25.4
	inkR, inkG, inkB   = 0.122, 0.267, 0.200 // 墨绿 #1F4433
	paperR, paperG, paperB = 0.961, 0.949, 0.922 // 宣纸米白 #F5F2EB
	goldR, goldG, goldB = 0.902, 0.788, 0.416 // 泥金 #E6C96A
	cinR, cinG, cinB   = 0.659, 0.267, 0.259 // 朱砂 #A94442
	darkR, darkG, darkB = 0.212, 0.212, 0.212
	greyR, greyG, greyB = 0.420, 0.420, 0.420
	// 人物卡片配色（对齐参考样式）
	cardBgR, cardBgG, cardBgB     = 0.992, 0.984, 0.965 // 卡片底 #FDFBF6
	cardBorderR, cardBorderG, cardBorderB = 0.847, 0.757, 0.553 // 泥金细框 #D8C18D
	tagBgR, tagBgG, tagBgB        = 0.953, 0.910, 0.808 // 世代标签底 #F3E8CE
	tagTextR, tagTextG, tagTextB  = 0.545, 0.412, 0.216 // 世代标签文字 #8B6937
	goldTxtR, goldTxtG, goldTxtB  = 0.604, 0.486, 0.267 // 金褐文字（唯一ID / 亲属标签）
	hiBgR, hiBgG, hiBgB           = 0.980, 0.953, 0.894 // 亲属高亮条底 #FAF3E4
	hiBarR, hiBarG, hiBarB        = 0.796, 0.647, 0.353 // 亲属高亮左侧竖条
	labelR, labelG, labelB        = 0.545, 0.525, 0.490 // 小节标题灰褐
	valR, valG, valB              = 0.243, 0.243, 0.243 // 正文深灰
	footR, footG, footB           = 0.576, 0.557, 0.522 // 脚注浅灰
	dashR, dashG, dashB           = 0.851, 0.816, 0.741 // 分隔虚线
)

type exportPerson struct {
	ID          int64
	Name        string
	Gen         int64
	GenLabel    string
	Gender      string
	PType       string
	Rank        int64
	RankLabel   string
	Code        string
	Father      personRef
	Grandfather personRef
	Mother      personRef
	Spouses     []personRef
	Children    []personRef
	Birth       string
	Death       string
	IsAlive     string
	Zi          string
	Hao         string
	GenName     string
	Remark      string
	Biography   string
	DataSource  string
}

type exportData struct {
	Persons     []exportPerson
	ProjName    string
	HallName    string
	Desc        string
	BranchCount int64
	MaxGen      int64
	GenCounts   []map[string]any
}

func loadClanFont() (*ttfFont, error) {
	for _, p := range []string{
		filepath.Join("resources", "fonts", "SourceHanSerifSC-Regular.ttf"),
		filepath.Join("..", "resources", "fonts", "SourceHanSerifSC-Regular.ttf"),
		filepath.Join("..", "..", "resources", "fonts", "SourceHanSerifSC-Regular.ttf"),
	} {
		if _, err := os.Stat(p); err == nil {
			return loadTTF(p)
		}
	}
	return nil, stateErr("字体文件 resources/fonts/SourceHanSerifSC-Regular.ttf 缺失，无法生成 PDF")
}

// resolveAssetPath 将前端路径（/jpeg/xxx、/export-assets/xxx、相对路径）解析为本地文件。
func resolveAssetPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	p = strings.TrimPrefix(p, "/jpeg/")
	p = strings.TrimPrefix(p, "/export-assets/")
	p = strings.TrimPrefix(p, "export-assets/")
	if filepath.IsAbs(p) {
		return p
	}
	for _, base := range []string{".", "..", "../.."} {
		for _, sub := range []string{"", "data/", "data/export_assets/"} {
			cand := filepath.Join(base, sub, p)
			if st, err := os.Stat(cand); err == nil && !st.IsDir() {
				return cand
			}
		}
	}
	// 尝试 D:/luoshijiapu/jpeg 原图目录
	for _, base := range []string{"D:/luoshijiapu/jpeg", "D:/luoshijiapu/md/pages"} {
		cand := filepath.Join(base, filepath.Base(p))
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand
		}
	}
	return ""
}

func loadExportData(cfg ExportConfig) (*exportData, error) {
	meta, _ := qOne("SELECT * FROM project_meta WHERE id=1")
	d := &exportData{}
	if meta != nil {
		d.ProjName = strings.TrimSpace(strVal(meta["project_name"]))
		d.HallName = strVal(meta["hall_name"])
		d.Desc = strVal(meta["description"])
	}
	if strings.TrimSpace(cfg.FamilyName) != "" {
		d.ProjName = strings.TrimSpace(cfg.FamilyName)
	}
	if strings.TrimSpace(cfg.HallName) != "" {
		d.HallName = strings.TrimSpace(cfg.HallName)
	}
	where := "flag=1 AND archive_status='正常'"
	args := []any{}
	if cfg.BranchID > 0 {
		where += " AND branch_id=?"
		args = append(args, cfg.BranchID)
	}
	if !cfg.IncludeUnmarriedDaughters {
		where += " AND person_type <> '未婚女儿'"
	}
	if !cfg.IncludeMarriedDaughters {
		where += " AND person_type <> '出嫁女儿'"
	}
	persons, err := qList("SELECT * FROM person WHERE "+where+" ORDER BY generation ASC, rank ASC, id ASC", args...)
	if err != nil {
		return nil, err
	}
	byCode, byID, err := cardIndex()
	if err != nil {
		return nil, err
	}
	for _, p := range persons {
		card := buildPersonCardFromRow(p, byCode, byID)
		d.Persons = append(d.Persons, exportPerson{
			ID: card.ID, Name: card.Name, Gen: card.Generation,
			GenLabel: card.GenLabel, Gender: card.Gender,
			PType: card.PType, Rank: toInt64(p["rank"]), RankLabel: card.RankLabel,
			Code: card.Code, Father: card.Father, Grandfather: card.Grandfather,
			Mother: card.Mother, Spouses: card.Spouses, Children: card.Children,
			Birth: card.BirthDate, Death: card.DeathDate,
			IsAlive: card.IsAlive, Zi: card.Zi, Hao: card.Hao,
			GenName: card.GenNameRel, Remark: card.Remark,
			Biography: card.Biography, DataSource: card.DataSource,
		})
	}
	d.BranchCount, _ = qCount("SELECT COUNT(*) FROM branch WHERE flag=1")
	d.GenCounts, _ = qList("SELECT generation, COUNT(*) AS c FROM person WHERE "+where+" GROUP BY generation ORDER BY generation", args...)
	for _, g := range d.GenCounts {
		if v := toInt64(g["generation"]); v > d.MaxGen {
			d.MaxGen = v
		}
	}
	return d, nil
}

// BuildExportPDF 依据完整配置生成族谱 PDF 字节。
func BuildExportPDF(raw map[string]any) ([]byte, error) {
	cfg, err := ValidateExportConfig(raw)
	if err != nil {
		return nil, err
	}
	return renderExportPDF(cfg)
}

func renderExportPDF(cfg ExportConfig) ([]byte, error) {
	font, err := loadClanFont()
	if err != nil {
		return nil, err
	}
	data, err := loadExportData(cfg)
	if err != nil {
		return nil, err
	}
	// 计算生效纸张与出血
	paper := findPaper(cfg.PaperSize)
	pageW, pageH := paper.W, paper.H
	if cfg.FolioEnabled {
		if cfg.FolioSheet == "A3" {
			pageW, pageH = 841.89, 595.28 // A3 横
		} else {
			pageW, pageH = 595.28, 420.94 // A4 横
		}
	}
	bleed := 0.0
	if cfg.PrintSpec.Enabled {
		bleed = cfg.PrintSpec.BleedMm * mmToPt
	}
	if bleed > 0 {
		pageW += bleed * 2
		pageH += bleed * 2
	}
	doc := newPDFDocWithSize(font, pageW, pageH)
	doc.headerLine = false
	doc.marginL = pdfMarginL + bleed
	doc.marginR = pdfMarginR + bleed
	doc.marginTop = pdfMarginTop + bleed
	doc.marginBot = pdfMarginBottom + bleed
	doc.halfW = (pageW - bleed*2) / 2
	if cfg.PrintSpec.Enabled && cfg.PrintSpec.BindingGutterMm > 0 {
		if cfg.Binding == "right" {
			doc.marginR += cfg.PrintSpec.BindingGutterMm * mmToPt
		} else {
			doc.marginL += cfg.PrintSpec.BindingGutterMm * mmToPt
		}
	}

	// 1. 封面（整页）
	renderCover(doc, cfg, data)
	// 2. 前置页面（整页，兼容旧 preface 字段）
	front := append([]CustomPageItem{}, cfg.CustomPages.FrontPages...)
	if len(front) == 0 && (strings.TrimSpace(cfg.PrefaceTitle) != "" || strings.TrimSpace(cfg.PrefaceText) != "") {
		prefaceTitle := cfg.PrefaceTitle
		if strings.TrimSpace(prefaceTitle) == "" {
			prefaceTitle = "谱  序"
		}
		front = append(front, CustomPageItem{ID: "legacy_preface", Type: "text", Title: prefaceTitle, Text: cfg.PrefaceText, Layout: "horizontal", RepeatTitleOnOverflow: true})
	}
	for _, pg := range front {
		renderCustomPage(doc, cfg, pg)
	}
	// 3. 正文（筒子页对开时启用左右半叶交替排版）
	doc.folioSplit = cfg.FolioEnabled
	doc.slot = 0
	switch cfg.Style {
	case "european_grid":
		renderEuropeanGrid(doc, cfg, data)
	case "su_vertical":
		renderSuVertical(doc, cfg, data, false)
	case "su_classic":
		renderSuVertical(doc, cfg, data, true)
	default:
		renderCardFlow(doc, cfg, data)
	}
	doc.folioSplit = false
	// 4. 后置页面（整页，兼容旧 postscript 字段）
	back := append([]CustomPageItem{}, cfg.CustomPages.BackPages...)
	if len(back) == 0 && (strings.TrimSpace(cfg.PostscriptTitle) != "" || strings.TrimSpace(cfg.PostscriptText) != "") {
		back = append(back, CustomPageItem{ID: "legacy_postscript", Type: "text", Title: cfg.PostscriptTitle, Text: cfg.PostscriptText, Layout: "horizontal", RepeatTitleOnOverflow: true})
	}
	for _, pg := range back {
		renderCustomPage(doc, cfg, pg)
	}
	// 5. 姓名索引（对开时同样分半叶）
	doc.folioSplit = cfg.FolioEnabled
	doc.slot = 0
	renderIndex(doc, cfg, data)
	doc.folioSplit = false
	// 6. 页面装饰：版心条/页码/裁切标记
	decoratePages(doc, cfg, bleed)
	return doc.save(), nil
}

// ---------- 封面 ----------

func renderCover(doc *pdfDoc, cfg ExportConfig, data *exportData) {
	W, H := doc.widthPt, doc.heightPt
	doc.fillRect(0, 0, W, H, paperR, paperG, paperB)
	style := cfg.CoverStyle
	if cfg.CoverMode == "image" {
		if p := resolveAssetPath(cfg.CoverImagePath); p != "" {
			if img, err := doc.embedFileImage(p); err == nil {
				doc.drawImage(img, 0, 0, W, H, "cover")
				return
			}
		}
	}
	switch style {
	case "minimal":
		doc.rect(48, 48, W-96, H-96, 0.8, inkR, inkG, inkB)
	case "imperial":
		// 泥金回纹装饰边框
		doc.rect(28, 28, W-56, H-56, 3.0, goldR, goldG, goldB)
		doc.rect(38, 38, W-76, H-76, 0.8, inkR, inkG, inkB)
		doc.rect(48, 48, W-96, H-96, 0.5, goldR, goldG, goldB)
		for x := 54.0; x < W-60; x += 26 {
			doc.rect(x, 34, 14, 8, 0.6, goldR, goldG, goldB)
			doc.rect(x, H-42, 14, 8, 0.6, goldR, goldG, goldB)
		}
	default: // classic
		doc.rect(36, 36, W-72, H-72, 2.0, inkR, inkG, inkB)
		doc.rect(44, 44, W-88, H-88, 0.6, inkR, inkG, inkB)
	}
	// 题签框
	titleTop := H * 0.74
	doc.rect(W*0.22, titleTop-150, W*0.56, 185, 0.8, goldR, goldG, goldB)
	titleSize := 40.0
	if len([]rune(data.ProjName)) > 14 {
		titleSize = 30.0
	}
	if len([]rune(data.ProjName)) > 22 {
		titleSize = 24.0
	}
	doc.textCentered(titleTop, titleSize, data.ProjName, inkR, inkG, inkB, true)
	if data.HallName != "" {
		doc.textCentered(titleTop-56, 20, "堂号 · "+data.HallName, goldR, goldG, goldB, false)
	}
	doc.line(W*0.28, titleTop-90, W*0.72, titleTop-90, 0.8, goldR, goldG, goldB)
	doc.textCentered(titleTop-128, 15, fmt.Sprintf("全谱共 %d 人 · %d 世 · %d 个房派", len(data.Persons), data.MaxGen, data.BranchCount), darkR, darkG, darkB, false)
	// 朱砂印章
	sealS := 46.0
	doc.rect(W*0.78, H*0.28, sealS, sealS, 1.6, cinR, cinG, cinB)
	doc.text(W*0.78+10, H*0.28+28, 16, "宗谱", cinR, cinG, cinB, true)
	doc.textCentered(H*0.21, 14, "脉迹 KinTrace · 敬制", goldR, goldG, goldB, false)
	doc.textCentered(H*0.18, 11, time.Now().Format("2006 年 01 月 02 日"), goldR, goldG, goldB, false)
}

// ---------- 前后置自定义页面 ----------

func renderCustomPage(doc *pdfDoc, cfg ExportConfig, pg CustomPageItem) {
	if pg.Type == "blank" {
		doc.addPage()
		doc.cur.noGutter = true
		return
	}
	if pg.Type == "image" {
		doc.addPage()
		doc.cur.noGutter = true
		if strings.TrimSpace(pg.Title) != "" {
			doc.textCentered(doc.curY-24, 20, pg.Title, inkR, inkG, inkB, true)
			doc.curY -= 48
		}
		if p := resolveAssetPath(pg.ImagePath); p != "" {
			if img, err := doc.embedFileImage(p); err == nil {
				availH := doc.curY - doc.marginBot - 40
				availW := doc.widthPt - doc.marginL - doc.marginR
				fit := pg.Fit
				if fit == "" {
					fit = "contain"
				}
				doc.drawImage(img, doc.marginL, doc.marginBot+30, availW, availH, fit)
			}
		}
		if strings.TrimSpace(pg.Caption) != "" {
			doc.textCentered(doc.marginBot+20, 11, pg.Caption, greyR, greyG, greyB, false)
		}
		return
	}
	// 文字页（横排 / 竖排，自动续页）
	title := strings.TrimSpace(pg.Title)
	if pg.Layout == "vertical" {
		renderVerticalTextPage(doc, title, pg.Text, pg.RepeatTitleOnOverflow)
		return
	}
	doc.addPage()
	doc.cur.noGutter = true
	first := true
	drawTitle := func() {
		if title != "" {
			doc.textCentered(doc.curY-26, 22, title, inkR, inkG, inkB, true)
			doc.curY -= 58
		}
	}
	drawTitle()
	_ = first
	doc.writeParagraph(strings.TrimSpace(pg.Text), 12.5, 7, darkR, darkG, darkB, 0, false)
}

func renderVerticalTextPage(doc *pdfDoc, title, text string, repeatTitle bool) {
	doc.addPage()
	doc.cur.noGutter = true
	colW := 34.0
	right := doc.widthPt - doc.marginR
	top := doc.heightPt - doc.marginTop - 20
	bottom := doc.marginBot + 10
	col := 0
	startCol := func() {
		if title != "" && (repeatTitle || col == 0) {
			doc.textVertical(right-float64(col)*colW-16, top, 18, 20, title, inkR, inkG, inkB, true)
			col++
		}
	}
	startCol()
	runes := []rune(strings.TrimSpace(text))
	charsPerCol := int((top - bottom) / 18.5)
	if charsPerCol < 4 {
		charsPerCol = 4
	}
	for i := 0; i < len(runes); i += charsPerCol {
		if col > 0 && right-float64(col+1)*colW < doc.marginL {
			doc.addPage()
			col = 0
			startCol()
		}
		end := i + charsPerCol
		if end > len(runes) {
			end = len(runes)
		}
		doc.textVertical(right-float64(col+1)*colW-6, top, 12, 18.5, string(runes[i:end]), darkR, darkG, darkB, false)
		col++
	}
}

// ---------- 版式一：牒记式（卡片流式）----------

func genHeader(doc *pdfDoc, cfg ExportConfig, label string) {
	doc.ensureSpace(70)
	doc.fillRect(doc.left(), doc.curY-30, doc.right()-doc.left(), 30, inkR, inkG, inkB)
	doc.text(doc.left()+14, doc.curY-21, 15, label, 1, 1, 1, true)
	doc.curY -= 46
}

// cardRow 人物卡片中的一行高亮亲属信息。
type cardRow struct {
	label string
	ref   personRef
}

func personCardRows(p exportPerson) []cardRow {
	rows := []cardRow{}
	if p.Father.Name != "" {
		rows = append(rows, cardRow{"父", p.Father})
	}
	if p.Grandfather.Name != "" {
		rows = append(rows, cardRow{"祖父", p.Grandfather})
	}
	if p.Mother.Name != "" {
		rows = append(rows, cardRow{"母", p.Mother})
	}
	if len(p.Spouses) > 0 {
		parts := make([]string, 0, len(p.Spouses))
		for _, s := range p.Spouses {
			parts = append(parts, s.label())
		}
		rows = append(rows, cardRow{"配偶", personRef{Name: strings.Join(parts, "、")}})
	}
	if len(p.Children) > 0 {
		parts := make([]string, 0, len(p.Children))
		for _, c := range p.Children {
			parts = append(parts, c.label())
		}
		rows = append(rows, cardRow{"子女", personRef{Name: strings.Join(parts, "、")}})
	}
	return rows
}

// personCardLines 计算卡片各段文本行，供高度预估与绘制复用。
type personCardLayout struct {
	rows        []cardRow
	biogLines   []string
	remarkLines []string
	footLines   []string
	height      float64
}

func measurePersonCard(doc *pdfDoc, p exportPerson, contentW float64) personCardLayout {
	L := personCardLayout{}
	pad := 14.0
	innerW := contentW - pad*2
	L.rows = personCardRows(p)
	L.biogLines = doc.wrapLines(p.Biography, 10, innerW)
	L.remarkLines = doc.wrapLines(p.Remark, 10, innerW)
	src := strings.TrimSpace(p.DataSource)
	if src == "" {
		src = "—"
	}
	foot := fmt.Sprintf("资料来源：%s  |  ID：%s", src, p.Code)
	L.footLines = doc.wrapLines(foot, 8.5, innerW)

	// 高度累加（自顶向下）
	h := 12.0          // 顶边距
	h += 26.0          // 姓名 + 世代标签行
	h += 10.0          // 分隔线留白
	h += 18.0          // 排行/性别行
	if len(L.rows) > 0 {
		h += 4.0
		h += float64(len(L.rows)) * 20.0
	}
	if p.Biography != "" {
		h += 8.0 + 14.0 + float64(len(L.biogLines)) * 14.0
	}
	if p.Remark != "" {
		h += 8.0 + 14.0 + float64(len(L.remarkLines)) * 14.0
	}
	h += 10.0 + float64(len(L.footLines)) * 12.0
	h += 12.0 // 底边距
	L.height = h
	return L
}

// drawPersonCard 在 [top-L.height, top] 区间绘制一张人物卡片，返回卡片底部 y。
func drawPersonCard(doc *pdfDoc, p exportPerson, x, top, contentW float64, L personCardLayout) float64 {
	pad := 14.0
	innerX := x + pad
	innerW := contentW - pad*2
	bottom := top - L.height

	// 卡片背景与泥金边框
	doc.fillRect(x, bottom, contentW, L.height, cardBgR, cardBgG, cardBgB)
	doc.rect(x, bottom, contentW, L.height, 0.7, cardBorderR, cardBorderG, cardBorderB)

	y := top - 12.0
	// 1) 姓名（大字墨绿）+ 世代标签
	nameSize := 19.0
	nameW := doc.textWidth(p.Name, nameSize)
	doc.text(innerX, y-15, nameSize, p.Name, inkR, inkG, inkB, true)
	genLabel := p.GenLabel
	if genLabel == "" && p.Gen > 0 {
		genLabel = cnGeneration(p.Gen) + "世"
	}
	if genLabel != "" {
		tx := innerX + nameW + 10
		tw := doc.textWidth(genLabel, 9.5) + 14
		doc.fillRoundRect(tx, y-17, tw, 17, 3, tagBgR, tagBgG, tagBgB)
		doc.text(tx+7, y-5, 9.5, genLabel, tagTextR, tagTextG, tagTextB, false)
	}
	// 右上唯一ID
	if p.Code != "" {
		cw := doc.textWidth(p.Code, 9.0)
		doc.text(x + contentW - pad - cw, y-11, 9.0, p.Code, goldTxtR, goldTxtG, goldTxtB, false)
	}
	y -= 26.0
	doc.line(innerX, y, x+contentW-pad, y, 0.6, cardBorderR, cardBorderG, cardBorderB)
	y -= 10.0

	// 2) 排行 / 性别 行
	meta := ""
	if p.RankLabel != "" {
		meta += "排行 " + p.RankLabel + "　"
	}
	if p.Gender != "" {
		meta += "性别 " + p.Gender + "　"
	}
	if p.IsAlive != "" && p.IsAlive != "未知" {
		meta += "在世 " + p.IsAlive + "　"
	}
	if meta != "" {
		doc.text(innerX, y-6, 10, truncateToWidth(doc, meta, 10, innerW), valR, valG, valB, false)
	}
	y -= 18.0

	// 3) 亲属高亮行（浅米底 + 左侧泥金竖条）
	if len(L.rows) > 0 {
		y -= 4.0
		for _, row := range L.rows {
			label := row.label
			val := row.ref.label()
			doc.fillRect(innerX, y-18, innerW, 18, hiBgR, hiBgG, hiBgB)
			doc.fillRect(innerX, y-18, 3, 18, hiBarR, hiBarG, hiBarB)
			doc.text(innerX+10, y-6, 10, label, goldTxtR, goldTxtG, goldTxtB, true)
			doc.text(innerX+52, y-6, 10, truncateToWidth(doc, val, 10, innerW-60), valR, valG, valB, false)
			y -= 20.0
		}
	}

	// 4) 事迹简介 / 生平
	if p.Biography != "" {
		y -= 8.0
		doc.text(innerX, y-6, 9.5, "事迹简介 / 生平", labelR, labelG, labelB, false)
		y -= 14.0
		for _, ln := range L.biogLines {
			doc.text(innerX, y-6, 10, ln, valR, valG, valB, false)
			y -= 14.0
		}
	}

	// 5) 备注
	if p.Remark != "" {
		y -= 8.0
		doc.text(innerX, y-6, 9.5, "备注", labelR, labelG, labelB, false)
		y -= 14.0
		for _, ln := range L.remarkLines {
			doc.text(innerX, y-6, 10, ln, valR, valG, valB, false)
			y -= 14.0
		}
	}

	// 6) 虚线 + 资料来源 / ID 脚注
	y -= 4.0
	doc.dashedLine(innerX, y, x+contentW-pad, y, 0.5, 3, dashR, dashG, dashB)
	y -= 12.0
	for _, ln := range L.footLines {
		doc.text(innerX, y-6, 8.5, ln, footR, footG, footB, false)
		y -= 12.0
	}
	return bottom
}

// ---------- 版式一：牒记式（人物卡片流式）----------

func renderCardFlow(doc *pdfDoc, cfg ExportConfig, data *exportData) {
	contentW := doc.right() - doc.left()
	cardGap := 12.0
	curGen := int64(-1)
	for _, p := range data.Persons {
		if p.Gen != curGen {
			curGen = p.Gen
			doc.addPage()
			genHeader(doc, cfg, fmt.Sprintf("%s  世系", cnGeneration(p.Gen)))
		}
		L := measurePersonCard(doc, p, contentW)
		if doc.curY-L.height < doc.marginBot {
			doc.addPage()
			genHeader(doc, cfg, fmt.Sprintf("%s  世系（续）", cnGeneration(p.Gen)))
		}
		drawPersonCard(doc, p, doc.left(), doc.curY, contentW, L)
		doc.curY -= L.height + cardGap
	}
}

// ---------- 版式二：欧式（横格世系）----------

func renderEuropeanGrid(doc *pdfDoc, cfg ExportConfig, data *exportData) {
	contentW := doc.right()-doc.left()
	cols := 3
	if cfg.GridCols != nil && *cfg.GridCols > 0 {
		cols = *cfg.GridCols
	}
	if cols < 2 {
		cols = 2
	}
	cellW := contentW / float64(cols)
	cellH := 62.0
	curGen := int64(-1)
	col := 0
	startGen := func(label string) {
		doc.addPage()
		genHeader(doc, cfg, label)
		col = 0
	}
	for _, p := range data.Persons {
		if p.Gen != curGen {
			curGen = p.Gen
			startGen(fmt.Sprintf("%s  世系（欧式）", cnGeneration(p.Gen)))
		}
		if col >= cols {
			col = 0
			doc.curY -= cellH + 10
			if doc.curY-doc.marginBot < cellH {
				doc.addPage()
				genHeader(doc, cfg, fmt.Sprintf("%s  世系（续）", cnGeneration(p.Gen)))
			}
		}
		x := doc.left() + float64(col)*cellW
		y := doc.curY - cellH
		doc.rect(x, y, cellW, cellH, 0.7, inkR, inkG, inkB)
		// 表头色带
		doc.fillRect(x, y+cellH-20, cellW, 20, 0.95, 0.96, 0.94)
		line1 := fmt.Sprintf("%s  %s", p.Name, p.Gender)
		doc.text(x+8, y+cellH-7, 12, line1, inkR, inkG, inkB, true)
		doc.text(x+8, y+cellH-32, 9, "生："+firstNonEmpty(p.Birth, "—"), darkR, darkG, darkB, false)
		doc.text(x+8, y+cellH-45, 9, "卒："+firstNonEmpty(p.Death, "—"), darkR, darkG, darkB, false)
		if p.Father.Name != "" {
			doc.text(x+8, y+8, 8.5, "父："+p.Father.label(), greyR, greyG, greyB, false)
		}
		// 宗法挂线：男丁顶格加金色标记
		if cfg.SuClassicAncestralLinks && p.Gender == "男" {
			doc.fillRect(x, y+cellH-20, cellW, 2, goldR, goldG, goldB)
		}
		col++
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// truncateToWidth 按字体度量把文本截断到指定 pt 宽度内（超出加省略号）。
func truncateToWidth(d *pdfDoc, text string, size, maxW float64) string {
	if maxW <= 0 || d.textWidth(text, size) <= maxW {
		return text
	}
	runes := []rune(text)
	ellipsisW := d.textWidth("…", size)
	w := 0.0
	out := make([]rune, 0, len(runes))
	for _, r := range runes {
		rw := d.textWidth(string(r), size)
		if w+rw+ellipsisW > maxW {
			break
		}
		out = append(out, r)
		w += rw
	}
	return string(out) + "…"
}

// ---------- 版式三/四：苏式竖排 / 宗法苏式 ----------

func renderSuVertical(doc *pdfDoc, cfg ExportConfig, data *exportData, classic bool) {
	colW := 40.0
	bottom := doc.marginBot + 16
	right := doc.right()
	label := "苏式（竖排世系）"
	if classic {
		label = "宗法苏式（男丁承轴 · 女眷附后）"
	}
	curGen := int64(-1)
	col := 0
	top := 0.0
	first := true
	startPage := func(title string, newPage bool) {
		if newPage {
			doc.addPage()
		}
		genHeader(doc, cfg, title)
		col = 0
		top = doc.curY - 12 // 竖排起点位于世代标题条下方，避免压字
	}
	for _, p := range data.Persons {
		if p.Gen != curGen {
			curGen = p.Gen
			startPage(fmt.Sprintf("%s  世系 · %s", cnGeneration(p.Gen), label), !first)
			first = false
		}
		if col > 0 && right-float64(col+1)*colW < doc.left() {
			startPage(fmt.Sprintf("%s  世系 · %s（续）", cnGeneration(p.Gen), label), true)
		}
		x := right - float64(col+1)*colW - 2
		isMale := p.Gender == "男"
		// 宗法苏式：男丁画主垂线，女眷仅挂横线
		if classic && isMale {
			doc.line(x+colW-3, top+10, x+colW-3, bottom, 0.45, inkR, inkG, inkB)
		}
		// 姓名竖排（大字，位于列右侧）
		doc.textVertical(x+colW-20, top-4, 15, 17, p.Name, inkR, inkG, inkB, true)
		// 生卒/字辈竖排小字（位于列左侧）
		sub := ""
		if p.Birth != "" {
			sub += "生" + p.Birth
		}
		if p.Death != "" {
			sub += " 卒" + p.Death
		}
		if p.GenName != "" {
			sub += " " + p.GenName
		}
		if sub == "" {
			sub = p.PType
		}
		if sub != "" {
			rr := []rune(sub)
			if len(rr) > 26 {
				rr = rr[:26]
			}
			doc.textVertical(x+2, top-4, 8.5, 10.5, string(rr), greyR, greyG, greyB, false)
		}
		if cfg.SuClassicAncestralLinks && classic && !isMale {
			doc.line(x+colW-6, top-22, x+colW-6, top-70, 0.5, goldR, goldG, goldB)
		}
		col++
	}
}

// ---------- 姓名索引 ----------

func renderIndex(doc *pdfDoc, cfg ExportConfig, data *exportData) {
	doc.addPage()
	doc.textCentered(doc.curY-26, 20, "姓 名 索 引", inkR, inkG, inkB, true)
	doc.curY -= 54
	list := append([]exportPerson{}, data.Persons...)
	sort.Slice(list, func(i, j int) bool {
		if list[i].Gen != list[j].Gen {
			return list[i].Gen < list[j].Gen
		}
		return list[i].Name < list[j].Name
	})
	contentW := doc.right()-doc.left()
	cols := 3
	cellW := contentW / float64(cols)
	for i, p := range list {
		col := i % cols
		if col == 0 && doc.curY-doc.marginBot < 26 {
			doc.addPage()
		}
		x := doc.left() + float64(col)*cellW
		label := fmt.Sprintf("%s（%s）", p.Name, cnGeneration(p.Gen))
		doc.text(x+4, doc.curY-14, 9.5, label, darkR, darkG, darkB, false)
		if col == cols-1 {
			doc.curY -= 22
		}
	}
}

// ---------- 页面装饰：版心条、页码、裁切标记 ----------

func decoratePages(doc *pdfDoc, cfg ExportConfig, bleed float64) {
	total := len(doc.pages)
	for i, p := range doc.pages {
		if i == 0 {
			continue // 封面不加页码
		}
		// 页码（正文页从 1 开始）
		pageNo := i
		label := fmt.Sprintf("— %d —", pageNo)
		sz := 9.0
		x := (doc.widthPt - doc.textWidth(label, sz)) / 2
		// 使用独立字符串写入，避免污染 cur
		p.content.WriteString(fmt.Sprintf("q 0.42 0.42 0.42 rg BT /F1 %.2f Tf 1 0 0 1 %.2f %.2f Tm <",
			sz, x, doc.marginBot/2))
		for _, ch := range label {
			gid := doc.font.glyphIndex(ch)
			if gid != 0 {
				doc.usedGlyphs[gid] = true
			}
			p.content.WriteString(fmt.Sprintf("%04X", gid))
		}
		p.content.WriteString("> Tj ET Q\n")
		// 版心条（古籍形态）
		if cfg.GutterEnabled && !p.noGutter {
			var gx float64
			if cfg.FolioEnabled {
				gx = doc.widthPt / 2
			} else if cfg.Binding == "right" {
				gx = doc.marginL - 14
			} else {
				gx = doc.widthPt - doc.marginR + 14
			}
			p.content.WriteString(fmt.Sprintf("q 0.122 0.267 0.2 RG 0.8 w %.2f %.2f m %.2f %.2f l S Q\n",
				gx, doc.marginTop-10, gx, doc.heightPt-doc.marginTop+10))
			// 鱼尾装饰
			p.content.WriteString(fmt.Sprintf("q 0.902 0.788 0.416 rg %.2f %.2f %.2f %.2f re f Q\n", gx-3, doc.heightPt/2-5, 6, 10))
		}
		if cfg.PrintSpec.Enabled && cfg.PrintSpec.DrawCropMarks {
			// 裁切标记写入该页内容流
			saveCur := doc.cur
			doc.cur = p
			doc.drawCropMarks(bleed)
			doc.cur = saveCur
		}
	}
	_ = total
}

package clan

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

// ---------- 成谱导出配置（对齐原软件 export_config.html / V2 28 项配置）----------

type PrintSpecConfig struct {
	Enabled         bool    `json:"enabled"`
	BleedMm         float64 `json:"bleed_mm"`
	BindingGutterMm float64 `json:"binding_gutter_mm"`
	DrawCropMarks   bool    `json:"draw_crop_marks"`
	CmykMode        bool    `json:"cmyk_mode"`
}

type CustomPageItem struct {
	ID                   string `json:"id"`
	Type                 string `json:"type"` // text | blank | image
	Title                string `json:"title,omitempty"`
	Text                 string `json:"text,omitempty"`
	Layout               string `json:"layout,omitempty"` // horizontal | vertical
	RepeatTitleOnOverflow bool  `json:"repeat_title_on_overflow,omitempty"`
	ImageToken           string `json:"image_token,omitempty"`
	ImagePath            string `json:"image_path,omitempty"`
	Fit                  string `json:"fit,omitempty"` // contain | cover
	Caption              string `json:"caption,omitempty"`
}

type CustomPagesConfig struct {
	SchemaVersion int              `json:"schema_version"`
	FrontPages    []CustomPageItem `json:"front_pages"`
	BackPages     []CustomPageItem `json:"back_pages"`
}

type ExportConfig struct {
	FamilyName               string            `json:"family_name"`
	BranchInfo               string            `json:"branch_info"`
	HallName                 string            `json:"hall_name"`
	Scope                    string            `json:"scope"`
	ScopeValue               any               `json:"scope_value"`
	BranchID                 int64             `json:"branch_id"`
	IncludeUnmarriedDaughters bool             `json:"include_unmarried_daughters"`
	IncludeMarriedDaughters  bool              `json:"include_married_daughters"`
	SuClassicAncestralLinks  bool              `json:"su_classic_ancestral_links"`
	Style                    string            `json:"style"`
	StyleTheme               string            `json:"style_theme"`
	CoverStyle               string            `json:"cover_style"`
	GutterEnabled            bool              `json:"gutter_enabled"`
	FolioEnabled             bool              `json:"folio_enabled"`
	FolioSheet               string            `json:"folio_sheet"`
	CoverMode                string            `json:"cover_mode"`
	CoverImagePath           string            `json:"cover_image_path"`
	PrefaceTitle             string            `json:"preface_title"`
	PrefaceText              string            `json:"preface_text"`
	PostscriptTitle          string            `json:"postscript_title"`
	PostscriptText           string            `json:"postscript_text"`
	CustomPages              CustomPagesConfig `json:"custom_pages"`
	PaperSize                string            `json:"paper_size"`
	Binding                  string            `json:"binding"`
	GridRows                 *int              `json:"grid_rows"`
	GridCols                 *int              `json:"grid_cols"`
	GenerationsPerPage       *int              `json:"generations_per_page"`
	ColumnsPerPage           *int              `json:"columns_per_page"`
	BiographyRichText        bool              `json:"biography_rich_text"`
	PrintSpec                PrintSpecConfig   `json:"print_spec"`
}

// DefaultExportConfig 生成与项目档案一致的默认配置。
func DefaultExportConfig() ExportConfig {
	projName, hallName, desc := "", "", ""
	if meta, _ := qOne("SELECT * FROM project_meta WHERE id=1"); meta != nil {
		projName = strings.TrimSpace(strVal(meta["project_name"]))
		hallName = strVal(meta["hall_name"])
		desc = strVal(meta["description"])
	}
	return ExportConfig{
		FamilyName:                projName,
		HallName:                  hallName,
		PrefaceText:               desc,
		Scope:                     "all",
		IncludeUnmarriedDaughters: true,
		IncludeMarriedDaughters:   true,
		Style:                     "card_flow",
		StyleTheme:                "classic",
		CoverStyle:                "classic",
		GutterEnabled:             true,
		FolioEnabled:              false,
		FolioSheet:                "A3",
		CoverMode:                 "template",
		CustomPages:               CustomPagesConfig{SchemaVersion: 2, FrontPages: []CustomPageItem{}, BackPages: []CustomPageItem{}},
		PaperSize:                 "A4",
		Binding:                   "left",
		BiographyRichText:         true,
		PrintSpec: PrintSpecConfig{
			Enabled: false, BleedMm: 3.0, BindingGutterMm: 0.0,
			DrawCropMarks: true, CmykMode: true,
		},
	}
}

// ParseExportConfig 将前端提交的部分配置合并到默认配置，并施加业务约束。
func ParseExportConfig(raw map[string]any) ExportConfig {
	cfg := DefaultExportConfig()
	if raw == nil {
		return normalizeExportConfig(cfg)
	}
	b, _ := json.Marshal(raw)
	_ = json.Unmarshal(b, &cfg)
	if cfg.FamilyName == "" {
		cfg.FamilyName = DefaultExportConfig().FamilyName
	}
	if cfg.CustomPages.FrontPages == nil {
		cfg.CustomPages.FrontPages = []CustomPageItem{}
	}
	if cfg.CustomPages.BackPages == nil {
		cfg.CustomPages.BackPages = []CustomPageItem{}
	}
	if cfg.CustomPages.SchemaVersion == 0 {
		cfg.CustomPages.SchemaVersion = 2
	}
	return normalizeExportConfig(cfg)
}

// normalizeExportConfig 执行原软件的联动约束：印刷/对开禁用右开、对开装订边距归零等。
func normalizeExportConfig(cfg ExportConfig) ExportConfig {
	if cfg.Scope == "" {
		cfg.Scope = "all"
	}
	if cfg.Style == "" {
		cfg.Style = "card_flow"
	}
	if cfg.PaperSize == "" {
		cfg.PaperSize = "A4"
	}
	if cfg.Binding == "" {
		cfg.Binding = "left"
	}
	if cfg.CoverMode == "" {
		cfg.CoverMode = "template"
	}
	if cfg.CoverStyle == "" {
		cfg.CoverStyle = "classic"
	}
	if cfg.StyleTheme == "" {
		cfg.StyleTheme = "classic"
	}
	if cfg.FolioSheet == "" {
		cfg.FolioSheet = "A3"
	}
	if cfg.PrintSpec.BleedMm < 0 {
		cfg.PrintSpec.BleedMm = 0
	}
	if cfg.PrintSpec.BleedMm > 10 {
		cfg.PrintSpec.BleedMm = 10
	}
	if cfg.PrintSpec.BindingGutterMm < 0 {
		cfg.PrintSpec.BindingGutterMm = 0
	}
	if cfg.PrintSpec.BindingGutterMm > 20 {
		cfg.PrintSpec.BindingGutterMm = 20
	}
	// 印刷模式或筒子页下暂不支持右开
	if cfg.PrintSpec.Enabled || cfg.FolioEnabled {
		cfg.Binding = "left"
	}
	// 对开模式由引擎强制置装订边距 0
	if cfg.FolioEnabled {
		cfg.PrintSpec.BindingGutterMm = 0
		cfg.PaperSize = "A4"
	}
	// 宗法挂线只对四种版式生效
	allowed := map[string]bool{"card_flow": true, "european_grid": true, "su_vertical": true, "su_classic": true}
	if !allowed[cfg.Style] {
		cfg.SuClassicAncestralLinks = false
	}
	return cfg
}

func optionList(items ...[2]string) []map[string]string {
	out := make([]map[string]string, 0, len(items))
	for _, it := range items {
		out = append(out, map[string]string{"value": it[0], "label": it[1]})
	}
	return out
}

// ExportConfigOptions 返回所有下拉选项、默认值与已保存方案（对齐原软件 bridge.get_options）。
func ExportConfigOptions() (map[string]any, error) {
	def := DefaultExportConfig()
	presets, err := ListExportPresets()
	if err != nil {
		return nil, err
	}
	active := ""
	if len(presets) > 0 {
		active = presets[0]["name"].(string)
	}
	return map[string]any{
		"defaults": def,
		"style_options": optionList(
			[2]string{"card_flow", "牒记式（人物卡片）"},
			[2]string{"european_grid", "欧式（横格世系）"},
			[2]string{"su_vertical", "苏式（竖排世系）"},
			[2]string{"su_classic", "宗法苏式（男丁承轴）"},
		),
		"cover_mode_options": optionList(
			[2]string{"template", "模板封面"},
			[2]string{"image", "自定义图片"},
		),
		"cover_style_options": optionList(
			[2]string{"classic", "宣纸墨绿 · 双边题签"},
			[2]string{"minimal", "素雅宣纸 · 单框"},
			[2]string{"imperial", "泥金典藏 · 云纹边框"},
		),
		"paper_options": optionList(
			[2]string{"A3", "A3 (297×420mm)"},
			[2]string{"A4", "A4 (210×297mm)"},
			[2]string{"A5", "A5 (148×210mm)"},
			[2]string{"B5", "B5 (176×250mm)"},
			[2]string{"大度16开", "大度16开 (210×285mm)"},
			[2]string{"正度16开", "正度16开 (185×260mm)"},
			[2]string{"大度32开", "大度32开 (140×203mm)"},
			[2]string{"正度32开", "正度32开 (130×184mm)"},
		),
		"folio_sheet_options": optionList(
			[2]string{"A3", "A3 横（半页 A4 口径）"},
			[2]string{"A4", "A4 横（半页 148.5mm）"},
		),
		"paper_ratio_hints": map[string]string{
			"A3": "1:1.414", "A4": "1:1.414", "A5": "1:1.419", "B5": "1:1.412",
			"A4筒子页半页": "1:1.414", "大度16开": "1:1.357", "正度16开": "1:1.405",
			"大度32开": "1:1.450", "正度32开": "1:1.415",
		},
		"presets":      presets,
		"active_preset": active,
	}, nil
}

// ValidateExportConfig 校验配置合法性，返回规范化后的配置。
func ValidateExportConfig(raw map[string]any) (ExportConfig, error) {
	cfg := ParseExportConfig(raw)
	if strings.TrimSpace(cfg.FamilyName) == "" {
		return cfg, bizErr("谱名不能为空")
	}
	if cfg.CoverMode == "image" && strings.TrimSpace(cfg.CoverImagePath) == "" {
		return cfg, bizErr("封面选择「自定义图片」时须提供封面图片路径")
	}
	for _, pg := range append(append([]CustomPageItem{}, cfg.CustomPages.FrontPages...), cfg.CustomPages.BackPages...) {
		if pg.Type == "image" && strings.TrimSpace(pg.ImagePath) == "" {
			return cfg, bizErr("图片页须提供图片路径（页面标题：%s）", pg.Title)
		}
	}
	return cfg, nil
}

// EstimateLayout 版面预估（对齐原软件 bridge.estimate_layout_params）。
func EstimateLayout(params map[string]any) (map[string]any, error) {
	cfg := ParseExportConfig(params)
	personCount, _ := qCount("SELECT COUNT(*) FROM person WHERE flag=1 AND archive_status='正常'")
	genCount := 0
	if gr, err := qList("SELECT COUNT(DISTINCT generation) AS n FROM person WHERE flag=1 AND archive_status='正常'"); err == nil && len(gr) > 0 {
		genCount = int(toInt64(gr[0]["n"]))
	}
	suStyle := cfg.Style == "su_vertical" || cfg.Style == "su_classic"
	paper := findPaper(cfg.PaperSize)
	effective := cfg.PaperSize
	halfW := paper.W
	if cfg.FolioEnabled {
		// A3 横对开：半页按 A4 口径；A4 横对开：半页 148.5mm
		if cfg.FolioSheet == "A3" {
			halfW = 595.28
		} else {
			halfW = 420.94
		}
		effective = cfg.FolioSheet + " 横（对开半页）"
	}
	// 推荐列数：按可用宽度与版式估算
	availW := halfW - 112
	recommendedCols := 2
	currentCols := 2
	if cfg.GridCols != nil && *cfg.GridCols > 0 {
		currentCols = *cfg.GridCols
	}
	switch cfg.Style {
	case "european_grid":
		recommendedCols = int(math.Max(2, math.Floor(availW/150)))
	case "su_vertical", "su_classic":
		recommendedCols = int(math.Max(3, math.Floor(availW/34)))
	default:
		recommendedCols = int(math.Max(1, math.Floor(availW/240)))
	}
	belowFloor := recommendedCols < 2 && cfg.Style != "card_flow"
	warning := ""
	if belowFloor {
		warning = "当前纸张偏窄，建议换用 A3 或减小字号/边距，以保证世系挂线清晰。"
	}
	perPage := 10.0
	if suStyle {
		perPage = 8.0
	}
	estPages := int(math.Ceil(float64(personCount)/perPage)) + genCount + 2
	estText := fmt.Sprintf("在册 %d 人、%d 个世代；按「%s」版式与 %s 估算，正文约 %d 页（含前后置页面与索引）。",
		personCount, genCount, styleLabel(cfg.Style), effective, estPages)
	return map[string]any{
		"success":            true,
		"estimate_text":      estText,
		"recommended_columns": recommendedCols,
		"current_columns":    currentCols,
		"effective_paper":    effective,
		"below_floor":        belowFloor,
		"warning_text":       warning,
		"estimated_pages":    estPages,
		"person_count":       personCount,
		"generation_count":   genCount,
	}, nil
}

func styleLabel(code string) string {
	for _, it := range optionList(
		[2]string{"card_flow", "牒记式（卡片流式）"},
		[2]string{"european_grid", "欧式（横格世系）"},
		[2]string{"su_vertical", "苏式（竖排世系）"},
		[2]string{"su_classic", "宗法苏式（男丁承轴）"},
	) {
		if it["value"] == code {
			return it["label"]
		}
	}
	return code
}

// ---------- 导出方案持久化 ----------

type ExportPresetRecord struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	Config    json.RawMessage `json:"config"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

func ListExportPresets() ([]map[string]any, error) {
	rows, err := qList("SELECT id, name, config, created_at, updated_at FROM export_preset WHERE flag=1 ORDER BY updated_at DESC, id ASC")
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"id": r["id"], "name": strVal(r["name"]),
			"config": r["config"], "created_at": r["created_at"], "updated_at": r["updated_at"],
		})
	}
	return out, nil
}

func GetExportPreset(name string) (map[string]any, error) {
	return qOne("SELECT id, name, config, created_at, updated_at FROM export_preset WHERE flag=1 AND name=?", name)
}

func SaveExportPreset(name string, cfg ExportConfig, overwrite bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return bizErr("方案名称不能为空")
	}
	cfgJSON, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	exists, err := GetExportPreset(name)
	if err != nil {
		return err
	}
	if exists != nil {
		if !overwrite {
			return bizErr("方案「%s」已存在，请换名或先删除", name)
		}
		_, err = qExec("UPDATE export_preset SET config=?, updated_at=? WHERE id=?", string(cfgJSON), time.Now(), exists["id"])
		return err
	}
	_, err = qExec("INSERT INTO export_preset(name, config) VALUES(?, ?)", name, string(cfgJSON))
	return err
}

func RenameExportPreset(oldName, newName string) error {
	oldName, newName = strings.TrimSpace(oldName), strings.TrimSpace(newName)
	if oldName == "" || newName == "" {
		return bizErr("方案名称不能为空")
	}
	ex, err := GetExportPreset(oldName)
	if err != nil {
		return err
	}
	if ex == nil {
		return bizErr("方案「%s」不存在", oldName)
	}
	if dup, _ := GetExportPreset(newName); dup != nil && strVal(dup["name"]) != oldName {
		return bizErr("方案「%s」已存在", newName)
	}
	_, err = qExec("UPDATE export_preset SET name=?, updated_at=? WHERE id=?", newName, time.Now(), ex["id"])
	return err
}

func DeleteExportPreset(name string) error {
	_, err := qExec("UPDATE export_preset SET flag=0, updated_at=? WHERE name=?", time.Now(), strings.TrimSpace(name))
	return err
}

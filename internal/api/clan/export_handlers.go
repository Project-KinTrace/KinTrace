package clanapi

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/api/common"
	"gitcode.com/opic-ontology/opic-techbase/internal/service/clan"
)

// ExportConfigOptions GET /api/clan/export/options
func ExportConfigOptions(c *gin.Context) {
	if !requirePerm(c, "PERM-EXPORT-FAMILY-PDF") {
		return
	}
	opts, err := clan.ExportConfigOptions()
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, opts, "ok")
}

// ExportEstimate POST /api/clan/export/estimate
func ExportEstimate(c *gin.Context) {
	if !requirePerm(c, "PERM-EXPORT-FAMILY-PDF") {
		return
	}
	res, err := clan.EstimateLayout(common.BindJSON(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "ok")
}

// ExportValidate POST /api/clan/export/validate
func ExportValidate(c *gin.Context) {
	if !requirePerm(c, "PERM-EXPORT-FAMILY-PDF") {
		return
	}
	body := common.BindJSON(c)
	cfg, err := clan.ValidateExportConfig(body)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"success": true, "config": cfg}, "ok")
}

// ExportPresets GET /api/clan/export/presets
func ExportPresets(c *gin.Context) {
	if !requirePerm(c, "PERM-EXPORT-FAMILY-PDF") {
		return
	}
	list, err := clan.ListExportPresets()
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, list, "ok")
}

// ExportPresetSave POST /api/clan/export/preset/save
func ExportPresetSave(c *gin.Context) {
	if !requirePerm(c, "PERM-EXPORT-FAMILY-PDF") {
		return
	}
	body := common.BindJSON(c)
	name := strings.TrimSpace(common.Trim(body["name"]))
	overwrite := false
	if v, ok := body["overwrite"].(bool); ok {
		overwrite = v
	}
	cfgRaw, _ := body["config"].(map[string]any)
	cfg, err := clan.ValidateExportConfig(cfgRaw)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	if err := clan.SaveExportPreset(name, cfg, overwrite); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"name": name}, "方案已保存")
}

// ExportPresetRename POST /api/clan/export/preset/rename
func ExportPresetRename(c *gin.Context) {
	if !requirePerm(c, "PERM-EXPORT-FAMILY-PDF") {
		return
	}
	body := common.BindJSON(c)
	oldName := common.Trim(body["oldName"])
	newName := common.Trim(body["newName"])
	if err := clan.RenameExportPreset(oldName, newName); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"name": newName}, "方案已重命名")
}

// ExportPresetDelete POST /api/clan/export/preset/delete
func ExportPresetDelete(c *gin.Context) {
	if !requirePerm(c, "PERM-EXPORT-FAMILY-PDF") {
		return
	}
	body := common.BindJSON(c)
	name := common.Trim(body["name"])
	if err := clan.DeleteExportPreset(name); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{"name": name}, "方案已删除")
}

// ExportAssetUpload POST /api/clan/export/asset （上传封面/页面图片到 data/export_assets）
func ExportAssetUpload(c *gin.Context) {
	if !requirePerm(c, "PERM-EXPORT-FAMILY-PDF") {
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		common.FailJSON(c, fmt.Errorf("请选择图片文件"))
		return
	}
	if fh.Size > 25*1024*1024 {
		common.FailJSON(c, fmt.Errorf("图片最大 25MB"))
		return
	}
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" {
		common.FailJSON(c, fmt.Errorf("仅支持 JPG / PNG / GIF 图片"))
		return
	}
	dir := filepath.Join("data", "export_assets")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		common.FailJSON(c, err)
		return
	}
	name := fmt.Sprintf("asset_%d_%d%s", time.Now().UnixNano(), time.Now().Nanosecond()%1000, ext)
	dst := filepath.Join(dir, name)
	if err := c.SaveUploadedFile(fh, dst); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, map[string]any{
		"path": "/export-assets/" + name,
		"name": fh.Filename,
		"size": fh.Size,
	}, "ok")
}

// PersonCard GET /api/clan/person-card/:id —— 人物卡片统一数据（与 PDF 成谱同源）。
func PersonCard(c *gin.Context) {
	if !requirePerm(c, "PERM-Q-PERSON-LIST") {
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		common.FailJSON(c, fmt.Errorf("无效的人员ID"))
		return
	}
	card, err := clan.BuildPersonCard(id)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, card, "ok")
}

var _ = http.StatusOK

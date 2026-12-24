// Package clanapi —— 族谱业务 API 控制器。
package clanapi

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/api/common"
	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/internal/service/clan"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

func actorOf(c *gin.Context) clan.Actor {
	u := common.UserOf(c)
	return clan.Actor{ID: u.ID, Username: u.Username}
}

// requirePerm 动态权限校验（用于通用实体接口按实体/动作映射不同权限码）。
func requirePerm(c *gin.Context, code string) bool {
	u := common.UserOf(c)
	ok, err := service.HasPermission(nil, u.ID, code)
	if err != nil || !ok {
		common.FailJSON(c, errcode.Fail(errcode.ErrForbidden, "无权限执行该操作（需要权限 %s）", code))
		return false
	}
	return true
}

// 通用实体接口的权限映射：实体 key → 读/保存/删除权限码。
var entityPerm = map[string][3]string{
	"person":          {"PERM-Q-PERSON-LIST", "PERM-PERSON-SAVE", "PERM-PERSON-ARCHIVE"},
	"kinship":         {"PERM-Q-PERSON-LIST", "PERM-RELATION-SAVE", "PERM-RELATION-DELETE"},
	"family":          {"PERM-Q-PERSON-LIST", "PERM-FAMILY-SAVE", "PERM-FAMILY-DELETE"},
	"branch":          {"PERM-Q-PERSON-LIST", "PERM-BRANCH-SAVE", "PERM-BRANCH-DELETE"},
	"gen_name_set":    {"PERM-Q-PERSON-LIST", "PERM-GENSET-SAVE", "PERM-GENSET-DELETE"},
	"daughter_detail": {"PERM-Q-PERSON-LIST", "PERM-DAUGHTER-SAVE", "PERM-DAUGHTER-DELETE"},
	"life_event":      {"PERM-Q-PERSON-LIST", "PERM-EVENT-SAVE", "PERM-EVENT-DELETE"},
	"import_batch":    {"PERM-Q-PERSON-LIST", "PERM-IMPORT-DRAFT-SAVE", "PERM-IMPORT-DRAFT-SAVE"},
	"quality_issue":   {"PERM-Q-PERSON-LIST", "PERM-ISSUE-CONFIRM", "PERM-ISSUE-CONFIRM"},
	"replace_entry":   {"PERM-Q-PERSON-LIST", "PERM-DICT-REPLACE-SAVE", "PERM-DICT-REPLACE-DELETE"},
	"project_meta":    {"PERM-Q-PERSON-LIST", "PERM-PROJECT-META-SAVE", "PERM-PROJECT-META-SAVE"},
}

// EntityList GET /api/clan/entity/:key
func EntityList(c *gin.Context) {
	key := c.Param("key")
	pm, ok := entityPerm[key]
	if !ok {
		common.FailJSON(c, errcode.Fail(errcode.ErrParam, "未知对象：%s", key))
		return
	}
	if !requirePerm(c, pm[0]) {
		return
	}
	page, size := common.PageOf(c)
	if s := c.Query("size"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n >= 1 && n <= 500 {
			size = n
		}
	}
	q := map[string]string{}
	for k, v := range c.Request.URL.Query() {
		if len(v) > 0 {
			q[k] = v[0]
		}
	}
	res, err := clan.ListEntity(key, q, page, size)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "ok")
}

// EntityGet GET /api/clan/entity/:key/:id
func EntityGet(c *gin.Context) {
	key := c.Param("key")
	pm, ok := entityPerm[key]
	if !ok {
		common.FailJSON(c, errcode.Fail(errcode.ErrParam, "未知对象：%s", key))
		return
	}
	if !requirePerm(c, pm[0]) {
		return
	}
	res, err := clan.GetEntity(key, common.PathID(c, "id"))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "ok")
}

// EntitySave POST /api/clan/entity/:key
func EntitySave(c *gin.Context) {
	key := c.Param("key")
	pm, ok := entityPerm[key]
	if !ok {
		common.FailJSON(c, errcode.Fail(errcode.ErrParam, "未知对象：%s", key))
		return
	}
	if !requirePerm(c, pm[1]) {
		return
	}
	body := common.BindJSON(c)
	res, err := clan.SaveEntity(key, body, actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "保存成功")
}

// EntityDelete DELETE /api/clan/entity/:key/:id
func EntityDelete(c *gin.Context) {
	key := c.Param("key")
	pm, ok := entityPerm[key]
	if !ok {
		common.FailJSON(c, errcode.Fail(errcode.ErrParam, "未知对象：%s", key))
		return
	}
	if !requirePerm(c, pm[2]) {
		return
	}
	if err := clan.DeleteEntity(key, common.PathID(c, "id"), actorOf(c)); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, gin.H{"deleted": true}, "操作成功")
}

// PersonArchive POST /api/clan/person/:id/archive
func PersonArchive(c *gin.Context) {
	if !requirePerm(c, "PERM-PERSON-ARCHIVE") {
		return
	}
	if err := clan.ArchivePerson(common.PathID(c, "id"), actorOf(c)); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, gin.H{"archived": true}, "人员已作废")
}

// PersonRestore POST /api/clan/person/:id/restore
func PersonRestore(c *gin.Context) {
	if !requirePerm(c, "PERM-PERSON-RESTORE") {
		return
	}
	if err := clan.RestorePerson(common.PathID(c, "id"), actorOf(c)); err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, gin.H{"restored": true}, "人员已恢复")
}

// PersonOptions GET /api/clan/person/options
func PersonOptions(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	rows, err := clan.PersonOptions(c.Query("keyword"), limit)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, rows, "ok")
}

// ---------- 导入 ----------

// ImportFieldOptions GET /api/clan/import/field-options
func ImportFieldOptions(c *gin.Context) {
	common.OKJSON(c, clan.ImportFieldOptions, "ok")
}

// ImportPreview POST /api/clan/import/preview
func ImportPreview(c *gin.Context) {
	body := common.BindJSON(c)
	headers := []string{}
	if raw, ok := body["headers"].([]any); ok {
		for _, h := range raw {
			headers = append(headers, common.Trim(h))
		}
	}
	rows := [][]string{}
	if raw, ok := body["rows"].([]any); ok {
		for _, r := range raw {
			if arr, ok := r.([]any); ok {
				line := make([]string, 0, len(arr))
				for _, cell := range arr {
					line = append(line, common.Trim(cell))
				}
				rows = append(rows, line)
			}
		}
	}
	common.OKJSON(c, clan.PreviewImport(headers, rows), "ok")
}

// ImportSaveDraft POST /api/clan/import/draft
func ImportSaveDraft(c *gin.Context) {
	if !requirePerm(c, "PERM-IMPORT-DRAFT-SAVE") {
		return
	}
	body := common.BindJSON(c)
	req := clan.SaveImportDraftReq{
		BatchName:  common.Trim(body["batchName"]),
		SourceFile: common.Trim(body["sourceFile"]),
		Mapping:    map[string]string{},
		Headers:    []string{},
		Rows:       [][]string{},
		ImportLine: []map[string]any{},
	}
	if v, ok := body["id"]; ok && v != nil {
		switch x := v.(type) {
		case float64:
			req.ID = int64(x)
		case string:
			req.ID, _ = strconv.ParseInt(x, 10, 64)
		}
	}
	if mp, ok := body["mapping"].(map[string]any); ok {
		for k, v := range mp {
			req.Mapping[k] = common.Trim(v)
		}
	}
	if hs, ok := body["headers"].([]any); ok {
		for _, h := range hs {
			req.Headers = append(req.Headers, common.Trim(h))
		}
	}
	if rs, ok := body["rows"].([]any); ok {
		for _, r := range rs {
			if arr, ok := r.([]any); ok {
				line := make([]string, 0, len(arr))
				for _, cell := range arr {
					line = append(line, common.Trim(cell))
				}
				req.Rows = append(req.Rows, line)
			}
		}
	}
	if ls, ok := body["importLine"].([]any); ok {
		for _, l := range ls {
			if m, ok := l.(map[string]any); ok {
				req.ImportLine = append(req.ImportLine, m)
			}
		}
	}
	res, err := clan.SaveImportDraft(req, actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "草稿已保存")
}

// ImportSubmit POST /api/clan/import/:id/submit
func ImportSubmit(c *gin.Context) {
	if !requirePerm(c, "PERM-IMPORT-SUBMIT") {
		return
	}
	res, err := clan.SubmitImport(common.PathID(c, "id"), actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "已提交审核")
}

// ImportWithdraw POST /api/clan/import/:id/withdraw
func ImportWithdraw(c *gin.Context) {
	if !requirePerm(c, "PERM-IMPORT-WITHDRAW") {
		return
	}
	u := common.UserOf(c)
	isAdmin, _ := service.HasPermission(nil, u.ID, "PERM-IMPORT-APPROVE")
	res, err := clan.WithdrawImport(common.PathID(c, "id"), actorOf(c), isAdmin)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "已撤回")
}

// ---------- 数据校验治理 ----------

// QualityScan POST /api/clan/quality/scan
func QualityScan(c *gin.Context) {
	if !requirePerm(c, "PERM-ISSUE-SCAN") {
		return
	}
	res, err := clan.ScanQuality(actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "扫描完成")
}

// QualityFixSpan POST /api/clan/quality/fix-span
func QualityFixSpan(c *gin.Context) {
	if !requirePerm(c, "PERM-ISSUE-FIX-SPAN") {
		return
	}
	body := common.BindJSON(c)
	ids := parseIDs(body["issueIds"])
	all, _ := body["all"].(bool)
	res, err := clan.FixSpan(ids, all, actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "修复完成")
}

// QualityMerge POST /api/clan/quality/merge
func QualityMerge(c *gin.Context) {
	if !requirePerm(c, "PERM-ISSUE-MERGE") {
		return
	}
	body := common.BindJSON(c)
	mainID := parseInt64(body["mainId"])
	subID := parseInt64(body["subId"])
	ids := parseIDs(body["issueIds"])
	res, err := clan.MergePersons(mainID, subID, ids, actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "合并完成")
}

// QualityDeleteOrphan POST /api/clan/quality/delete-orphan
func QualityDeleteOrphan(c *gin.Context) {
	if !requirePerm(c, "PERM-ISSUE-DELETE-ORPHAN") {
		return
	}
	body := common.BindJSON(c)
	pid := parseInt64(body["personId"])
	ids := parseIDs(body["issueIds"])
	res, err := clan.DeleteOrphan(pid, ids, actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "孤立人员已删除")
}

// QualityRollback POST /api/clan/quality/rollback
func QualityRollback(c *gin.Context) {
	if !requirePerm(c, "PERM-ISSUE-ROLLBACK") {
		return
	}
	res, err := clan.RollbackLastFix(actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "已回滚上次修复")
}

// QualitySetStatus POST /api/clan/quality/issue/:id/status
func QualitySetStatus(c *gin.Context) {
	body := common.BindJSON(c)
	target := common.Trim(body["target"])
	perm := "PERM-ISSUE-IGNORE"
	if strings.HasPrefix(target, "confirm") || strings.HasPrefix(target, "unconfirm") {
		perm = "PERM-ISSUE-CONFIRM"
	}
	if !requirePerm(c, perm) {
		return
	}
	res, err := clan.SetIssueStatus(common.PathID(c, "id"), target, common.Trim(body["reason"]), actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "状态已更新")
}

// ---------- 查询报表 ----------

func queryMap(c *gin.Context) map[string]string {
	q := map[string]string{}
	for k, v := range c.Request.URL.Query() {
		if len(v) > 0 {
			q[k] = v[0]
		}
	}
	return q
}

// ReportPerson GET /api/clan/report/person
func ReportPerson(c *gin.Context) {
	if !requirePerm(c, "PERM-Q-PERSON-LIST") {
		return
	}
	page, size := common.PageOf(c)
	if s := c.Query("size"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n >= 1 && n <= 500 {
			size = n
		}
	}
	res, err := clan.ReportPersonQuery(queryMap(c), page, size)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "ok")
}

// ReportGenStats GET /api/clan/report/gen-stats
func ReportGenStats(c *gin.Context) {
	if !requirePerm(c, "PERM-Q-STATS-GEN") {
		return
	}
	rows, err := clan.ReportGenStats(queryMap(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, rows, "ok")
}

// ReportBranchStats GET /api/clan/report/branch-stats
func ReportBranchStats(c *gin.Context) {
	if !requirePerm(c, "PERM-Q-STATS-BRANCH") {
		return
	}
	page, size := common.PageOf(c)
	if s := c.Query("size"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n >= 1 && n <= 500 {
			size = n
		}
	}
	res, err := clan.ReportBranchStats(queryMap(c), page, size)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "ok")
}

// ReportIssueStats GET /api/clan/report/issue-stats
func ReportIssueStats(c *gin.Context) {
	if !requirePerm(c, "PERM-Q-STATS-ISSUE") {
		return
	}
	rows, err := clan.ReportIssueStats(queryMap(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, rows, "ok")
}

// ReportOverview GET /api/clan/report/overview
func ReportOverview(c *gin.Context) {
	if !requirePerm(c, "PERM-Q-STATS-OVERVIEW") {
		return
	}
	row, err := clan.ReportOverview(queryMap(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, row, "ok")
}

// ---------- 五服九族 ----------

// KinshipCalculate POST /api/clan/kinship/calculate
func KinshipCalculate(c *gin.Context) {
	if !requirePerm(c, "PERM-KINSHIP-CALC") {
		return
	}
	body := common.BindJSON(c)
	res, err := clan.KinshipCalculate(parseInt64(body["basePersonId"]), boolValAny(body["includeMaternal"]))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "ok")
}

// ---------- 导出与备份 ----------

// ExportPersonData POST /api/clan/export/person-data
func ExportPersonData(c *gin.Context) {
	if !requirePerm(c, "PERM-EXPORT-PERSON-DATA") {
		return
	}
	body := common.BindJSON(c)
	if common.Trim(c.Query("format")) == "csv" {
		csvBytes, _, err := clan.ExportPersonData(body)
		if err != nil {
			common.FailJSON(c, err)
			return
		}
		fileName := url.PathEscape("族谱人员导出.csv")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", fileName))
		c.Data(200, "text/csv; charset=utf-8", csvBytes)
		return
	}
	_, cols, err := clan.ExportPersonData(body)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	// 重新获取数据行（JSON 结构化返回，供前端 SheetJS 导出 XLSX/CSV）
	csvBytes, _, _ := clan.ExportPersonData(body)
	rows, _ := parseCSVToMaps(csvBytes)
	common.OKJSON(c, map[string]any{"columns": cols, "rows": rows}, "ok")
}

// ExportFamilyPDF POST /api/clan/export/family-pdf
func ExportFamilyPDF(c *gin.Context) {
	if !requirePerm(c, "PERM-EXPORT-FAMILY-PDF") {
		return
	}
	body := common.BindJSON(c)
	pdf, err := clan.ExportFamilyPDF(body, actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	fileName := url.PathEscape("族谱导出.pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", fileName))
	c.Data(200, "application/pdf", pdf)
}

// BackupExport POST /api/clan/backup/export
func BackupExport(c *gin.Context) {
	if !requirePerm(c, "PERM-BACKUP-EXPORT") {
		return
	}
	body := common.BindJSON(c)
	data, err := clan.BackupExport(common.Trim(body["password"]), actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	fileName := url.PathEscape("族谱密码保护备份.clanbak")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", fileName))
	c.Data(200, "application/octet-stream", data)
}

// BackupRestore POST /api/clan/backup/restore
func BackupRestore(c *gin.Context) {
	if !requirePerm(c, "PERM-BACKUP-RESTORE") {
		return
	}
	body := common.BindJSON(c)
	b64 := common.Trim(body["fileBase64"])
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		common.FailJSON(c, errcode.Fail(errcode.ErrParam, "备份文件内容无效"))
		return
	}
	res, err := clan.BackupRestore(common.Trim(body["password"]), raw, actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "数据已恢复")
}

// DataReset POST /api/clan/data/reset
func DataReset(c *gin.Context) {
	if !requirePerm(c, "PERM-DATA-RESET") {
		return
	}
	body := common.BindJSON(c)
	res, err := clan.DataReset(common.Trim(body["confirmText"]), actorOf(c))
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, res, "项目数据已重置")
}

// ---------- 可视化 ----------

// RelationGraph GET /api/clan/visual/relation-graph
func RelationGraph(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "800"))
	data, err := clan.RelationGraphData(limit)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, data, "ok")
}

// LineageTree GET /api/clan/visual/lineage-tree
func LineageTree(c *gin.Context) {
	rootID, _ := strconv.ParseInt(c.DefaultQuery("rootId", "0"), 10, 64)
	data, err := clan.LineageTreeData(rootID)
	if err != nil {
		common.FailJSON(c, err)
		return
	}
	common.OKJSON(c, data, "ok")
}

// ---------- 工具函数 ----------

func parseIDs(v any) []int64 {
	out := []int64{}
	if arr, ok := v.([]any); ok {
		for _, it := range arr {
			if id := parseInt64(it); id > 0 {
				out = append(out, id)
			}
		}
	}
	return out
}

func parseInt64(v any) int64 {
	switch x := v.(type) {
	case float64:
		return int64(x)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		return n
	case int:
		return int64(x)
	case int64:
		return x
	}
	return 0
}

func boolValAny(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return x == "true" || x == "1" || x == "是"
	case float64:
		return x != 0
	}
	return false
}

// parseCSVToMaps 把导出 CSV（带 BOM）解析为 map 行数组（用于 JSON 返回）。
func parseCSVToMaps(data []byte) ([]map[string]string, error) {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		data = data[3:]
	}
	text := string(data)
	lines := strings.Split(text, "\n")
	if len(lines) == 0 {
		return []map[string]string{}, nil
	}
	headers := splitCSVLine(lines[0])
	out := []map[string]string{}
	for _, ln := range lines[1:] {
		ln = strings.TrimRight(ln, "\r")
		if strings.TrimSpace(ln) == "" {
			continue
		}
		cells := splitCSVLine(ln)
		m := map[string]string{}
		for i, h := range headers {
			if i < len(cells) {
				m[h] = cells[i]
			} else {
				m[h] = ""
			}
		}
		out = append(out, m)
	}
	return out, nil
}

// splitCSVLine 解析一行 CSV（支持双引号转义）。
func splitCSVLine(line string) []string {
	out := []string{}
	cur := strings.Builder{}
	inQuote := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if inQuote {
			if ch == '"' {
				if i+1 < len(line) && line[i+1] == '"' {
					cur.WriteByte('"')
					i++
				} else {
					inQuote = false
				}
			} else {
				cur.WriteByte(ch)
			}
			continue
		}
		switch ch {
		case '"':
			inQuote = true
		case ',':
			out = append(out, cur.String())
			cur.Reset()
		case '\r':
		default:
			cur.WriteByte(ch)
		}
	}
	out = append(out, cur.String())
	return out
}

package clan

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"gitcode.com/opic-ontology/opic-techbase/internal/store"
)

// 导入标准字段（与前端导入字段下拉选项一致）。
var ImportFieldOptions = []map[string]string{
	{"value": "姓名", "label": "姓名（必填）"},
	{"value": "世代", "label": "世代（必填，如 十二世 或 12）"},
	{"value": "性别", "label": "性别（必填：男/女/未知）"},
	{"value": "人员类型", "label": "人员类型"},
	{"value": "父亲姓名", "label": "父亲姓名"},
	{"value": "母亲姓名", "label": "母亲姓名"},
	{"value": "配偶姓名", "label": "配偶姓名"},
	{"value": "字", "label": "字"},
	{"value": "号", "label": "号"},
	{"value": "排行", "label": "排行"},
	{"value": "是否在世", "label": "是否在世"},
	{"value": "公历出生", "label": "公历出生"},
	{"value": "公历死亡", "label": "公历死亡"},
	{"value": "农历出生", "label": "农历出生"},
	{"value": "农历死亡", "label": "农历死亡"},
	{"value": "出生地点", "label": "出生地点"},
	{"value": "葬地", "label": "葬地"},
	{"value": "字辈关联", "label": "字辈关联"},
	{"value": "过继类型", "label": "过继类型"},
	{"value": "领养说明", "label": "领养说明"},
	{"value": "事迹简介", "label": "事迹简介"},
	{"value": "功名荣誉", "label": "功名荣誉"},
	{"value": "卒因", "label": "卒因"},
	{"value": "可信度", "label": "可信度"},
	{"value": "备注", "label": "备注"},
}

// 列名别名 → 标准字段（智能建议映射）。
var colAlias = map[string]string{
	"姓名": "姓名", "名字": "姓名", "name": "姓名", "人员姓名": "姓名",
	"世代": "世代", "世次": "世代", "辈分": "世代", "generation": "世代", "代数": "世代",
	"性别": "性别", "sex": "性别", "gender": "性别",
	"人员类型": "人员类型", "类型": "人员类型", "宗法类型": "人员类型",
	"父亲": "父亲姓名", "父亲姓名": "父亲姓名", "父": "父亲姓名", "father": "父亲姓名",
	"母亲": "母亲姓名", "母亲姓名": "母亲姓名", "母": "母亲姓名", "mother": "母亲姓名",
	"配偶": "配偶姓名", "配偶姓名": "配偶姓名", "妻子": "配偶姓名", "丈夫": "配偶姓名", "spouse": "配偶姓名",
	"字": "字", "号": "号", "排行": "排行",
	"是否在世": "是否在世", "在世": "是否在世",
	"出生日期": "公历出生", "公历出生": "公历出生", "出生": "公历出生", "生日": "公历出生", "出生年份": "公历出生",
	"死亡日期": "公历死亡", "公历死亡": "公历死亡", "卒日": "公历死亡", "亡故日期": "公历死亡", "死亡年份": "公历死亡",
	"农历出生": "农历出生", "出生农历": "农历出生", "农历死亡": "农历死亡", "农历卒日": "农历死亡",
	"出生地点": "出生地点", "出生地": "出生地点", "籍贯": "出生地点",
	"葬地": "葬地", "安葬地": "葬地",
	"字辈": "字辈关联", "字辈关联": "字辈关联", "派语": "字辈关联",
	"过继类型": "过继类型", "宗法": "过继类型",
	"领养说明": "领养说明", "继父": "父亲姓名", "继母": "母亲姓名",
	"事迹简介": "事迹简介", "事迹": "事迹简介", "传记": "事迹简介",
	"功名荣誉": "功名荣誉", "功名": "功名荣誉", "荣誉": "功名荣誉",
	"卒因": "卒因", "死因": "卒因", "可信度": "可信度", "备注": "备注", "说明": "备注", "remark": "备注",
}

// PreviewImport 对表头给出智能列映射建议。
func PreviewImport(headers []string, rows [][]string) map[string]any {
	suggested := map[string]string{}
	for _, h := range headers {
		key := strings.ToLower(strings.TrimSpace(h))
		if v, ok := colAlias[key]; ok {
			suggested[h] = v
		} else if v, ok := colAlias[strings.TrimSpace(h)]; ok {
			suggested[h] = v
		}
	}
	preview := rows
	if len(preview) > 10 {
		preview = preview[:10]
	}
	if preview == nil {
		preview = [][]string{}
	}
	return map[string]any{
		"headers": headers, "previewRows": preview, "totalRows": len(rows),
		"suggestedMapping": suggested, "fieldOptions": ImportFieldOptions,
	}
}

// SaveImportDraftReq 保存导入草稿请求（支持原始表格+映射 或 直接明细行）。
type SaveImportDraftReq struct {
	ID         int64            `json:"id"`
	BatchName  string           `json:"batchName"`
	SourceFile string           `json:"sourceFile"`
	Mapping    map[string]string `json:"mapping"`
	Headers    []string         `json:"headers"`
	Rows       [][]string       `json:"rows"`
	ImportLine []map[string]any `json:"importLine"`
}

// SaveImportDraft 保存导入草稿（FUNC-16）：应用映射生成明细行并保存主从批次。
func SaveImportDraft(req SaveImportDraftReq, actor Actor) (map[string]any, error) {
	lines := req.ImportLine
	if len(req.Rows) > 0 && len(req.Headers) > 0 {
		lines = make([]map[string]any, 0, len(req.Rows))
		for i, row := range req.Rows {
			std := map[string]any{}
			for ci, cell := range row {
				if ci >= len(req.Headers) {
					break
				}
				target := strings.TrimSpace(req.Mapping[req.Headers[ci]])
				if target == "" {
					continue
				}
				cell = strings.TrimSpace(cell)
				if cell == "" {
					continue
				}
				if target == "世代" {
					if n, err := parseGeneration(cell); err == nil {
						std[target] = n
					} else {
						std[target] = cell // 保留原文，落库时记失败原因
					}
				} else {
					std[target] = cell
				}
			}
			lines = append(lines, map[string]any{
				"lineNo": i + 1, "rowData": std, "handleResult": "待处理", "failReason": "",
			})
		}
	}
	if lines == nil {
		lines = []map[string]any{}
	}
	batchName := strings.TrimSpace(req.BatchName)
	if batchName == "" {
		batchName = "未命名导入批次"
	}
	payload := map[string]any{
		"id": req.ID, "batchName": batchName, "sourceFile": req.SourceFile,
		"fieldMapping": mustJSON(req.Mapping), "importLine": lines,
	}
	return SaveEntity("import_batch", payload, actor)
}

// SubmitImport 提交导入审核（FUNC-17）：R-02 校验 + syncTriggers.flowRef 启动 PROC-APP-01。
func SubmitImport(id int64, actor Actor) (map[string]any, error) {
	batch, err := qOne("SELECT * FROM import_batch WHERE id=? AND flag=1", id)
	if err != nil {
		return nil, err
	}
	if batch == nil {
		return nil, notFoundErr("导入批次")
	}
	if strVal(batch["batch_status"]) != "草稿" {
		return nil, stateErr("当前批次状态为「%s」，仅草稿状态可提交审核", strVal(batch["batch_status"]))
	}
	lineCount, err := qCount("SELECT COUNT(*) FROM import_line WHERE batch_id=? AND flag=1", id)
	if err != nil {
		return nil, err
	}
	hasName, hasGen, hasGender := false, false, false
	var mapping map[string]string
	_ = json.Unmarshal([]byte(strVal(batch["field_mapping"])), &mapping)
	for _, v := range mapping {
		switch v {
		case "姓名":
			hasName = true
		case "世代":
			hasGen = true
		case "性别":
			hasGender = true
		}
	}
	// 若映射为空（手工批量录入明细行），按明细行数据推断必填字段
	if len(mapping) == 0 && lineCount > 0 {
		rows, _ := store.List(db(), "SELECT row_data FROM import_line WHERE batch_id=? AND flag=1 LIMIT 20", id)
		for _, r := range rows {
			var rd map[string]any
			if json.Unmarshal([]byte(strVal(r["row_data"])), &rd) == nil {
				if strVal(rd["姓名"]) != "" {
					hasName = true
				}
				if strVal(rd["世代"]) != "" {
					hasGen = true
				}
				if strVal(rd["性别"]) != "" {
					hasGender = true
				}
			}
		}
	}
	// R-02 M3 规则求值
	ok := evalRule("RULE-IMPORT-SUBMIT-ELIGIBLE", map[string]any{
		"batchStatus": strVal(batch["batch_status"]), "lineCount": lineCount,
		"hasName": hasName, "hasGeneration": hasGen, "hasGender": hasGender,
	})
	if !ok {
		if lineCount == 0 {
			return nil, bizErr("导入批次没有明细行，不能提交审核")
		}
		return nil, bizErr("字段映射必须包含「姓名」「世代」「性别」三个必填字段后才能提交审核")
	}
	err = txRun(func(tx *gorm.DB) error {
		return triggerSync("Import_Submit", map[string]any{
			"batchId": id, "batchNo": strVal(batch["batch_no"]), "actorId": actor.ID,
			"businessKey": "IMPORT_BATCH:" + strVal(batch["batch_no"]),
		}, tx)
	})
	if err != nil {
		return nil, err
	}
	return GetEntity("import_batch", id)
}

// WithdrawImport 撤回导入审核（FUNC-18）：仅本人提交（族谱管理员例外）且待审核状态。
func WithdrawImport(id int64, actor Actor, isAdmin bool) (map[string]any, error) {
	batch, err := qOne("SELECT * FROM import_batch WHERE id=? AND flag=1", id)
	if err != nil {
		return nil, err
	}
	if batch == nil {
		return nil, notFoundErr("导入批次")
	}
	if strVal(batch["batch_status"]) != "待审核" {
		return nil, stateErr("仅待审核状态的批次可以撤回")
	}
	if !isAdmin && toInt64(batch["submit_by"]) != actor.ID {
		return nil, bizErr("只能撤回本人提交的待审核批次")
	}
	instanceID := toInt64(batch["instance_id"])
	err = txRun(func(tx *gorm.DB) error {
		if instanceID > 0 {
			if err := tx.Exec("UPDATE flow_instance SET status='WITHDRAWN', ended_at=?, updated_at=? WHERE id=? AND status='RUNNING'",
				nowText(), nowText(), instanceID).Error; err != nil {
				return err
			}
			if err := tx.Exec("UPDATE flow_task SET status='CANCEL' WHERE instance_id=? AND status='TODO'", instanceID).Error; err != nil {
				return err
			}
		}
		return tx.Exec("UPDATE import_batch SET batch_status='草稿', updated_at=?, update_by=? WHERE id=?", nowText(), actor.ID, id).Error
	})
	if err != nil {
		return nil, err
	}
	return GetEntity("import_batch", id)
}

// OnImportFlowFinished 审批中心办理后的业务回写钩子（在审批中心同一事务内调用）。
// action: APPROVE / REJECT / RETURN
func OnImportFlowFinished(tx *gorm.DB, instanceID int64, action, comment string, actorID int64) error {
	batch, err := store.One(tx, "SELECT * FROM import_batch WHERE instance_id=? AND flag=1", instanceID)
	if err != nil || batch == nil {
		return err
	}
	batchID := toInt64(batch["id"])
	ts := nowText()
	switch action {
	case "APPROVE":
		if err := tx.Exec("UPDATE import_batch SET batch_status='已通过', audit_opinion=?, updated_at=?, update_by=? WHERE id=?",
			comment, ts, actorID, batchID).Error; err != nil {
			return err
		}
		// 模型驱动：B-APP-01 的 syncTriggers → B-01 Import_WritePersons（落库链）
		return triggerSync("Import_Approve", map[string]any{"batchId": batchID, "actorId": actorID}, tx)
	case "REJECT":
		return tx.Exec("UPDATE import_batch SET batch_status='已驳回', audit_opinion=?, updated_at=?, update_by=? WHERE id=?",
			comment, ts, actorID, batchID).Error
	case "RETURN":
		return tx.Exec("UPDATE import_batch SET batch_status='草稿', audit_opinion=?, updated_at=?, update_by=? WHERE id=?",
			comment, ts, actorID, batchID).Error
	}
	return nil
}

// ---------- 导入落库链 B-01 → B-02 → B-03 → B-04 ----------

// executeImportBatchTx 执行已通过批次的落库链（强一致，行级业务错误仅记该行失败不整批回滚）。
func executeImportBatchTx(tx *gorm.DB, batchID int64) error {
	batch, err := store.One(tx, "SELECT * FROM import_batch WHERE id=?", batchID)
	if err != nil || batch == nil {
		return err
	}
	lines, err := store.List(tx, "SELECT * FROM import_line WHERE batch_id=? AND flag=1 ORDER BY line_no ASC, id ASC", batchID)
	if err != nil {
		return err
	}
	ts := nowText()
	var imported, skipped, failed int64
	batchSeen := map[string]bool{}
	newPersonIDs := []int64{}
	linePersonID := map[int64]int64{}

	// ===== B-01 导入写入人员档案（含 R-04 六维去重判定） =====
	for _, ln := range lines {
		lineID := toInt64(ln["id"])
		var rd map[string]any
		if err := json.Unmarshal([]byte(strVal(ln["row_data"])), &rd); err != nil {
			failed++
			_ = tx.Exec("UPDATE import_line SET handle_result='失败', fail_reason=?, updated_at=? WHERE id=?", "行数据不是合法JSON", ts, lineID).Error
			continue
		}
		name := strings.TrimSpace(strVal(rd["姓名"]))
		if name == "" {
			failed++
			_ = tx.Exec("UPDATE import_line SET handle_result='失败', fail_reason=?, updated_at=? WHERE id=?", "缺少姓名", ts, lineID).Error
			continue
		}
		gender := strings.TrimSpace(strVal(rd["性别"]))
		if gender == "" {
			gender = "男"
		}
		if gender != "男" && gender != "女" && gender != "未知" {
			failed++
			_ = tx.Exec("UPDATE import_line SET handle_result='失败', fail_reason=?, updated_at=? WHERE id=?", "性别不合法："+gender, ts, lineID).Error
			continue
		}
		gen, gerr := parseGenerationAny(rd["世代"])
		if gerr != nil {
			failed++
			_ = tx.Exec("UPDATE import_line SET handle_result='失败', fail_reason=?, updated_at=? WHERE id=?", "世代无法解析："+strVal(rd["世代"]), ts, lineID).Error
			continue
		}
		birthDate := strings.TrimSpace(strVal(rd["公历出生"]))
		fatherName := strings.TrimSpace(strVal(rd["父亲姓名"]))
		motherName := strings.TrimSpace(strVal(rd["母亲姓名"]))

		// R-04 六维去重：姓名+世代+性别+公历出生+父亲姓名+母亲姓名
		matchedCount := 0
		seenKey := fmt.Sprintf("%s|%d|%s|%s|%s|%s", name, gen, gender, birthDate, fatherName, motherName)
		if batchSeen[seenKey] {
			matchedCount = 1
		} else {
			cands, err := store.List(tx, `SELECT id FROM person WHERE flag=1 AND name=? AND generation=? AND gender=? AND COALESCE(birth_date,'')=?`,
				name, gen, gender, birthDate)
			if err != nil {
				return err
			}
			for _, c := range cands {
				pid := toInt64(c["id"])
				// 比对库内已挂接父母姓名（行未填父母则不比较该项）
				fOK, fName := linkedParentName(tx, pid, "父子", "父女")
				mOK, mName := linkedParentName(tx, pid, "母子", "母女")
				if fatherName != "" && (!fOK || fName != fatherName) {
					continue
				}
				if motherName != "" && (!mOK || mName != motherName) {
					continue
				}
				matchedCount++
				break
			}
		}
		if evalRule("RULE-IMPORT-DEDUP-MATCH", map[string]any{"matchedExistingCount": matchedCount}) {
			skipped++
			_ = tx.Exec("UPDATE import_line SET handle_result='已跳过', fail_reason=?, updated_at=? WHERE id=?", "六维去重跳过", ts, lineID).Error
			continue
		}
		// 写入人员档案
		personType := strings.TrimSpace(strVal(rd["人员类型"]))
		if personType == "" {
			if gender == "女" {
				personType = "主要女性"
			} else {
				personType = "主要男性"
			}
		}
		adopt := strings.TrimSpace(strVal(rd["过继类型"]))
		if adopt == "" {
			adopt = "无"
		}
		alive := strings.TrimSpace(strVal(rd["是否在世"]))
		if alive == "" {
			alive = "未知"
		}
		rel := strings.TrimSpace(strVal(rd["可信度"]))
		if rel == "" {
			rel = "中"
		}
		rank := toInt64(rd["排行"])
		row, err := store.One(tx, `INSERT INTO person
			(name, gender, generation, person_type, is_alive, birth_date, death_date, lunar_birth, lunar_death,
			 birth_place, burial_place, zi, hao, rank, gen_name_rel, adoption_type, adoption_note,
			 honor, biography, death_cause, reliability, remark, archive_status, flag, created_at, updated_at)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'正常',1,?,?) RETURNING id`,
			name, gender, gen, personType, alive, birthDate, strVal(rd["公历死亡"]), strVal(rd["农历出生"]), strVal(rd["农历死亡"]),
			strVal(rd["出生地点"]), strVal(rd["葬地"]), strVal(rd["字"]), strVal(rd["号"]), rank, strVal(rd["字辈关联"]), adopt, strVal(rd["领养说明"]),
			strVal(rd["功名荣誉"]), strVal(rd["事迹简介"]), strVal(rd["卒因"]), rel, strVal(rd["备注"]), ts, ts)
		if err != nil {
			return err
		}
		pid := toInt64(row["id"])
		newPersonIDs = append(newPersonIDs, pid)
		linePersonID[lineID] = pid
		batchSeen[seenKey] = true
		imported++
		if err := tx.Exec("UPDATE import_line SET handle_result='已新增', fail_reason='', person_id=?, updated_at=? WHERE id=?", pid, ts, lineID).Error; err != nil {
			return err
		}
	}

	// ===== B-02 导入挂接亲属关系（唯一匹配才挂接，无匹配不阻塞） =====
	// 行号 → 新人员ID
	lineNewPerson := map[int64]int64{}
	for _, ln := range lines {
		if toInt64(ln["person_id"]) > 0 {
			lineNewPerson[toInt64(ln["id"])] = toInt64(ln["person_id"])
		}
	}
	newPersonSet := map[int64]bool{}
	for _, id := range newPersonIDs {
		newPersonSet[id] = true
	}
	spousePairs := [][2]int64{}
	recalcIDs := append([]int64{}, newPersonIDs...)
	for _, ln := range lines {
		childID := linePersonID[toInt64(ln["id"])]
		if childID <= 0 {
			continue
		}
		var rd map[string]any
		_ = json.Unmarshal([]byte(strVal(ln["row_data"])), &rd)
		childGender := strVal(rd["性别"])
		if childGender == "" {
			childGender = "男"
		}
		childGen, _ := parseGenerationAny(rd["世代"])
		// 父亲
		if fn := strings.TrimSpace(strVal(rd["父亲姓名"])); fn != "" {
			if pid := findUniquePerson(tx, fn, "男", int64(childGen-1), newPersonIDs); pid > 0 && pid != childID {
				rt := "父子"
				if childGender == "女" {
					rt = "父女"
				}
				if err := insertKinshipIgnoreDup(tx, rt, pid, childID, ts); err == nil {
					recalcIDs = append(recalcIDs, pid)
				}
			}
		}
		// 母亲
		if mn := strings.TrimSpace(strVal(rd["母亲姓名"])); mn != "" {
			if pid := findUniquePerson(tx, mn, "女", int64(childGen-1), newPersonIDs); pid > 0 && pid != childID {
				rt := "母子"
				if childGender == "女" {
					rt = "母女"
				}
				if err := insertKinshipIgnoreDup(tx, rt, pid, childID, ts); err == nil {
					recalcIDs = append(recalcIDs, pid)
				}
			}
		}
		// 配偶
		if sn := strings.TrimSpace(strVal(rd["配偶姓名"])); sn != "" {
			wantGender := "女"
			if childGender == "女" {
				wantGender = "男"
			}
			if pid := findUniquePerson(tx, sn, wantGender, int64(childGen), newPersonIDs); pid > 0 && pid != childID {
				if err := insertKinshipIgnoreDup(tx, "配偶", childID, pid, ts); err == nil {
					spousePairs = append(spousePairs, [2]int64{childID, pid})
				}
			}
		}
	}

	// ===== B-03 导入组建家庭关联 =====
	// 配偶关系组建家庭
	for _, pair := range spousePairs {
		a, b := pair[0], pair[1]
		pa, _ := store.One(tx, "SELECT id, gender FROM person WHERE id=?", a)
		pb, _ := store.One(tx, "SELECT id, gender FROM person WHERE id=?", b)
		if pa == nil || pb == nil {
			continue
		}
		husband, wife := a, b
		if strVal(pa["gender"]) == "女" {
			husband, wife = b, a
		}
		var cnt int64
		_ = tx.Model(&struct{}{}).Table("family").Where("flag=1 AND ((husband_id=? AND wife_id=?) OR (husband_id=? AND wife_id=?))", husband, wife, wife, husband).Count(&cnt).Error
		if cnt == 0 {
			if err := tx.Exec("INSERT INTO family (husband_id, wife_id, is_primary, is_matrilocal, spouse_label, remark, flag, created_at, updated_at) VALUES (?,?,TRUE,FALSE,'','',1,?,?)",
				husband, wife, ts, ts).Error; err != nil {
				return err
			}
		}
	}
	// 新人员的父母若同属一个家庭，挂接为家庭子女
	for _, childID := range newPersonIDs {
		fid := findFamilyOfParents(tx, childID)
		if fid <= 0 {
			continue
		}
		var cnt int64
		_ = tx.Model(&struct{}{}).Table("family_child").Where("flag=1 AND family_id=? AND child_id=?", fid, childID).Count(&cnt).Error
		if cnt == 0 {
			if err := tx.Exec("INSERT INTO family_child (family_id, child_id, child_order, relationship_type, remark, flag, created_at, updated_at) VALUES (?,?,0,'亲生','',1,?,?)",
				fid, childID, ts, ts).Error; err != nil {
				return err
			}
		}
	}

	// ===== B-04 回填导入批次处理结果 =====
	if err := tx.Exec(`UPDATE import_batch SET imported_count=?, skipped_count=?, failed_count=?, total_rows=?, updated_at=? WHERE id=?`,
		imported, skipped, failed, len(lines), ts, batchID).Error; err != nil {
		return err
	}
	// 重算受影响父/母与新增人员的子嗣数量
	if err := recalcChildrenForPersons(tx, recalcIDs); err != nil {
		return err
	}
	return nil
}

// linkedParentName 查询某人员已挂接的父亲或母亲姓名。
func linkedParentName(tx *gorm.DB, childID int64, types ...string) (bool, string) {
	ph := strings.TrimRight(strings.Repeat("?,", len(types)), ",")
	args := []any{childID}
	for _, t := range types {
		args = append(args, t)
	}
	row, err := store.One(tx, `SELECT p.name FROM kinship k JOIN person p ON p.id = k.person1_id
		WHERE k.flag=1 AND k.person2_id=? AND k.relation_type IN (`+ph+`) LIMIT 1`, args...)
	if err != nil || row == nil {
		return false, ""
	}
	return true, strVal(row["name"])
}

// findUniquePerson 在批次新增人员（优先）与全库中按姓名+性别(+世代)查找唯一匹配人员。
func findUniquePerson(tx *gorm.DB, name, gender string, preferGen int64, newPersonIDs []int64) int64 {
	tryFind := func(inBatch bool) []int64 {
		where := "flag=1 AND name=? AND gender=?"
		args := []any{name, gender}
		if inBatch && len(newPersonIDs) > 0 {
			ph := strings.TrimRight(strings.Repeat("?,", len(newPersonIDs)), ",")
			where += " AND id IN (" + ph + ")"
			for _, id := range newPersonIDs {
				args = append(args, id)
			}
		}
		if preferGen > 0 {
			where += " AND generation=?"
			args = append(args, preferGen)
		}
		rows, _ := store.List(tx, "SELECT id FROM person WHERE "+where+" ORDER BY id LIMIT 5", args...)
		ids := make([]int64, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, toInt64(r["id"]))
		}
		return ids
	}
	// 优先本批次新增 + 期望世代
	ids := tryFind(true)
	if len(ids) == 1 {
		return ids[0]
	}
	if len(ids) == 0 {
		// 放宽世代到全库
		ids = tryFind(false)
		if len(ids) == 1 {
			return ids[0]
		}
		// 再放宽世代（不限定 generation）
		rows, _ := store.List(tx, "SELECT id FROM person WHERE flag=1 AND name=? AND gender=? ORDER BY id LIMIT 5", name, gender)
		if len(rows) == 1 {
			return toInt64(rows[0]["id"])
		}
	}
	return 0
}

// insertKinshipIgnoreDup 插入亲属关系（已存在有效相同关系则跳过）。
func insertKinshipIgnoreDup(tx *gorm.DB, relationType string, p1, p2 int64, ts string) error {
	var cnt int64
	_ = tx.Model(&struct{}{}).Table("kinship").Where("flag=1 AND person1_id=? AND person2_id=? AND relation_type=?", p1, p2, relationType).Count(&cnt).Error
	if cnt > 0 {
		return nil
	}
	return tx.Exec("INSERT INTO kinship (relation_type, person1_id, person2_id, relation_subtype, belong_father_id, remark, flag, created_at, updated_at) VALUES (?,?,?,'亲生',0,'',1,?,?)",
		relationType, p1, p2, ts, ts).Error
}

// findFamilyOfParents 查找某人员父母共同所属的家庭 ID（找不到则尝试基于父母配偶关系新建）。
func findFamilyOfParents(tx *gorm.DB, childID int64) int64 {
	f, _ := store.One(tx, `SELECT p.name FROM kinship k JOIN person p ON p.id=k.person1_id WHERE k.flag=1 AND k.person2_id=? AND k.relation_type IN ('父子','父女') LIMIT 1`, childID)
	m, _ := store.One(tx, `SELECT p.name FROM kinship k JOIN person p ON p.id=k.person1_id WHERE k.flag=1 AND k.person2_id=? AND k.relation_type IN ('母子','母女') LIMIT 1`, childID)
	if f == nil || m == nil {
		return 0
	}
	fr, _ := store.One(tx, `SELECT k.person1_id AS id FROM kinship k WHERE k.flag=1 AND k.person2_id=? AND k.relation_type IN ('父子','父女') LIMIT 1`, childID)
	mr, _ := store.One(tx, `SELECT k.person1_id AS id FROM kinship k WHERE k.flag=1 AND k.person2_id=? AND k.relation_type IN ('母子','母女') LIMIT 1`, childID)
	if fr == nil || mr == nil {
		return 0
	}
	fatherID, motherID := toInt64(fr["id"]), toInt64(mr["id"])
	fam, _ := store.One(tx, `SELECT id FROM family WHERE flag=1 AND ((husband_id=? AND wife_id=?) OR (husband_id=? AND wife_id=?)) LIMIT 1`,
		fatherID, motherID, motherID, fatherID)
	if fam != nil {
		return toInt64(fam["id"])
	}
	// 父母尚无家庭记录：自动组建家庭（以父为丈夫、母为妻子）
	row, err := store.One(tx, `INSERT INTO family (husband_id, wife_id, is_primary, is_matrilocal, spouse_label, remark, flag, created_at, updated_at)
		VALUES (?,?,TRUE,FALSE,'','',1,?,?) RETURNING id`, fatherID, motherID, nowText(), nowText())
	if err == nil && row != nil {
		return toInt64(row["id"])
	}
	return 0
}

// ---------- 世代解析 ----------

// parseGenerationAny 接受 int/float/string，返回世次整数。
func parseGenerationAny(v any) (int, error) {
	switch x := v.(type) {
	case int:
		return x, nil
	case int64:
		return int(x), nil
	case float64:
		return int(x), nil
	case string:
		return parseGeneration(x)
	}
	return 0, fmt.Errorf("无效世代")
}

// parseGeneration 解析世代文本为整数：支持 "12"、"12世"、"十二"、"十二世"、"第十二世"、"廿三" 等。
func parseGeneration(s string) (int, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "第")
	s = strings.TrimSuffix(s, "世")
	s = strings.TrimSuffix(s, "代")
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("世代为空")
	}
	if n, err := strconv.Atoi(s); err == nil {
		if n >= 1 {
			return n, nil
		}
		return 0, fmt.Errorf("世代必须大于等于1")
	}
	// 中文数字
	cn := map[rune]int{'零': 0, '〇': 0, '一': 1, '二': 2, '两': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9}
	total := 0
	cur := 0
	hasNum := false
	for _, r := range s {
		if r == '十' {
			if cur == 0 {
				cur = 1
			}
			total += cur * 10
			cur = 0
			hasNum = true
			continue
		}
		if r == '廿' {
			total += 20
			hasNum = true
			continue
		}
		if r == '卅' {
			total += 30
			hasNum = true
			continue
		}
		if d, ok := cn[r]; ok {
			cur = d
			hasNum = true
			continue
		}
		return 0, fmt.Errorf("无法解析世代：%s", s)
	}
	total += cur
	if !hasNum || total < 1 {
		return 0, fmt.Errorf("无法解析世代：%s", s)
	}
	return total, nil
}

package clan

import (
	"fmt"
	"strings"

	"gorm.io/gorm"

	"gitcode.com/opic-ontology/opic-techbase/internal/store"
)

// ---------- 实体默认值（业务口径）----------

func defaultFor(key string, attr AttrMeta) any {
	switch attr.Name {
	case "gender":
		return "男"
	case "personType":
		return "主要男性"
	case "isAlive":
		return "未知"
	case "adoptionType":
		return "无"
	case "reliability":
		return "中"
	case "marriageType":
		return "未婚"
	case "archiveStatus":
		return "正常"
	case "batchStatus":
		return "草稿"
	case "handleStatus":
		return "待处理"
	case "relationSubtype":
		return "亲生"
	case "relationshipType":
		return "亲生"
	case "branchType":
		return "branch"
	case "category":
		return "逻辑"
	case "severity":
		return "待判"
	case "handleResult":
		return "待处理"
	case "icon":
		return "shrine"
	}
	// 其余按类型零值
	switch attr.Type {
	case "Boolean":
		return false
	case "Integer":
		return int64(0)
	case "AggregateRootRef":
		return nil
	}
	return ""
}

// ---------- 列表 / 详情 ----------

// 列表关键词搜索的列（按实体）。
var keywordCols = map[string][]string{
	"person":          {"name", "former_name", "gen_name_rel", "remark"},
	"kinship":         {"remark"},
	"family":          {"remark", "spouse_label"},
	"branch":          {"branch_name", "description"},
	"gen_name_set":    {"name", "description"},
	"daughter_detail": {"husband_name", "husband_addr"},
	"life_event":      {"event_type", "description", "event_place"},
	"import_batch":    {"batch_no", "batch_name"},
	"quality_issue":   {"issue_name", "issue_desc", "check_code"},
	"replace_entry":   {"original_word", "target_word"},
	"project_meta":    {"project_name", "hall_name"},
}

var listOrder = map[string]string{
	"person":          "ORDER BY generation ASC, rank ASC, sort_order ASC, id ASC",
	"kinship":         "ORDER BY id DESC",
	"family":          "ORDER BY id DESC",
	"branch":          "ORDER BY generation_offset ASC, id ASC",
	"gen_name_set":    "ORDER BY id DESC",
	"daughter_detail": "ORDER BY id DESC",
	"life_event":      "ORDER BY event_date DESC, id DESC",
	"import_batch":    "ORDER BY id DESC",
	"quality_issue":   "ORDER BY CASE handle_status WHEN '待处理' THEN 0 WHEN '已确认' THEN 1 ELSE 2 END, id DESC",
	"replace_entry":   "ORDER BY is_protect ASC, id ASC",
	"project_meta":    "ORDER BY id ASC",
}

// ListEntity 通用列表（分页）。
func ListEntity(key string, q map[string]string, page, size int) (*Page, error) {
	em := Entity(key)
	if em == nil {
		return nil, notFoundErr("对象")
	}
	where := []string{}
	args := []any{}
	if key != "project_meta" {
		if q["includeDeleted"] == "1" {
			// 查看全部（含作废）
		} else {
			where = append(where, "flag = 1")
		}
	}
	if kw := strings.TrimSpace(q["keyword"]); kw != "" {
		cols := keywordCols[key]
		if len(cols) > 0 {
			ors := make([]string, 0, len(cols))
			for _, c := range cols {
				ors = append(ors, c+" LIKE ?")
				args = append(args, "%"+kw+"%")
			}
			where = append(where, "("+strings.Join(ors, " OR ")+")")
		}
	}
	// 常用过滤条件
	filterMap := map[string]string{
		"branchId": "branch_id", "archiveStatus": "archive_status", "personType": "person_type",
		"gender": "gender", "generation": "generation", "generationFrom": "generation", "generationTo": "generation",
		"isAlive": "is_alive", "batchStatus": "batch_status", "severity": "severity", "category": "category",
		"handleStatus": "handle_status", "relationType": "relation_type", "personId": "person_id",
		"familyId": "family_id", "eventType": "event_type", "setId": "set_id", "parentBranchId": "parent_branch_id",
		"isProtect": "is_protect", "showInMain": "show_in_main",
	}
	for param, col := range filterMap {
		v := strings.TrimSpace(q[param])
		if v == "" {
			continue
		}
		switch {
		case param == "generationFrom":
			where = append(where, "generation >= ?")
			args = append(args, toInt64(v))
		case param == "generationTo":
			where = append(where, "generation <= ?")
			args = append(args, toInt64(v))
		case param == "isProtect" || param == "showInMain":
			where = append(where, col+" = ?")
			args = append(args, boolVal(v))
		case param == "branchId" || param == "personId" || param == "familyId" || param == "setId" || param == "parentBranchId" || param == "generation":
			where = append(where, col+" = ?")
			args = append(args, toInt64(v))
		default:
			where = append(where, col+" = ?")
			args = append(args, v)
		}
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}
	total, err := qCount("SELECT COUNT(*) FROM "+em.Table+whereSQL, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList("SELECT * FROM "+em.Table+whereSQL+" "+listOrder[key]+" LIMIT ? OFFSET ?",
		append(args, size, (page-1)*size)...)
	if err != nil {
		return nil, err
	}
	out := camelRows(rows)
	// 对主从实体附加从表数据
	if len(em.Subs) > 0 && key != "project_meta" {
		for _, r := range out {
			pid := toInt64(r["id"])
			for _, sub := range em.Subs {
				subRows, err := qList("SELECT * FROM "+sub.Table+" WHERE "+sub.FK+" = ? AND flag = 1 ORDER BY id ASC", pid)
				if err != nil {
					return nil, err
				}
				// 子表关联字段用 camel 键名（familyChild/genName/importLine）
				r[toCamel(sub.Alias)] = camelRows(subRows)
			}
		}
	}
	if err := attachPersonNames(key, out); err != nil {
		return nil, err
	}
	return &Page{List: out, Total: total, Page: page, Size: size}, nil
}

// GetEntity 单条详情（含从表）。
func GetEntity(key string, id int64) (map[string]any, error) {
	em := Entity(key)
	if em == nil {
		return nil, notFoundErr("对象")
	}
	row, err := qOne("SELECT * FROM "+em.Table+" WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, notFoundErr(em.Name)
	}
	out := camelRow(row)
	for _, sub := range em.Subs {
		subRows, err := qList("SELECT * FROM "+sub.Table+" WHERE "+sub.FK+" = ? AND flag = 1 ORDER BY id ASC", id)
		if err != nil {
			return nil, err
		}
		out[toCamel(sub.Alias)] = camelRows(subRows)
	}
	if err := attachPersonNames(key, []map[string]any{out}); err != nil {
		return nil, err
	}
	return out, nil
}

// ---------- 保存 ----------

// extractValues 按 M1 元数据把请求体转换为规范化的 camel 值映射。
func extractValues(em *EntityMeta, key string, data map[string]any, existing map[string]any, isCreate bool) (map[string]any, error) {
	values := map[string]any{}
	for _, a := range em.Attrs {
		// 读取传入值（camel 优先，兼容 snake）
		raw, provided := data[a.Name]
		if !provided {
			if v2, ok := data[toSnake(a.Name)]; ok {
				raw = v2
				provided = true
			}
		}
		if !provided {
			if !isCreate && existing != nil {
				values[a.Name] = existing[toSnake(a.Name)]
				continue
			}
			values[a.Name] = defaultFor(key, a)
			continue
		}
		// 类型转换
		switch a.Type {
		case "Integer":
			if s, ok := raw.(string); ok && strings.TrimSpace(s) == "" {
				values[a.Name] = int64(0)
			} else {
				values[a.Name] = toInt64(raw)
			}
		case "Boolean":
			values[a.Name] = boolVal(raw)
		case "AggregateRootRef":
			id := toInt64(raw)
			if id <= 0 {
				values[a.Name] = nil
			} else {
				values[a.Name] = id
			}
		default:
			values[a.Name] = strings.TrimSpace(strVal(raw))
		}
	}
	// 必填校验
	for _, a := range em.Attrs {
		if !a.Required {
			continue
		}
		v := values[a.Name]
		if v == nil {
			return nil, bizErr("%s不能为空", a.Label)
		}
		if s, ok := v.(string); ok && strings.TrimSpace(s) == "" {
			return nil, bizErr("%s不能为空", a.Label)
		}
	}
	// 枚举校验
	for _, a := range em.Attrs {
		if len(a.EnumValues) == 0 {
			continue
		}
		s := strVal(values[a.Name])
		if s == "" {
			continue
		}
		ok := false
		for _, ev := range a.EnumValues {
			if ev == s {
				ok = true
				break
			}
		}
		if !ok {
			return nil, bizErr("%s取值不合法，可选：%s", a.Label, strings.Join(a.EnumValues, "/"))
		}
	}
	// 模型驱动 REF/INV 校验（M1 YAML 注册表）
	if err := validateRefAndInv(em, values); err != nil {
		return nil, err
	}
	return values, nil
}

// checkUnique 应用层唯一校验（单属性 unique）。
func checkUnique(em *EntityMeta, values map[string]any, excludeID int64) error {
	for _, a := range em.Attrs {
		if !a.Unique {
			continue
		}
		col := toSnake(a.Name)
		var n int64
		var err error
		if em.Table == "project_meta" {
			continue
		}
		n, err = qCount("SELECT COUNT(*) FROM "+em.Table+" WHERE "+col+" = ? AND flag = 1 AND id <> ?", values[a.Name], excludeID)
		if err != nil {
			return err
		}
		if n > 0 {
			return bizErr("%s「%v」已存在，不能重复", a.Label, values[a.Name])
		}
	}
	return nil
}

// SaveEntity 通用保存（新增或修改，主从同事务）。
func SaveEntity(key string, data map[string]any, actor Actor) (map[string]any, error) {
	em := Entity(key)
	if em == nil {
		return nil, notFoundErr("对象")
	}
	id := toInt64(data["id"])
	isCreate := id <= 0
	// 导入批次：新建时批次编号由系统自动生成（先占位通过必填校验）
	if key == "import_batch" && isCreate && strings.TrimSpace(strVal(data["batchNo"])) == "" {
		data["batchNo"] = "AUTO-GENERATED"
	}
	var existing map[string]any
	if !isCreate {
		var err error
		existing, err = qOne("SELECT * FROM "+em.Table+" WHERE id = ?", id)
		if err != nil {
			return nil, err
		}
		if existing == nil {
			return nil, notFoundErr(em.Name)
		}
	}
	// 替换词条：新建用户词条若与已有保护词条同原词，则覆盖该保护词条（用户表优先）
	if key == "replace_entry" && isCreate && !boolVal(data["isProtect"]) {
		if word := strings.TrimSpace(strVal(data["originalWord"])); word != "" {
			if ex, _ := qOne("SELECT id FROM replace_entry WHERE original_word=? AND flag=1 AND is_protect=TRUE", word); ex != nil {
				id = toInt64(ex["id"])
				isCreate = false
				existing, _ = qOne("SELECT * FROM replace_entry WHERE id=?", id)
				data["_overwriteProtect"] = true
			}
		}
	}
	values, err := extractValues(em, key, data, existing, isCreate)
	if err != nil {
		return nil, err
	}
	// 关系修改时记录旧两端人员，供保存后一并重算子嗣数量
	if key == "kinship" && !isCreate && existing != nil {
		values["_oldPersonIds"] = []int64{toInt64(existing["person1_id"]), toInt64(existing["person2_id"])}
	}
	// 各实体前置业务校验（跨属性/跨对象）
	if err := preSaveCheck(key, id, values, data, em); err != nil {
		return nil, err
	}
	if err := checkUnique(em, values, id); err != nil {
		return nil, err
	}

	var savedID int64
	err = txRun(func(tx *gorm.DB) error {
		if key == "project_meta" {
			// 全局单例 upsert
			if id <= 0 {
				id = 1
			}
			if err := tx.Exec(`INSERT INTO project_meta (id, project_name, hall_name, description, icon)
				VALUES (?, ?, ?, ?, ?)
				ON CONFLICT (id) DO UPDATE SET project_name=EXCLUDED.project_name, hall_name=EXCLUDED.hall_name,
				description=EXCLUDED.description, icon=EXCLUDED.icon, updated_at=to_char(now(),'YYYY-MM-DD HH24:MI:SS')`,
				id, values["projectName"], values["hallName"], values["description"], values["icon"]).Error; err != nil {
				return err
			}
			savedID = id
			return nil
		}
		cols := []string{}
		args := []any{}
		for _, a := range em.Attrs {
			cols = append(cols, toSnake(a.Name))
			args = append(args, values[a.Name])
		}
		ts := nowText()
		if isCreate {
			cols = append(cols, "created_at", "updated_at", "create_by", "update_by")
			args = append(args, ts, ts, actor.ID, actor.ID)
			ph := make([]string, len(cols))
			for i := range cols {
				ph[i] = "?"
			}
			sqlText := "INSERT INTO " + em.Table + " (" + strings.Join(cols, ",") + ") VALUES (" + strings.Join(ph, ",") + ") RETURNING id"
			row, err := store.One(tx, sqlText, args...)
			if err != nil {
				return mapDBErr(err)
			}
			savedID = toInt64(row["id"])
		} else {
			sets := make([]string, 0, len(cols)+1)
			for _, c := range cols {
				sets = append(sets, c+" = ?")
			}
			sets = append(sets, "updated_at = ?", "update_by = ?")
			args = append(args, ts, actor.ID, id)
			sqlText := "UPDATE " + em.Table + " SET " + strings.Join(sets, ", ") + " WHERE id = ?"
			if err := tx.Exec(sqlText, args...).Error; err != nil {
				return mapDBErr(err)
			}
			savedID = id
		}
		// 从表全量替换（聚合内部明细，随主表同事务保存）
		for _, sub := range em.Subs {
			if err := saveSubs(tx, sub, savedID, data); err != nil {
				return err
			}
		}
		// 保存后置业务钩子（事务内）
		if err := postSaveHook(tx, key, savedID, values, actor); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return GetEntity(key, savedID)
}

// saveSubs 保存主从实体的子表数据（全量物理替换，主从同事务）。
func saveSubs(tx *gorm.DB, sub SubMeta, parentID int64, data map[string]any) error {
	subKey := toCamel(sub.Alias)
	rawList, ok := data[subKey]
	if !ok {
		// 也兼容直接传 subs
		rawList, ok = data["subs"]
	}
	if !ok {
		return nil // 未提交从表数据则保持原明细不变
	}
	list := toMapSlice(rawList)
	// 校验子表行（必填、枚举、refRules）
	clean := make([]map[string]any, 0, len(list))
	seenLocal := map[string]bool{}
	for idx, m := range list {
		if m == nil {
			continue
		}
		vals := map[string]any{}
		for _, a := range sub.Attrs {
			raw, provided := m[a.Name]
			if !provided {
				if v2, ok2 := m[toSnake(a.Name)]; ok2 {
					raw = v2
					provided = true
				}
			}
			if !provided {
				switch a.Type {
				case "Boolean":
					vals[a.Name] = false
				case "Integer":
					vals[a.Name] = int64(0)
				default:
					vals[a.Name] = ""
				}
				continue
			}
			switch a.Type {
			case "Integer":
				vals[a.Name] = toInt64(raw)
			case "Boolean":
				vals[a.Name] = boolVal(raw)
			case "AggregateRootRef":
				id := toInt64(raw)
				if id <= 0 {
					vals[a.Name] = nil
				} else {
					vals[a.Name] = id
				}
			default:
				switch raw.(type) {
				case map[string]any, []any:
					vals[a.Name] = mustJSON(raw)
				default:
					vals[a.Name] = strings.TrimSpace(strVal(raw))
				}
			}
		}
		for _, a := range sub.Attrs {
			if !a.Required {
				continue
			}
			v := vals[a.Name]
			if v == nil || (strVal(v) == "" && a.Type != "Integer") {
				return bizErr("第 %d 行「%s」不能为空", idx+1, a.Label)
			}
		}
		for _, a := range sub.Attrs {
			if len(a.EnumValues) == 0 {
				continue
			}
			s := strVal(vals[a.Name])
			if s == "" {
				continue
			}
			ok2 := false
			for _, ev := range a.EnumValues {
				if ev == s {
					ok2 = true
					break
				}
			}
			if !ok2 {
				return bizErr("第 %d 行「%s」取值不合法，可选：%s", idx+1, a.Label, strings.Join(a.EnumValues, "/"))
			}
		}
		if err := validateRefAndInv(&EntityMeta{Attrs: sub.Attrs}, vals); err != nil {
			return err
		}
		// 联合唯一：本地标识（如世代）在列表内不重复
		if sub.LocalID != "" {
			key := strVal(vals[sub.LocalID])
			if key != "" && key != "0" {
				if seenLocal[key] {
					return bizErr("明细行「%s」重复：%s", sub.LocalID, key)
				}
				seenLocal[key] = true
			}
		}
		clean = append(clean, vals)
	}
	// 物理清除旧明细，再插入新明细
	if err := tx.Exec("DELETE FROM "+sub.Table+" WHERE "+sub.FK+" = ?", parentID).Error; err != nil {
		return err
	}
	ts := nowText()
	for _, vals := range clean {
		cols := []string{sub.FK}
		args := []any{parentID}
		for _, a := range sub.Attrs {
			cols = append(cols, toSnake(a.Name))
			args = append(args, vals[a.Name])
		}
		cols = append(cols, "created_at", "updated_at")
		args = append(args, ts, ts)
		ph := make([]string, len(cols))
		for i := range cols {
			ph[i] = "?"
		}
		if err := tx.Exec("INSERT INTO "+sub.Table+" ("+strings.Join(cols, ",")+") VALUES ("+strings.Join(ph, ",")+")", args...).Error; err != nil {
			return mapDBErr(err)
		}
	}
	return nil
}

// mapDBErr 把数据库唯一约束错误转为中文业务错误。
func mapDBErr(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "23505") || strings.Contains(msg, "duplicate key") {
		if strings.Contains(msg, "uq_clan_kinship") {
			return bizErr("同一对人员已存在相同类型的有效亲属关系，不能重复")
		}
		if strings.Contains(msg, "uq_clan_genname") {
			return bizErr("同一字辈表内世代不能重复")
		}
		if strings.Contains(msg, "uq_clan_family_child") {
			return bizErr("同一家庭内子女不能重复")
		}
		return bizErr("数据已存在，不能重复")
	}
	if strings.Contains(msg, "23503") {
		return bizErr("存在关联引用，操作被拒绝")
	}
	return err
}

// DeleteEntity 通用逻辑删除（按实体分派业务拦截与联动）。
func DeleteEntity(key string, id int64, actor Actor) error {
	em := Entity(key)
	if em == nil {
		return notFoundErr("对象")
	}
	if key == "project_meta" {
		return bizErr("项目档案配置不允许删除")
	}
	if key == "person" {
		return ArchivePerson(id, actor)
	}
	if key == "branch" {
		return DeleteBranch(id, actor)
	}
	if key == "kinship" {
		return DeleteKinship(id, actor)
	}
	if key == "gen_name_set" {
		return DeleteGenSet(id, actor)
	}
	if key == "family" {
		return DeleteFamily(id, actor)
	}
	if key == "replace_entry" {
		row, err := qOne("SELECT * FROM replace_entry WHERE id = ?", id)
		if err != nil {
			return err
		}
		if row == nil {
			return notFoundErr("替换词条")
		}
		if boolVal(row["is_protect"]) {
			return bizErr("预置保护词条只读，不可删除")
		}
	}
	return txRun(func(tx *gorm.DB) error {
		if key == "daughter_detail" || key == "life_event" {
			if err := tx.Exec("UPDATE "+em.Table+" SET flag=0, updated_at=? WHERE id=?", nowText(), id).Error; err != nil {
				return err
			}
			return nil
		}
		return tx.Exec("UPDATE "+em.Table+" SET flag=0, updated_at=? WHERE id=?", nowText(), id).Error
	})
}

// ---------- 业务动作：人员作废/恢复、关系解除、分支/字辈/家庭删除 ----------

// ArchivePerson 作废人员（FUNC-02）：R-01 拦截 + 联动 B-06/B-07。
func ArchivePerson(id int64, actor Actor) error {
	row, err := qOne("SELECT * FROM person WHERE id = ? AND flag = 1", id)
	if err != nil {
		return err
	}
	if row == nil {
		return notFoundErr("人员")
	}
	if strVal(row["archive_status"]) == "已作废" {
		return stateErr("人员已处于作废状态")
	}
	// R-01：跨对象引用统计 → M3 规则求值
	refCount, err := personRefCount(id)
	if err != nil {
		return err
	}
	if !evalRule("RULE-PERSON-DELETE-ELIGIBLE", map[string]any{"refCount": refCount}) {
		return bizErr("该人员仍存在 %d 条有效亲属关系或家庭引用，请先解除相关关系后再作废", refCount)
	}
	return txRun(func(tx *gorm.DB) error {
		if err := tx.Exec("UPDATE person SET archive_status='已作废', flag=0, updated_at=?, update_by=? WHERE id=?", nowText(), actor.ID, id).Error; err != nil {
			return err
		}
		// 执行 M2 模型声明的 syncTriggers（B-06 经 R-08 判定、B-07 清理事件）
		return triggerSync("Person_Archive", map[string]any{"personId": id}, tx)
	})
}

// RestorePerson 恢复已作废人员（FUNC-03）。
func RestorePerson(id int64, actor Actor) error {
	row, err := qOne("SELECT * FROM person WHERE id = ?", id)
	if err != nil {
		return err
	}
	if row == nil {
		return notFoundErr("人员")
	}
	if strVal(row["archive_status"]) != "已作废" && toInt64(row["flag"]) == 1 {
		return stateErr("该人员未作废，无需恢复")
	}
	_, err = qExec("UPDATE person SET archive_status='正常', flag=1, updated_at=?, update_by=? WHERE id=?", nowText(), actor.ID, id)
	return err
}

// personRefCount 统计人员的有效引用数（亲属关系+家庭引用）。
func personRefCount(id int64) (int64, error) {
	var n1, n2, n3 int64
	var err error
	if n1, err = qCount(`SELECT COUNT(*) FROM kinship WHERE flag=1 AND (person1_id=? OR person2_id=? OR belong_father_id=?)`, id, id, id); err != nil {
		return 0, err
	}
	if n2, err = qCount(`SELECT COUNT(*) FROM family WHERE flag=1 AND (husband_id=? OR wife_id=?)`, id, id); err != nil {
		return 0, err
	}
	if n3, err = qCount(`SELECT COUNT(*) FROM family_child WHERE flag=1 AND child_id=?`, id); err != nil {
		return 0, err
	}
	return n1 + n2 + n3, nil
}

// DeleteKinship 解除亲属关系（FUNC-09）：逻辑删除 + 联动 B-05。
func DeleteKinship(id int64, actor Actor) error {
	row, err := qOne("SELECT * FROM kinship WHERE id=? AND flag=1", id)
	if err != nil {
		return err
	}
	if row == nil {
		return notFoundErr("亲属关系")
	}
	return txRun(func(tx *gorm.DB) error {
		if err := tx.Exec("UPDATE kinship SET flag=0, updated_at=?, update_by=? WHERE id=?", nowText(), actor.ID, id).Error; err != nil {
			return err
		}
		return triggerSync("Relation_Delete", map[string]any{
			"relationId": id,
			"personIds":  []int64{toInt64(row["person1_id"]), toInt64(row["person2_id"])},
		}, tx)
	})
}

// DeleteBranch 删除分支（FUNC-05）：R-03 拦截 + 联动 B-09。
func DeleteBranch(id int64, actor Actor) error {
	row, err := qOne("SELECT * FROM branch WHERE id=? AND flag=1", id)
	if err != nil {
		return err
	}
	if row == nil {
		return notFoundErr("分支房派")
	}
	childCount, err := qCount("SELECT COUNT(*) FROM branch WHERE flag=1 AND parent_branch_id=?", id)
	if err != nil {
		return err
	}
	if !evalRule("RULE-BRANCH-DELETE-ELIGIBLE", map[string]any{"childBranchCount": childCount}) {
		return bizErr("该分支下仍有 %d 个下级子分支，请先处理子分支后再删除", childCount)
	}
	return txRun(func(tx *gorm.DB) error {
		if err := tx.Exec("UPDATE branch SET flag=0, updated_at=?, update_by=? WHERE id=?", nowText(), actor.ID, id).Error; err != nil {
			return err
		}
		return triggerSync("Branch_Delete", map[string]any{"branchId": id}, tx)
	})
}

// DeleteGenSet 删除字辈表（FUNC-07）：逻辑删除主从 + 联动 B-10。
func DeleteGenSet(id int64, actor Actor) error {
	row, err := qOne("SELECT * FROM gen_name_set WHERE id=? AND flag=1", id)
	if err != nil {
		return err
	}
	if row == nil {
		return notFoundErr("字辈表")
	}
	return txRun(func(tx *gorm.DB) error {
		if err := tx.Exec("UPDATE gen_name_set SET flag=0, updated_at=?, update_by=? WHERE id=?", nowText(), actor.ID, id).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE gen_name SET flag=0, updated_at=? WHERE set_id=?", nowText(), id).Error; err != nil {
			return err
		}
		return triggerSync("GenNameSet_Delete", map[string]any{"setId": id, "setName": strVal(row["name"])}, tx)
	})
}

// DeleteFamily 删除家庭（FUNC-11）：主从逻辑作废 + 联动 B-08。
func DeleteFamily(id int64, actor Actor) error {
	row, err := qOne("SELECT * FROM family WHERE id=? AND flag=1", id)
	if err != nil {
		return err
	}
	if row == nil {
		return notFoundErr("家庭")
	}
	return txRun(func(tx *gorm.DB) error {
		if err := tx.Exec("UPDATE family SET flag=0, updated_at=?, update_by=? WHERE id=?", nowText(), actor.ID, id).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE family_child SET flag=0, updated_at=? WHERE family_id=?", nowText(), id).Error; err != nil {
			return err
		}
		return triggerSync("Family_Delete", map[string]any{"familyId": id}, tx)
	})
}

// preSaveCheck 保存前业务校验（按实体）。
func preSaveCheck(key string, id int64, values map[string]any, data map[string]any, em *EntityMeta) error {
	switch key {
	case "branch":
		if pid := toInt64(values["parentBranchId"]); pid > 0 && pid == id {
			return bizErr("上级分支不能是自身")
		}
	case "daughter_detail":
		if id > 0 {
			// 修改时校验原记录存在
			row, err := qOne("SELECT id FROM daughter_detail WHERE id=?", id)
			if err != nil {
				return err
			}
			if row == nil {
				return notFoundErr("女儿详情")
			}
		}
	case "replace_entry":
		if id > 0 {
			row, err := qOne("SELECT is_protect FROM replace_entry WHERE id=?", id)
			if err != nil {
				return err
			}
			if row != nil && boolVal(row["is_protect"]) && !boolVal(data["_overwriteProtect"]) {
				return bizErr("预置保护词条只读，不可修改")
			}
		}
		if s := strVal(values["originalWord"]) + strVal(values["targetWord"]); strings.ContainsAny(s, "\t\n\r") {
			return bizErr("原词与目标词不能包含制表符或换行符")
		}
		if word := strVal(values["originalWord"]); word != "" {
			if dup, _ := qOne("SELECT id FROM replace_entry WHERE original_word=? AND flag=1 AND id<>?", word, id); dup != nil {
				return bizErr("原词「%s」已存在，不能重复", word)
			}
		}
	case "person":
		// 字辈关联若填写，须存在于有效字辈表名称（软校验提示：不强制阻断历史数据）
		if s := strVal(values["genNameRel"]); s != "" {
			if pid := toInt64(values["branchId"]); pid > 0 {
				b, err := qOne("SELECT id FROM branch WHERE id=? AND flag=1", pid)
				if err != nil {
					return err
				}
				if b == nil {
					return bizErr("所选所属分支不存在或已删除")
				}
			}
		}
	case "import_batch":
		if id == 0 {
			// 新批次自动生成编号 IMP-0001
			var maxID int64
			row, _ := qOne("SELECT COALESCE(MAX(id),0) AS m FROM import_batch")
			maxID = toInt64(row["m"])
			values["batchNo"] = fmt.Sprintf("IMP-%04d", maxID+1)
			values["batchStatus"] = "草稿"
		} else {
			// 非草稿状态不允许修改内容
			row, err := qOne("SELECT batch_status FROM import_batch WHERE id=?", id)
			if err != nil {
				return err
			}
			if row != nil && strVal(row["batch_status"]) != "草稿" {
				return stateErr("当前批次状态为「%s」，仅草稿状态允许修改", strVal(row["batch_status"]))
			}
			values["batchStatus"] = "草稿"
		}
	}
	return nil
}

// postSaveHook 保存后业务钩子（事务内联动）。
func postSaveHook(tx *gorm.DB, key string, id int64, values map[string]any, actor Actor) error {
	switch key {
	case "kinship":
		ids := []int64{toInt64(values["person1Id"]), toInt64(values["person2Id"])}
		if old, ok := values["_oldPersonIds"]; ok {
			ids = append(ids, toInt64Slice(old)...)
		}
		return triggerSync("Relation_Save", map[string]any{"relationId": id, "personIds": ids}, tx)
	case "import_batch":
		// 保存草稿后重算总行数
		var n int64
		if err := tx.Model(&struct{}{}).Table("import_line").Where("batch_id = ? AND flag = 1", id).Count(&n).Error; err != nil {
			return err
		}
		return tx.Exec("UPDATE import_batch SET total_rows=?, planned_new=? WHERE id=?", n, n, id).Error
	}
	return nil
}

// toMapSlice 兼容 []map[string]any 与 []any 两种列表类型。
func toMapSlice(v any) []map[string]any {
	switch x := v.(type) {
	case []map[string]any:
		return x
	case []any:
		out := make([]map[string]any, 0, len(x))
		for _, it := range x {
			if m, ok := it.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	}
	return nil
}

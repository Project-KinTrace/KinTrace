package clan

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"

	"gitcode.com/opic-ontology/opic-techbase/internal/store"
)

// ---------- 数据校验扫描（FUNC-19：R-05 / R-06 / R-07 判定）----------

// ScanQuality 执行数据校验扫描并生成待处理问题记录。
func ScanQuality(actor Actor) (map[string]any, error) {
	scanBatchNo := "SCAN-" + time.Now().Format("20060102150405")
	ts := nowText()
	var total, spanCnt, dupCnt, orphanCnt int

	insertIssue := func(checkCode, issueName, category, severity, desc, personIDsJSON, suggestion string) error {
		// 去重：相同检查项 + 相同人员集合 且 未修复/未忽略/未确认 的问题不重复生成；
		// 已忽略、已确认、已修复的记录保留，不再重复生成。
		n, err := qCount(`SELECT COUNT(*) FROM quality_issue WHERE flag=1 AND check_code=? AND person_ids_json=? AND handle_status IN ('待处理','已忽略','已确认','已修复')`,
			checkCode, personIDsJSON)
		if err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		if _, err := qExec(`INSERT INTO quality_issue (check_code, issue_name, category, severity, issue_desc, person_ids_json, suggestion, handle_status, reason, scan_batch_no, flag, created_at, updated_at)
			VALUES (?,?,?,?,?,?,?,'待处理','',?,1,?,?)`,
			checkCode, issueName, category, severity, desc, personIDsJSON, suggestion, scanBatchNo, ts, ts); err != nil {
			return err
		}
		total++
		return nil
	}

	// R-05 父子世代跨度异常
	rels, err := qList(`SELECT k.id, k.person1_id, k.person2_id, p1.name AS p1name, p1.generation AS p1gen, p2.name AS p2name, p2.generation AS p2gen
		FROM kinship k JOIN person p1 ON p1.id=k.person1_id AND p1.flag=1 JOIN person p2 ON p2.id=k.person2_id AND p2.flag=1
		WHERE k.flag=1 AND k.relation_type IN ('父子','父女')`)
	if err != nil {
		return nil, err
	}
	for _, r := range rels {
		pg, cg := toInt64(r["p1gen"]), toInt64(r["p2gen"])
		if evalRule("RULE-CHECK-GEN-SPAN", map[string]any{"parentGeneration": pg, "childGeneration": cg}) {
			ids := []int64{toInt64(r["person1_id"]), toInt64(r["person2_id"])}
			desc := fmt.Sprintf("父子关系「%s」（%d世）与「%s」（%d世）世代跨度异常，应为父世代+1", strVal(r["p1name"]), pg, strVal(r["p2name"]), cg)
			if err := insertIssue("SPAN_PARENT_GEN", "父子世代跨度异常", "核心关系", "硬错", desc, mustJSON(ids), fmt.Sprintf("可将「%s」的世代修正为 %d 世", strVal(r["p2name"]), pg+1)); err != nil {
				return nil, err
			}
			spanCnt++
		}
	}

	// R-06 同世代重名
	groups, err := qList(`SELECT name, generation, COUNT(*) AS c, STRING_AGG(id::text, ',' ORDER BY id) AS ids
		FROM person WHERE flag=1 AND archive_status='正常' GROUP BY name, generation HAVING COUNT(*) >= 2 ORDER BY c DESC, generation ASC`)
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		c := toInt64(g["c"])
		if !evalRule("RULE-CHECK-DUP-NAME", map[string]any{"sameNameSameGenCount": c}) {
			continue
		}
		idStrs := strings.Split(strVal(g["ids"]), ",")
		ids := make([]int64, 0, len(idStrs))
		for _, s := range idStrs {
			ids = append(ids, toInt64(s))
		}
		desc := fmt.Sprintf("第 %d 世存在 %d 名同名「%s」人员（ID: %s），请核对是否重复录入", toInt64(g["generation"]), c, strVal(g["name"]), strVal(g["ids"]))
		if err := insertIssue("DUP_SAME_GEN", "同世代重名", "逻辑", "待判", desc, mustJSON(ids), "请人工核对后选择主次记录合并，或补充字号等区分信息"); err != nil {
			return nil, err
		}
		dupCnt++
	}

	// R-07 孤立人员
	persons, err := qList(`SELECT id, name, generation FROM person WHERE flag=1 AND archive_status='正常' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	for _, p := range persons {
		pid := toInt64(p["id"])
		relCount, err := qCount(`SELECT COUNT(*) FROM kinship WHERE flag=1 AND (person1_id=? OR person2_id=? OR belong_father_id=?)`, pid, pid, pid)
		if err != nil {
			return nil, err
		}
		startCount, err := qCount(`SELECT COUNT(*) FROM branch WHERE flag=1 AND start_person_id=?`, pid)
		if err != nil {
			return nil, err
		}
		if evalRule("RULE-CHECK-ORPHAN", map[string]any{"relationCount": relCount, "branchStartCount": startCount}) {
			desc := fmt.Sprintf("人员「%s」（第 %d 世，ID:%d）无任何亲属关系，且不是分支起始人员", strVal(p["name"]), toInt64(p["generation"]), pid)
			if err := insertIssue("ORPHAN", "孤立人员", "辅助", "待判", desc, mustJSON([]int64{pid}), "核实是否为独立始祖或漏挂关系；确认无误后可执行删除孤立人员"); err != nil {
				return nil, err
			}
			orphanCnt++
		}
	}

	return map[string]any{
		"scanBatchNo": scanBatchNo, "total": total,
		"spanCount": spanCnt, "dupCount": dupCnt, "orphanCount": orphanCnt,
	}, nil
}

// ---------- 快照保存与恢复 ----------

type repairSnapshot struct {
	ActionType string              `json:"actionType"`
	Summary    string              `json:"summary"`
	PersonIDs  []int64             `json:"personIds"`
	IssueIDs   []int64             `json:"issueIds"`
	Persons    []map[string]any    `json:"persons"`
	Kinships   []map[string]any    `json:"kinships"`
	Families   []map[string]any    `json:"families"`
	FamChilds  []map[string]any    `json:"familyChildren"`
	Issues     []map[string]any    `json:"issues"`
}

// snapshotDir 快照文件目录。
func snapshotDir() string {
	dir := filepath.Join("data", "snapshots")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// takeSnapshotTx 在事务内采集受影响数据快照并写入文件与 repair_snapshot 台账。
func takeSnapshotTx(tx *gorm.DB, personIDs, issueIDs []int64, actionType, summary string, actor Actor) (int64, map[string]any, error) {
	// 去重 personIDs
	seen := map[int64]bool{}
	uids := []int64{}
	for _, id := range personIDs {
		if id > 0 && !seen[id] {
			seen[id] = true
			uids = append(uids, id)
		}
	}
	snap := repairSnapshot{ActionType: actionType, Summary: summary, PersonIDs: uids, IssueIDs: issueIDs}
	if len(uids) > 0 {
		ph := strings.TrimRight(strings.Repeat("?,", len(uids)), ",")
		args := make([]any, 0, len(uids))
		for _, id := range uids {
			args = append(args, id)
		}
		snap.Persons, _ = store.List(tx, "SELECT * FROM person WHERE id IN ("+ph+")", args...)
		snap.Kinships, _ = store.List(tx, "SELECT * FROM kinship WHERE flag=1 AND (person1_id IN ("+ph+") OR person2_id IN ("+ph+") OR belong_father_id IN ("+ph+"))", append(args, append(args, args...)...)...)
		snap.FamChilds, _ = store.List(tx, "SELECT * FROM family_child WHERE flag=1 AND child_id IN ("+ph+")", args...)
		// 相关家庭（子女所属家庭 + 涉及人员作为夫妻的家庭）
		famIDSet := map[int64]bool{}
		for _, fc := range snap.FamChilds {
			if fid := toInt64(fc["family_id"]); fid > 0 {
				famIDSet[fid] = true
			}
		}
		fams, _ := store.List(tx, "SELECT * FROM family WHERE flag=1 AND (husband_id IN ("+ph+") OR wife_id IN ("+ph+"))", append(args, args...)...)
		for _, fm := range fams {
			famIDSet[toInt64(fm["id"])] = true
		}
		for fid := range famIDSet {
			fm, _ := store.One(tx, "SELECT * FROM family WHERE id=?", fid)
			if fm != nil {
				snap.Families = append(snap.Families, fm)
				extra, _ := store.List(tx, "SELECT * FROM family_child WHERE flag=1 AND family_id=?", fid)
				for _, fc := range extra {
					// 避免重复
					dup := false
					for _, ex := range snap.FamChilds {
						if toInt64(ex["id"]) == toInt64(fc["id"]) {
							dup = true
							break
						}
					}
					if !dup {
						snap.FamChilds = append(snap.FamChilds, fc)
					}
				}
			}
		}
	}
	// 涉及问题（指定 ID 或涉及人员相关的未修复问题）
	issueSet := map[int64]bool{}
	for _, iid := range issueIDs {
		if iid > 0 && !issueSet[iid] {
			issueSet[iid] = true
		}
	}
	if len(issueSet) == 0 && len(uids) > 0 {
		all, _ := store.List(tx, "SELECT * FROM quality_issue WHERE flag=1 AND handle_status IN ('待处理','已确认')")
		for _, is := range all {
			var ids []int64
			_ = json.Unmarshal([]byte(strVal(is["person_ids_json"])), &ids)
			for _, pid := range ids {
				if seen[pid] {
					issueSet[toInt64(is["id"])] = true
					break
				}
			}
		}
	}
	for iid := range issueSet {
		is, _ := store.One(tx, "SELECT * FROM quality_issue WHERE id=?", iid)
		if is != nil {
			snap.Issues = append(snap.Issues, is)
		}
	}
	// 落盘
	fileName := fmt.Sprintf("snap_%s_%s.json", time.Now().Format("20060102150405"), actionType)
	path := filepath.Join(snapshotDir(), fileName)
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return 0, nil, err
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return 0, nil, err
	}
	row, err := store.One(tx, `INSERT INTO repair_snapshot (snapshot_path, action_type, summary, created_by, created_at, rolled_back)
		VALUES (?,?,?,?,?,0) RETURNING id`, path, actionType, summary, actor.ID, nowText())
	if err != nil {
		return 0, nil, err
	}
	snapMap := map[string]any{}
	_ = json.Unmarshal(raw, &snapMap)
	return toInt64(row["id"]), snapMap, nil
}

// restoreRelationsFromSnapshot B-13：恢复亲属关系快照。
func restoreRelationsFromSnapshot(tx *gorm.DB, snapshot map[string]any) error {
	snap := snapshotFromMap(snapshot)
	if len(snap.PersonIDs) == 0 {
		return nil
	}
	ph := strings.TrimRight(strings.Repeat("?,", len(snap.PersonIDs)), ",")
	args := make([]any, 0, len(snap.PersonIDs))
	for _, id := range snap.PersonIDs {
		args = append(args, id)
	}
	// 物理清除当前涉及人员的关系，再按快照原样恢复
	if err := tx.Exec("DELETE FROM kinship WHERE person1_id IN ("+ph+") OR person2_id IN ("+ph+") OR belong_father_id IN ("+ph+")",
		append(args, append(args, args...)...)...).Error; err != nil {
		return err
	}
	return insertRowsWithID(tx, "kinship", snap.Kinships)
}

// restoreFamiliesFromSnapshot B-14：恢复家庭及家庭子女快照。
func restoreFamiliesFromSnapshot(tx *gorm.DB, snapshot map[string]any) error {
	snap := snapshotFromMap(snapshot)
	// 清除当前相关家庭子女与家庭行
	if len(snap.PersonIDs) > 0 {
		ph := strings.TrimRight(strings.Repeat("?,", len(snap.PersonIDs)), ",")
		args := make([]any, 0, len(snap.PersonIDs))
		for _, id := range snap.PersonIDs {
			args = append(args, id)
		}
		if err := tx.Exec("DELETE FROM family_child WHERE child_id IN ("+ph+")", args...).Error; err != nil {
			return err
		}
	}
	for _, fm := range snap.Families {
		fid := toInt64(fm["id"])
		if err := tx.Exec("DELETE FROM family_child WHERE family_id=?", fid).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM family WHERE id=?", fid).Error; err != nil {
			return err
		}
	}
	if err := insertRowsWithID(tx, "family", snap.Families); err != nil {
		return err
	}
	return insertRowsWithID(tx, "family_child", snap.FamChilds)
}

// restoreIssuesFromSnapshot B-15：恢复校验问题处理状态。
func restoreIssuesFromSnapshot(tx *gorm.DB, snapshot map[string]any) error {
	snap := snapshotFromMap(snapshot)
	ts := nowText()
	for _, is := range snap.Issues {
		if err := tx.Exec("UPDATE quality_issue SET handle_status=?, reason=?, flag=?, updated_at=? WHERE id=?",
			strVal(is["handle_status"]), strVal(is["reason"]), toInt64(is["flag"]), ts, toInt64(is["id"])).Error; err != nil {
			return err
		}
	}
	return nil
}

func snapshotFromMap(m map[string]any) repairSnapshot {
	raw, _ := json.Marshal(m)
	var snap repairSnapshot
	_ = json.Unmarshal(raw, &snap)
	return snap
}

// insertRowsWithID 按原 id 插入快照行（BIGSERIAL 显式指定 id 合法）。
func insertRowsWithID(tx *gorm.DB, table string, rows []map[string]any) error {
	for _, r := range rows {
		cols := make([]string, 0, len(r))
		args := make([]any, 0, len(r))
		for _, k := range sortKeys(r) {
			cols = append(cols, k)
			args = append(args, r[k])
		}
		ph := make([]string, len(cols))
		for i := range cols {
			ph[i] = "?"
		}
		if err := tx.Exec("INSERT INTO "+table+" ("+strings.Join(cols, ",")+") VALUES ("+strings.Join(ph, ",")+")", args...).Error; err != nil {
			return err
		}
	}
	return nil
}

// ---------- 修复跨度（FUNC-20）----------

// FixSpan 修复父子世代跨度：将子方世代修正为父世代+1（可回滚）。
func FixSpan(issueIDs []int64, all bool, actor Actor) (map[string]any, error) {
	where := "flag=1 AND check_code='SPAN_PARENT_GEN' AND handle_status IN ('待处理','已确认')"
	args := []any{}
	if !all {
		if len(issueIDs) == 0 {
			return nil, bizErr("请选择要修复的问题记录")
		}
		ph := strings.TrimRight(strings.Repeat("?,", len(issueIDs)), ",")
		where += " AND id IN (" + ph + ")"
		for _, id := range issueIDs {
			args = append(args, id)
		}
	}
	issues, err := qList("SELECT * FROM quality_issue WHERE "+where, args...)
	if err != nil {
		return nil, err
	}
	if len(issues) == 0 {
		return nil, bizErr("当前没有可修复的父子世代跨度异常问题")
	}
	// 计算修复目标
	type fixItem struct {
		issueID int64
		childID int64
		newGen  int64
	}
	fixes := []fixItem{}
	personIDs := []int64{}
	issueIDList := []int64{}
	seenFix := map[int64]bool{}
	for _, is := range issues {
		var pids []int64
		_ = json.Unmarshal([]byte(strVal(is["person_ids_json"])), &pids)
		if len(pids) < 2 {
			continue
		}
		parent, err := qOne("SELECT * FROM person WHERE id=? AND flag=1", pids[0])
		if err != nil {
			return nil, err
		}
		child, err := qOne("SELECT * FROM person WHERE id=? AND flag=1", pids[1])
		if err != nil {
			return nil, err
		}
		if parent == nil || child == nil {
			continue
		}
		// R-05 规则确认异常，目标世代 = 父世代 + 1
		if !evalRule("RULE-CHECK-GEN-SPAN", map[string]any{"parentGeneration": toInt64(parent["generation"]), "childGeneration": toInt64(child["generation"])}) {
			continue
		}
		childID := pids[1]
		if seenFix[childID] {
			continue
		}
		seenFix[childID] = true
		fixes = append(fixes, fixItem{issueID: toInt64(is["id"]), childID: childID, newGen: toInt64(parent["generation"]) + 1})
		personIDs = append(personIDs, childID)
		issueIDList = append(issueIDList, toInt64(is["id"]))
	}
	if len(fixes) == 0 {
		return nil, bizErr("没有可实际修复的世代跨度问题（可能父子数据已变化）")
	}
	var snapID int64
	err = txRun(func(tx *gorm.DB) error {
		var err error
		snapID, _, err = takeSnapshotTx(tx, personIDs, issueIDList, "FIX_SPAN", fmt.Sprintf("修复父子世代跨度 %d 条", len(fixes)), actor)
		if err != nil {
			return err
		}
		ts := nowText()
		for _, f := range fixes {
			if err := tx.Exec("UPDATE person SET generation=?, updated_at=?, update_by=? WHERE id=?", f.newGen, ts, actor.ID, f.childID).Error; err != nil {
				return err
			}
		}
		// 模型驱动：Issue_FixSpan 的 syncTriggers → B-16 Issue_MarkFixed
		return triggerSync("Issue_FixSpan", map[string]any{
			"issueIds": issueIDList, "personIds": personIDs, "actorId": actor.ID,
		}, tx)
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"fixed": len(fixes), "snapshotId": snapID}, nil
}

// ---------- 合并重名人员（FUNC-21）----------

// MergePersons 合并重名人员：主记录保留并补充字段，次记录作废，关系与家庭归属迁移（可回滚）。
func MergePersons(mainID, subID int64, issueIDs []int64, actor Actor) (map[string]any, error) {
	if mainID <= 0 || subID <= 0 || mainID == subID {
		return nil, bizErr("请选择两条不同的人员记录作为主记录与次记录")
	}
	mainRow, err := qOne("SELECT * FROM person WHERE id=? AND flag=1", mainID)
	if err != nil {
		return nil, err
	}
	subRow, err := qOne("SELECT * FROM person WHERE id=? AND flag=1", subID)
	if err != nil {
		return nil, err
	}
	if mainRow == nil || subRow == nil {
		return nil, bizErr("主记录或次记录不存在/已作废")
	}
	var snapID int64
	err = txRun(func(tx *gorm.DB) error {
		// 自动收集涉及问题（同世代重名）
		iids := issueIDs
		if len(iids) == 0 {
			rows, _ := store.List(tx, `SELECT id, person_ids_json FROM quality_issue WHERE flag=1 AND check_code='DUP_SAME_GEN' AND handle_status IN ('待处理','已确认')`)
			for _, r := range rows {
				var ids []int64
				_ = json.Unmarshal([]byte(strVal(r["person_ids_json"])), &ids)
				hasMain, hasSub := false, false
				for _, pid := range ids {
					if pid == mainID {
						hasMain = true
					}
					if pid == subID {
						hasSub = true
					}
				}
				if hasMain && hasSub {
					iids = append(iids, toInt64(r["id"]))
				}
			}
		}
		var err error
		snapID, _, err = takeSnapshotTx(tx, []int64{mainID, subID}, iids, "MERGE_PERSON", fmt.Sprintf("合并重名人员：主#%d ← 次#%d", mainID, subID), actor)
		if err != nil {
			return err
		}
		ts := nowText()
		// 主记录字段补充（主记录为准，次记录别名/备注追加）
		mainFormer := strVal(mainRow["former_name"])
		subName := strVal(subRow["name"])
		mainName := strVal(mainRow["name"])
		if subName != "" && subName != mainName && !strings.Contains(mainFormer, subName) {
			if mainFormer != "" {
				mainFormer += "、"
			}
			mainFormer += subName
		}
		if sf := strVal(subRow["former_name"]); sf != "" && !strings.Contains(mainFormer, sf) {
			if mainFormer != "" {
				mainFormer += "、"
			}
			mainFormer += sf
		}
		mainRemark := strVal(mainRow["remark"])
		if sr := strVal(subRow["remark"]); sr != "" && !strings.Contains(mainRemark, sr) {
			if mainRemark != "" {
				mainRemark += "\n"
			}
			mainRemark += "【合并自#" + itoa(subID) + "】" + sr
		}
		mainBio := strVal(mainRow["biography"])
		if mainBio == "" {
			mainBio = strVal(subRow["biography"])
		}
		mainHonor := strVal(mainRow["honor"])
		if mainHonor == "" {
			mainHonor = strVal(subRow["honor"])
		}
		mainGenRel := strVal(mainRow["gen_name_rel"])
		if mainGenRel == "" {
			mainGenRel = strVal(subRow["gen_name_rel"])
		}
		if err := tx.Exec(`UPDATE person SET former_name=?, remark=?, biography=?, honor=?, gen_name_rel=?, updated_at=?, update_by=? WHERE id=?`,
			mainFormer, mainRemark, mainBio, mainHonor, mainGenRel, ts, actor.ID, mainID).Error; err != nil {
			return err
		}
		// 次记录作废
		if err := tx.Exec("UPDATE person SET archive_status='已作废', flag=0, updated_at=?, update_by=? WHERE id=?", ts, actor.ID, subID).Error; err != nil {
			return err
		}
		// 模型驱动：Issue_MergePerson 的 syncTriggers → B-11 Relation_MigrateToMain → B-12 FamilyChild_MigrateToMain → B-16 Issue_MarkFixed
		if err := triggerSync("Issue_MergePerson", map[string]any{
			"mainId": mainID, "subId": subID, "issueIds": iids, "personIds": []int64{mainID, subID}, "actorId": actor.ID,
		}, tx); err != nil {
			return err
		}
		return recalcChildrenForPersons(tx, []int64{mainID, subID})
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"mainId": mainID, "subId": subID, "snapshotId": snapID}, nil
}

// migrateRelations B-11：将次人员参与的关系迁移到主人员（冗余边作废）。
func migrateRelations(tx *gorm.DB, mainID, subID int64) error {
	rels, err := store.List(tx, "SELECT * FROM kinship WHERE flag=1 AND (person1_id=? OR person2_id=? OR belong_father_id=?)", subID, subID, subID)
	if err != nil {
		return err
	}
	ts := nowText()
	for _, r := range rels {
		rid := toInt64(r["id"])
		p1, p2, bf := toInt64(r["person1_id"]), toInt64(r["person2_id"]), toInt64(r["belong_father_id"])
		if p1 == subID {
			p1 = mainID
		}
		if p2 == subID {
			p2 = mainID
		}
		if bf == subID {
			bf = mainID
		}
		// 迁移后自关系或与主人员已有同类型有效关系 → 作废次人员冗余边
		if p1 == p2 {
			if err := tx.Exec("UPDATE kinship SET flag=0, updated_at=? WHERE id=?", ts, rid).Error; err != nil {
				return err
			}
			continue
		}
		var dup int64
		_ = tx.Model(&struct{}{}).Table("kinship").Where("flag=1 AND id<>? AND person1_id=? AND person2_id=? AND relation_type=?", rid, p1, p2, strVal(r["relation_type"])).Count(&dup).Error
		if dup > 0 {
			if err := tx.Exec("UPDATE kinship SET flag=0, updated_at=? WHERE id=?", ts, rid).Error; err != nil {
				return err
			}
			continue
		}
		if err := tx.Exec("UPDATE kinship SET person1_id=?, person2_id=?, belong_father_id=?, updated_at=? WHERE id=?", p1, p2, bf, ts, rid).Error; err != nil {
			return err
		}
	}
	return nil
}

// migrateFamilyChildren B-12：将次人员的家庭子女归属迁移到主人员（同家庭去重）。
func migrateFamilyChildren(tx *gorm.DB, mainID, subID int64) error {
	rows, err := store.List(tx, "SELECT * FROM family_child WHERE flag=1 AND child_id=?", subID)
	if err != nil {
		return err
	}
	ts := nowText()
	for _, r := range rows {
		rid, fid := toInt64(r["id"]), toInt64(r["family_id"])
		var dup int64
		_ = tx.Model(&struct{}{}).Table("family_child").Where("flag=1 AND family_id=? AND child_id=? AND id<>?", fid, mainID, rid).Count(&dup).Error
		if dup > 0 {
			if err := tx.Exec("UPDATE family_child SET flag=0, updated_at=? WHERE id=?", ts, rid).Error; err != nil {
				return err
			}
			continue
		}
		if err := tx.Exec("UPDATE family_child SET child_id=?, updated_at=? WHERE id=?", mainID, ts, rid).Error; err != nil {
			return err
		}
	}
	return nil
}

// ---------- 删除孤立人员（FUNC-22）----------

// DeleteOrphan 删除孤立人员（逻辑作废，可回滚）。
func DeleteOrphan(personID int64, issueIDs []int64, actor Actor) (map[string]any, error) {
	p, err := qOne("SELECT * FROM person WHERE id=? AND flag=1", personID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, notFoundErr("人员")
	}
	if strVal(p["archive_status"]) != "正常" {
		return nil, stateErr("该人员已作废")
	}
	relCount, err := qCount("SELECT COUNT(*) FROM kinship WHERE flag=1 AND (person1_id=? OR person2_id=? OR belong_father_id=?)", personID, personID, personID)
	if err != nil {
		return nil, err
	}
	startCount, err := qCount("SELECT COUNT(*) FROM branch WHERE flag=1 AND start_person_id=?", personID)
	if err != nil {
		return nil, err
	}
	if !evalRule("RULE-CHECK-ORPHAN", map[string]any{"relationCount": relCount, "branchStartCount": startCount}) {
		return nil, bizErr("该人员已存在亲属关系或为分支起始人员，不属于孤立人员，不能按孤立人员删除")
	}
	var snapID int64
	err = txRun(func(tx *gorm.DB) error {
		iids := issueIDs
		if len(iids) == 0 {
			rows, _ := store.List(tx, `SELECT id, person_ids_json FROM quality_issue WHERE flag=1 AND check_code='ORPHAN' AND handle_status IN ('待处理','已确认')`)
			for _, r := range rows {
				var ids []int64
				_ = json.Unmarshal([]byte(strVal(r["person_ids_json"])), &ids)
				for _, pid := range ids {
					if pid == personID {
						iids = append(iids, toInt64(r["id"]))
					}
				}
			}
		}
		var err error
		snapID, _, err = takeSnapshotTx(tx, []int64{personID}, iids, "DELETE_ORPHAN", fmt.Sprintf("删除孤立人员 #%d %s", personID, strVal(p["name"])), actor)
		if err != nil {
			return err
		}
		ts := nowText()
		if err := tx.Exec("UPDATE person SET archive_status='已作废', flag=0, updated_at=?, update_by=? WHERE id=?", ts, actor.ID, personID).Error; err != nil {
			return err
		}
		// 模型驱动：Issue_DeleteOrphan 的 syncTriggers → [R-08]→B-06、B-16
		return triggerSync("Issue_DeleteOrphan", map[string]any{
			"personId": personID, "issueIds": iids, "personIds": []int64{personID}, "actorId": actor.ID,
		}, tx)
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"deleted": personID, "snapshotId": snapID}, nil
}

// ---------- 回滚上次修复（FUNC-23）----------

// RollbackLastFix 回滚最近一次尚未回滚的修复/合并/删除操作。
func RollbackLastFix(actor Actor) (map[string]any, error) {
	snapRow, err := qOne("SELECT * FROM repair_snapshot WHERE rolled_back=0 ORDER BY id DESC LIMIT 1")
	if err != nil {
		return nil, err
	}
	if snapRow == nil {
		return nil, bizErr("当前没有可回滚的修复记录")
	}
	raw, err := os.ReadFile(strVal(snapRow["snapshot_path"]))
	if err != nil {
		return nil, bizErr("读取快照文件失败：%v", err)
	}
	var snap map[string]any
	if err := json.Unmarshal(raw, &snap); err != nil {
		return nil, bizErr("快照文件解析失败")
	}
	snapParsed := snapshotFromMap(snap)
	err = txRun(func(tx *gorm.DB) error {
		ts := nowText()
		// 1) 恢复人员行（全字段按快照还原）
		for _, pr := range snapParsed.Persons {
			id := toInt64(pr["id"])
			if err := tx.Exec(`UPDATE person SET name=?, gender=?, generation=?, person_type=?, branch_id=?, gen_name_rel=?, is_alive=?,
				birth_date=?, lunar_birth=?, death_date=?, lunar_death=?, birth_place=?, burial_place=?, zi=?, hao=?, biao=?, hui=?, kao=?, bi=?,
				former_name=?, marriage_type=?, rank=?, show_in_main=?, sort_order=?, adoption_type=?, adoption_note=?, children_count=?,
				death_cause=?, honor=?, biography=?, important_dates=?, contact=?, photo_path=?, data_source=?, reliability=?, remark=?,
				archive_status=?, flag=?, updated_at=?, update_by=? WHERE id=?`,
				pr["name"], pr["gender"], pr["generation"], pr["person_type"], pr["branch_id"], pr["gen_name_rel"], pr["is_alive"],
				pr["birth_date"], pr["lunar_birth"], pr["death_date"], pr["lunar_death"], pr["birth_place"], pr["burial_place"], pr["zi"], pr["hao"], pr["biao"], pr["hui"], pr["kao"], pr["bi"],
				pr["former_name"], pr["marriage_type"], pr["rank"], pr["show_in_main"], pr["sort_order"], pr["adoption_type"], pr["adoption_note"], pr["children_count"],
				pr["death_cause"], pr["honor"], pr["biography"], pr["important_dates"], pr["contact"], pr["photo_path"], pr["data_source"], pr["reliability"], pr["remark"],
				pr["archive_status"], pr["flag"], ts, actor.ID, id).Error; err != nil {
				return err
			}
		}
		// 2) 模型驱动：Issue_Rollback 的 syncTriggers → B-13 恢复关系 → B-14 恢复家庭 → B-15 恢复问题状态
		if err := triggerSync("Issue_Rollback", map[string]any{"snapshot": snap, "actorId": actor.ID}, tx); err != nil {
			return err
		}
		// 3) 重算子嗣数量
		if err := recalcChildrenForPersons(tx, snapParsed.PersonIDs); err != nil {
			return err
		}
		// 4) 标记快照已回滚
		return tx.Exec("UPDATE repair_snapshot SET rolled_back=1, rolled_at=? WHERE id=?", ts, toInt64(snapRow["id"])).Error
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"rolledBack": true, "snapshotId": toInt64(snapRow["id"]), "actionType": strVal(snapRow["action_type"])}, nil
}

// ---------- 忽略 / 确认（FUNC-24 / FUNC-25）----------

// SetIssueStatus 切换校验问题的忽略/确认状态。
func SetIssueStatus(issueID int64, target string, reason string, actor Actor) (map[string]any, error) {
	row, err := qOne("SELECT * FROM quality_issue WHERE id=? AND flag=1", issueID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, notFoundErr("数据校验问题")
	}
	cur := strVal(row["handle_status"])
	var next string
	switch target {
	case "ignore":
		if cur == "已忽略" {
			return nil, stateErr("该问题已处于忽略状态")
		}
		if cur != "待处理" {
			return nil, stateErr("当前状态为「%s」，仅待处理问题可忽略", cur)
		}
		next = "已忽略"
	case "unignore":
		if cur != "已忽略" {
			return nil, stateErr("仅已忽略的问题可取消忽略")
		}
		next = "待处理"
	case "confirm":
		if cur == "已确认" {
			return nil, stateErr("该问题已处于确认状态")
		}
		if cur != "待处理" {
			return nil, stateErr("当前状态为「%s」，仅待处理问题可确认", cur)
		}
		next = "已确认"
	case "unconfirm":
		if cur != "已确认" {
			return nil, stateErr("仅已确认的问题可取消确认")
		}
		next = "待处理"
	default:
		return nil, bizErr("不支持的状态操作")
	}
	if _, err := qExec("UPDATE quality_issue SET handle_status=?, reason=?, updated_at=? WHERE id=?", next, reason, nowText(), issueID); err != nil {
		return nil, err
	}
	return GetEntity("quality_issue", issueID)
}

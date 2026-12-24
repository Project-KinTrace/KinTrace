package clan

import (
	"gorm.io/gorm"

	"gitcode.com/opic-ontology/opic-techbase/internal/infra"
	"gitcode.com/opic-ontology/opic-techbase/internal/pkg/ontology"
	"gitcode.com/opic-ontology/opic-techbase/internal/service/engine"
	"gitcode.com/opic-ontology/opic-techbase/internal/store"
)

// triggerSync 模型驱动的跨对象联动执行器。
// 读取 M2 注册表 sourceBehavior 的 syncTriggers 声明并依次执行：
//   - flowRef     : 启动 M6 流程实例（PROC-APP-01 等）
//   - ruleRef     : 调 M3 规则求值，满足才执行 behaviorRef（规则介入联动）
//   - behaviorRef : 调用目标行为实现（无条件联动）
// 所有操作在同一事务 tx 内完成（强一致：任一失败整体回滚）。
func triggerSync(sourceBehavior string, params map[string]any, tx *gorm.DB) error {
	return triggerSyncDepth(sourceBehavior, params, tx, 0)
}

func triggerSyncDepth(sourceBehavior string, params map[string]any, tx *gorm.DB, depth int) error {
	if depth > 16 {
		return stateErr("联动链调用层级过深，可能存在循环引用")
	}
	reg := ontology.Load()
	b, ok := reg.Behaviors[sourceBehavior]
	if !ok {
		return nil
	}
	triggers, _ := b["syncTriggers"].([]any)
	for _, t := range triggers {
		tm, _ := t.(map[string]any)
		if tm == nil {
			continue
		}
		// 流程触发
		if flowID := strVal(tm["flowRef"]); flowID != "" {
			if err := startFlowFromTrigger(tx, flowID, sourceBehavior, params); err != nil {
				return err
			}
			continue
		}
		target := strVal(tm["behaviorRef"])
		if target == "" {
			continue
		}
		// 规则介入条件判断
		if ruleRef := strVal(tm["ruleRef"]); ruleRef != "" {
			okRule, err := evalLinkRule(tx, ruleRef, params)
			if err != nil {
				return err
			}
			if !okRule {
				continue
			}
		}
		if err := invokeSyncBehavior(tx, target, params); err != nil {
			return err
		}
		// 链式传播：继续执行目标行为自身在 M2 中声明的 syncTriggers（模型调用图已验证无环）
		if err := triggerSyncDepth(target, params, tx, depth+1); err != nil {
			return err
		}
	}
	return nil
}

// evalLinkRule 为联动链中的规则介入计算输入参数并调用 M3 规则求值。
func evalLinkRule(tx *gorm.DB, ruleRef string, params map[string]any) (bool, error) {
	switch ruleRef {
	case "RULE-PERSON-HAS-DAUGHTER-DETAIL":
		pid := toInt64(params["personId"])
		n, err := store.Count(tx, "SELECT COUNT(*) FROM daughter_detail WHERE person_id=? AND flag=1", pid)
		if err != nil {
			return false, err
		}
		return evalRule(ruleRef, map[string]any{"daughterDetailCount": n}), nil
	}
	// 其他规则：直接以 params 作为输入参数求值
	return evalRule(ruleRef, params), nil
}

// startFlowFromTrigger 由 syncTriggers.flowRef 启动 M6 流程实例。
func startFlowFromTrigger(tx *gorm.DB, flowCode, sourceBehavior string, params map[string]any) error {
	def, err := store.One(tx, "SELECT * FROM flow_definition WHERE code = ? AND status = 1", flowCode)
	if err != nil {
		return err
	}
	if def == nil {
		return bizErr("流程「%s」未发布，无法启动", flowCode)
	}
	actorID := toInt64(params["actorId"])
	businessKey := strVal(params["businessKey"])
	if businessKey == "" {
		businessKey = flowCode
	}
	eng := engine.NewWithInfra(tx, infra.EB(), infra.WF(), infra.SLAHours(), infra.TemporalDriver())
	instanceID, err := eng.Start(toInt64(def["id"]), businessKey, []any{"AGG-IMPORT-001"},
		map[string]any{"batchId": toInt64(params["batchId"]), "batchNo": strVal(params["batchNo"])}, actorID)
	if err != nil {
		return err
	}
	if batchID := toInt64(params["batchId"]); batchID > 0 {
		// 提交后批次进入待审核并绑定流程实例
		if err := tx.Exec("UPDATE import_batch SET instance_id=?, batch_status='待审核', submit_time=?, submit_by=?, updated_at=? WHERE id=?",
			instanceID, nowText(), actorID, nowText(), batchID).Error; err != nil {
			return err
		}
	}
	return nil
}

// invokeSyncBehavior 调用目标联动行为（B-01~B-16 实现分派）。
func invokeSyncBehavior(tx *gorm.DB, behaviorRef string, params map[string]any) error {
	switch behaviorRef {
	// 导入落库链（B-01 入口内部按 B-01→B-02→B-03→B-04 顺序完成整链）
	case "Import_WritePersons":
		return executeImportBatchTx(tx, toInt64(params["batchId"]))
	// 重算子嗣数量（B-05）
	case "Person_RecalcChildren":
		ids := toInt64Slice(params["personIds"])
		if pid := toInt64(params["personId"]); pid > 0 {
			ids = append(ids, pid)
		}
		return recalcChildrenForPersons(tx, ids)
	// 作废关联女儿详情（B-06）
	case "DaughterDetail_ArchiveByPerson":
		pid := toInt64(params["personId"])
		return tx.Exec("UPDATE daughter_detail SET flag=0, updated_at=? WHERE person_id=? AND flag=1", nowText(), pid).Error
	// 清理人员关联事件归属（B-07）
	case "Event_ClearPersonRef":
		pid := toInt64(params["personId"])
		if err := tx.Exec("UPDATE life_event SET person_id=0, updated_at=? WHERE person_id=? AND flag=1", nowText(), pid).Error; err != nil {
			return err
		}
		return tx.Exec("UPDATE life_event SET flag=0, updated_at=? WHERE flag=1 AND person_id=0 AND (family_id IS NULL OR family_id=0)", nowText()).Error
	// 清理家庭关联事件归属（B-08）
	case "Event_ClearFamilyRef":
		fid := toInt64(params["familyId"])
		if err := tx.Exec("UPDATE life_event SET family_id=0, updated_at=? WHERE family_id=? AND flag=1", nowText(), fid).Error; err != nil {
			return err
		}
		return tx.Exec("UPDATE life_event SET flag=0, updated_at=? WHERE flag=1 AND (person_id IS NULL OR person_id=0) AND family_id=0", nowText()).Error
	// 清理分支下人员归属（B-09）
	case "Branch_ClearPersons":
		bid := toInt64(params["branchId"])
		return tx.Exec("UPDATE person SET branch_id=0, updated_at=? WHERE branch_id=? AND flag=1", nowText(), bid).Error
	// 清理人员字辈表关联（B-10）
	case "Person_ClearGenSet":
		setName := strVal(params["setName"])
		return tx.Exec("UPDATE person SET gen_name_rel='', updated_at=? WHERE gen_name_rel=? AND flag=1", nowText(), setName).Error
	// 合并迁移（B-11/B-12）与标记已修复（B-16）——通常由 MergePersons 事务内直接按序调用
	case "Relation_MigrateToMain":
		return migrateRelations(tx, toInt64(params["mainId"]), toInt64(params["subId"]))
	case "FamilyChild_MigrateToMain":
		return migrateFamilyChildren(tx, toInt64(params["mainId"]), toInt64(params["subId"]))
	case "Issue_MarkFixed":
		return markIssuesFixed(tx, toInt64Slice(params["issueIds"]), toInt64Slice(params["personIds"]))
	// 快照恢复（B-13/B-14/B-15）——由 RollbackLastFix 事务内按序调用
	case "Relation_RestoreSnapshot":
		return restoreRelationsFromSnapshot(tx, params["snapshot"].(map[string]any))
	case "Family_RestoreSnapshot":
		return restoreFamiliesFromSnapshot(tx, params["snapshot"].(map[string]any))
	case "Issue_RestoreStatus":
		return restoreIssuesFromSnapshot(tx, params["snapshot"].(map[string]any))
	}
	return nil
}

func toInt64Slice(v any) []int64 {
	out := []int64{}
	switch x := v.(type) {
	case []int64:
		out = append(out, x...)
	case []any:
		for _, it := range x {
			if id := toInt64(it); id > 0 {
				out = append(out, id)
			}
		}
	case []int:
		for _, it := range x {
			out = append(out, int64(it))
		}
	}
	return out
}

// recalcChildrenForPersons 按有效亲子关系重算子嗣数量（B-05）。
// 统计口径：该人员作为父母方（父子/父女/母子/母女关系的 person1）的子方（person2）去重人数。
func recalcChildrenForPersons(tx *gorm.DB, personIDs []int64) error {
	seen := map[int64]bool{}
	for _, pid := range personIDs {
		if pid <= 0 || seen[pid] {
			continue
		}
		seen[pid] = true
		rows, err := store.List(tx, `SELECT COUNT(DISTINCT person2_id) AS cnt FROM kinship
			WHERE flag=1 AND person1_id=? AND relation_type IN ('父子','父女','母子','母女')`, pid)
		if err != nil {
			return err
		}
		cnt := int64(0)
		if len(rows) > 0 {
			cnt = toInt64(rows[0]["cnt"])
		}
		if err := tx.Exec("UPDATE person SET children_count=?, updated_at=? WHERE id=?", cnt, nowText(), pid).Error; err != nil {
			return err
		}
	}
	return nil
}

// markIssuesFixed 将校验问题标记为已修复（B-16）。
func markIssuesFixed(tx *gorm.DB, issueIDs []int64, personIDs []int64) error {
	ts := nowText()
	if len(issueIDs) > 0 {
		for _, iid := range issueIDs {
			if err := tx.Exec("UPDATE quality_issue SET handle_status='已修复', updated_at=? WHERE id=? AND flag=1", ts, iid).Error; err != nil {
				return err
			}
		}
		return nil
	}
	if len(personIDs) > 0 {
		for _, pid := range personIDs {
			// person_ids_json 为数组文本，使用精确边界匹配避免 1 匹配 11
			like := "%," + itoa(pid) + ",%"
			if err := tx.Exec(`UPDATE quality_issue SET handle_status='已修复', updated_at=?
				WHERE flag=1 AND handle_status IN ('待处理','已确认')
				AND (REPLACE(person_ids_json,' ','') LIKE ? OR REPLACE(person_ids_json,' ','') = ?)`,
				ts, like, "["+itoa(pid)+"]").Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

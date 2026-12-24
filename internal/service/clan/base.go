// Package clan —— 脉迹 KinTrace（宗族世系管理）业务服务层。
//
// 设计原则（本体驱动）：
//   - 字段元数据（属性名/类型/必填/枚举/refRules/invariants）全部从 M1 YAML 注册表（ontology.Load）读取；
//   - 跨对象联动（syncTriggers）与流程触发从 M2/M6 注册表读取后由执行器统一调度；
//   - 跨对象规则（M3 RULE）表达式由 internal/pkg/expr 求值；
//   - 本包不 import internal/service（避免循环依赖），仅依赖 store/engine/infra/ontology/errcode。
package clan

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"gitcode.com/opic-ontology/opic-techbase/internal/pkg/ontology"
	"gitcode.com/opic-ontology/opic-techbase/internal/store"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
	"gitcode.com/opic-ontology/opic-techbase/internal/pkg/expr"
)

// Actor 当前操作人（由 API 层从登录态注入，避免依赖 service.UserInfo）。
type Actor struct {
	ID       int64
	Username string
}

// Page 分页结果。
type Page struct {
	List  any   `json:"list"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
}

// ---------- 错误 ----------

func bizErr(format string, args ...any) error {
	return errcode.Fail(errcode.ErrParam, format, args...)
}

func stateErr(format string, args ...any) error {
	return errcode.Fail(errcode.ErrState, format, args...)
}

func notFoundErr(name string) error {
	return errcode.Fail(errcode.ErrNotFound, "%s不存在", name)
}

// ---------- 命名转换（与底座 toSnake 口径一致）----------

func toSnake(name string) string {
	var out []byte
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				out = append(out, '_')
			}
			out = append(out, c+('a'-'A'))
		} else {
			out = append(out, c)
		}
	}
	return string(out)
}

func toCamel(s string) string {
	parts := strings.Split(s, "_")
	var b strings.Builder
	for i, p := range parts {
		if p == "" {
			continue
		}
		if i == 0 {
			b.WriteString(strings.ToLower(p[:1]) + p[1:])
		} else {
			b.WriteString(strings.ToUpper(p[:1]) + p[1:])
		}
	}
	return b.String()
}

// ---------- 值转换 ----------

func toInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case int32:
		return int64(x)
	case float64:
		return int64(x)
	case float32:
		return int64(x)
	case json.Number:
		n, _ := x.Int64()
		return n
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		return n
	case bool:
		if x {
			return 1
		}
		return 0
	}
	return 0
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int64:
		return float64(x)
	case int:
		return float64(x)
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f
	}
	return 0
}

func strVal(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	case time.Time:
		return x.Format("2006-01-02 15:04:05")
	default:
		return fmt.Sprintf("%v", v)
	}
}

func boolVal(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case int64:
		return x != 0
	case int:
		return x != 0
	case float64:
		return x != 0
	case string:
		s := strings.ToLower(strings.TrimSpace(x))
		return s == "true" || s == "1" || s == "是"
	}
	return false
}

func nowText() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(b)
}

// ---------- 数据库辅助 ----------

func db() *gorm.DB { return store.DB }

func qList(sqlText string, args ...any) ([]map[string]any, error) {
	rows, err := store.List(db(), sqlText, args...)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []map[string]any{}
	}
	return rows, nil
}

func qOne(sqlText string, args ...any) (map[string]any, error) {
	return store.One(db(), sqlText, args...)
}

func qCount(sqlText string, args ...any) (int64, error) {
	return store.Count(db(), sqlText, args...)
}

func qExec(sqlText string, args ...any) (int64, error) {
	return store.Exec(db(), sqlText, args...)
}

// txRun 事务包装。
func txRun(fn func(tx *gorm.DB) error) error {
	return db().Transaction(fn)
}

// ---------- M1 注册表元数据访问 ----------

// AttrMeta M1 属性元数据（从 YAML 注册表读取）。
type AttrMeta struct {
	Name       string // camelCase 属性名
	Label      string
	Type       string // String / Integer / Boolean / Date / DateTime / Enum / DictionaryRef / AggregateRootRef
	Required   bool
	Unique     bool
	EnumValues []string
	TargetAgg  string // AggregateRootRef 目标聚合 ID
	RefRules   []RefRuleMeta
}

type RefRuleMeta struct {
	Name             string
	Description      string
	Expression       string
	ViolationMessage string
	EnforcedAt       string
}

type InvMeta struct {
	Name             string
	Expression       string
	ViolationMessage string
	EnforcedAt       string
}

type EntityMeta struct {
	AggID     string
	Name      string
	Alias     string
	Table     string
	Attrs     []AttrMeta
	Invariants []InvMeta
	Subs      []SubMeta
}

type SubMeta struct {
	EntID   string
	Name    string
	Alias   string
	Table   string
	FK      string // 指向主表的外键列
	Attrs   []AttrMeta
	LocalID string
}

// 聚合业务键 → M1 聚合 ID 与从表外键配置。
var aggKeys = map[string]struct {
	AggID string
	SubFK map[string]string // 从表 alias -> 外键列
}{
	"person":         {AggID: "AGG-PERSON-001"},
	"kinship":        {AggID: "AGG-KINSHIP-001"},
	"family":         {AggID: "AGG-FAMILY-001", SubFK: map[string]string{"FamilyChild": "family_id"}},
	"branch":         {AggID: "AGG-BRANCH-001"},
	"gen_name_set":   {AggID: "AGG-GENSET-001", SubFK: map[string]string{"GenName": "set_id"}},
	"daughter_detail": {AggID: "AGG-DAUGHTER-001"},
	"life_event":     {AggID: "AGG-EVENT-001"},
	"import_batch":   {AggID: "AGG-IMPORT-001", SubFK: map[string]string{"ImportLine": "batch_id"}},
	"quality_issue":  {AggID: "AGG-ISSUE-001"},
	"replace_entry":  {AggID: "AGG-REPLACE-001"},
	"project_meta":   {AggID: "AGG-PROJECT-001"},
}

// Entity 取聚合元数据（来自 M1 注册表）。
func Entity(key string) *EntityMeta {
	cfg, ok := aggKeys[key]
	if !ok {
		return nil
	}
	reg := ontology.Load()
	agg, ok := reg.Aggregates[cfg.AggID]
	if !ok {
		return nil
	}
	em := &EntityMeta{AggID: cfg.AggID}
	em.Name, _ = agg["name"].(string)
	em.Alias, _ = agg["alias"].(string)
	em.Table = toSnake(em.Alias)
	em.Attrs = parseAttrs(agg["attributes"])
	if invs, ok := agg["invariants"].([]any); ok {
		for _, iv := range invs {
			im, _ := iv.(map[string]any)
			if im == nil {
				continue
			}
			em.Invariants = append(em.Invariants, InvMeta{
				Name: strVal(im["name"]), Expression: strVal(im["expression"]),
				ViolationMessage: strVal(im["violationMessage"]), EnforcedAt: strVal(im["enforcedAt"]),
			})
		}
	}
	if ents, ok := agg["entities"].([]any); ok {
		for _, ev := range ents {
			em2, _ := ev.(map[string]any)
			if em2 == nil {
				continue
			}
			alias := strVal(em2["alias"])
			sub := SubMeta{
				EntID: strVal(em2["id"]), Name: strVal(em2["name"]), Alias: alias,
				Table: toSnake(alias), LocalID: strVal(em2["localId"]),
				Attrs: parseAttrs(em2["attributes"]),
			}
			sub.FK = cfg.SubFK[alias]
			em.Subs = append(em.Subs, sub)
		}
	}
	return em
}

func parseAttrs(v any) []AttrMeta {
	list, _ := v.([]any)
	out := make([]AttrMeta, 0, len(list))
	for _, item := range list {
		am, _ := item.(map[string]any)
		if am == nil {
			continue
		}
		meta := AttrMeta{
			Name: strVal(am["name"]), Label: strVal(am["label"]), Type: strVal(am["type"]),
			Required: boolVal(am["required"]), Unique: boolVal(am["unique"]), TargetAgg: strVal(am["targetAggregate"]),
		}
		if evs, ok := am["enumValues"].([]any); ok {
			for _, e := range evs {
				meta.EnumValues = append(meta.EnumValues, strVal(e))
			}
		}
		if rrs, ok := am["refRules"].([]any); ok {
			for _, rr := range rrs {
				rm, _ := rr.(map[string]any)
				if rm == nil {
					continue
				}
				meta.RefRules = append(meta.RefRules, RefRuleMeta{
					Name: strVal(rm["name"]), Description: strVal(rm["description"]),
					Expression: strVal(rm["expression"]), ViolationMessage: strVal(rm["violationMessage"]),
					EnforcedAt: strVal(rm["enforcedAt"]),
				})
			}
		}
		out = append(out, meta)
	}
	return out
}

// ---------- 模型驱动校验（REF / INV）----------

// validateRefAndInv 按 M1 注册表的 refRules 与 invariants 校验属性值。
// values 为 camelCase 属性名 → 值（已按类型转换）。
func validateRefAndInv(em *EntityMeta, values map[string]any) error {
	// 属性级 refRules
	for _, a := range em.Attrs {
		val, exists := values[a.Name]
		if !exists {
			continue
		}
		for _, rr := range a.RefRules {
			if rr.Expression == "" {
				continue
			}
			ok := expr.EvalBool(rr.Expression, map[string]any{"value": val})
			if !ok {
				msg := rr.ViolationMessage
				if msg == "" {
					msg = fmt.Sprintf("%s不合法", a.Label)
				}
				return bizErr("%s", msg)
			}
		}
	}
	// 对象级 invariants（表达式直接使用属性名变量）
	if len(em.Invariants) > 0 {
		for _, inv := range em.Invariants {
			if inv.Expression == "" {
				continue
			}
			if !expr.EvalBool(inv.Expression, values) {
				msg := inv.ViolationMessage
				if msg == "" {
					msg = inv.Name
				}
				return bizErr("%s", msg)
			}
		}
	}
	return nil
}

// evalRule 求值 M3 规则（从注册表读取 expression）。
func evalRule(ruleID string, params map[string]any) bool {
	reg := ontology.Load()
	rule, ok := reg.Rules[ruleID]
	if !ok {
		return false
	}
	exprText := strVal(rule["expression"])
	if exprText == "" {
		return false
	}
	return expr.EvalBool(strings.TrimSpace(exprText), params)
}

// sortKeys 取 map 排序键（确定性输出）。
func sortKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// emptyToNil 把 0 当作外键空值处理。
func nilIfZero(id int64) any {
	if id <= 0 {
		return nil
	}
	return id
}

// camelRow 把数据库行（snake_case 列）转换为前端使用的 camelCase 键（保留原键同时追加 camel 键，稳妥兼容）。
func camelRow(row map[string]any) map[string]any {
	out := make(map[string]any, len(row)*2)
	for k, v := range row {
		out[k] = v
		out[toCamel(k)] = v
	}
	return out
}

func camelRows(rows []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, camelRow(r))
	}
	return out
}

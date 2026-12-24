// Package clan —— 关联人员姓名解析。
// 关系/家庭/女儿/事件/分支等实体仅存储 person.id 外键；查询时批量解析为「姓名」，
// 重名者附世代与唯一ID尾号消歧，避免前端回退显示 #2736 这类无意义内部主键。
// 关联键始终为 person.id（BIGINT 代理主键），姓名仅用于展示。
package clan

import "strconv"

type personBrief struct {
	Name       string
	Generation int64
	UniqueCode string
}

// personRefs 实体 key → {personId字段(camel): 展示姓名字段(camel)}。
var personRefs = map[string]map[string]string{
	"kinship": {
		"person1Id":      "person1Name",
		"person2Id":      "person2Name",
		"belongFatherId": "belongFatherName",
	},
	"family": {
		"husbandId": "husbandName",
		"wifeId":    "wifeName",
	},
	"daughter_detail": {
		"personId": "personName",
	},
	"life_event": {
		"personId": "personName",
	},
	"branch": {
		"startPersonId": "startPersonName",
	},
}

// subPersonRefs 从表实体 key → {personId字段: 展示姓名字段}。
var subPersonRefs = map[string]map[string]string{
	"family_child": {"childId": "childName"},
}

// personNameResolver 一次性加载在册人员姓名并建立重名消歧映射。
type personNameResolver struct {
	byID      map[int64]personBrief
	nameCount map[string]int
	genCount  map[string]int // name + "|" + generation 的重名计数
}

func newPersonNameResolver() (*personNameResolver, error) {
	r := &personNameResolver{
		byID:      map[int64]personBrief{},
		nameCount: map[string]int{},
		genCount:  map[string]int{},
	}
	rows, err := qList("SELECT id, name, generation, unique_code FROM person WHERE flag = 1")
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		id := toInt64(row["id"])
		b := personBrief{
			Name:       strVal(row["name"]),
			Generation: toInt64(row["generation"]),
			UniqueCode: strVal(row["unique_code"]),
		}
		r.byID[id] = b
		r.nameCount[b.Name]++
		r.genCount[b.Name+"|"+int64Str(b.Generation)]++
	}
	return r, nil
}

func int64Str(n int64) string {
	return strconv.FormatInt(n, 10)
}

func (r *personNameResolver) display(id int64) string {
	if id <= 0 {
		return ""
	}
	b, ok := r.byID[id]
	if !ok || b.Name == "" {
		return ""
	}
	// 唯一姓名直接显示；同名按世代消歧；同世代仍同名则附唯一ID尾号
	if r.nameCount[b.Name] <= 1 {
		return b.Name
	}
	label := b.Name + "（" + int64Str(b.Generation) + "世"
	if r.genCount[b.Name+"|"+int64Str(b.Generation)] > 1 && len(b.UniqueCode) >= 4 {
		label += "·" + b.UniqueCode[len(b.UniqueCode)-4:]
	}
	return label + "）"
}

// annotateNames 按映射给行注入展示姓名（保留原外键字段不变）。
func (r *personNameResolver) annotate(rows []map[string]any, refs map[string]string) {
	if len(refs) == 0 {
		return
	}
	for _, row := range rows {
		for idField, nameField := range refs {
			id := toInt64(row[idField])
			row[nameField] = r.display(id)
		}
	}
}

// attachPersonNames 为查询结果及其从表附加关联人员姓名。
func attachPersonNames(key string, rows []map[string]any) error {
	refs := personRefs[key]
	// 从表按所属主实体映射（如 family → familyChild）
	subKey := map[string]string{"family": "family_child"}[key]
	subRefs := subPersonRefs[subKey]
	if len(refs) == 0 && len(subRefs) == 0 {
		return nil
	}
	resolver, err := newPersonNameResolver()
	if err != nil {
		return err
	}
	resolver.annotate(rows, refs)
	if len(subRefs) > 0 {
		arrField := map[string]string{"family": "familyChild"}[key]
		for _, row := range rows {
			if arr, ok := row[arrField].([]map[string]any); ok {
				resolver.annotate(arr, subRefs)
			}
		}
	}
	return nil
}

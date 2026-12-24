package clan

import (
	"fmt"
	"strings"
)

// ---------- 人物卡片统一数据契约（PDF 成谱与网站详情共用）----------

// personRef 卡片中的关联人物：姓名 + 唯一ID后6位（如 文椿（690077））。
type personRef struct {
	Name      string `json:"name"`
	ShortCode string `json:"shortCode"`
	Code      string `json:"code"`
	ID        int64  `json:"id"`
}

func (r personRef) label() string {
	if r.Name == "" {
		return ""
	}
	if r.ShortCode != "" {
		return fmt.Sprintf("%s（%s）", r.Name, r.ShortCode)
	}
	return r.Name
}

// shortCode 取唯一ID后6位，与参考人物卡口径一致。
func shortCode(code string) string {
	code = strings.TrimSpace(code)
	if len(code) <= 6 {
		return code
	}
	return code[len(code)-6:]
}

// PersonCard 人物卡片完整数据模型。
type PersonCard struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Gender          string     `json:"gender"`
	Generation      int64      `json:"generation"`
	GenLabel        string     `json:"genLabel"` // 二十世
	PType           string     `json:"personType"`
	RankLabel       string     `json:"rankLabel"` // 长女
	Code            string     `json:"code"`      // 360702032002690017
	IsAlive         string     `json:"isAlive"`
	BirthDate       string     `json:"birthDate"`
	DeathDate       string     `json:"deathDate"`
	Zi              string     `json:"zi"`
	Hao             string     `json:"hao"`
	GenNameRel      string     `json:"genNameRel"`
	Father          personRef  `json:"father"`
	Grandfather     personRef  `json:"grandfather"`
	Mother          personRef  `json:"mother"`
	Spouses         []personRef `json:"spouses"`
	Children        []personRef `json:"children"`
	Biography       string     `json:"biography"` // 事迹简介 / 生平
	Remark          string     `json:"remark"`    // 备注
	DataSource      string     `json:"dataSource"` // 资料来源
	OriginRecordID  string     `json:"originRecordId"`
	BranchName      string     `json:"branchName"`
	PhotoPath       string     `json:"photoPath"`
	Reliability     string     `json:"reliability"`
	ChildrenCount   int64      `json:"childrenCount"`
	DescendantCount int64      `json:"descendantCount"`
}

// cardIndex 载入在册人员，建立 unique_code -> personRef 索引，供关联人物解析。
func cardIndex() (map[string]personRef, map[int64]personRef, error) {
	rows, err := qList("SELECT id, name, unique_code FROM person WHERE flag=1")
	if err != nil {
		return nil, nil, err
	}
	byCode := map[string]personRef{}
	byID := map[int64]personRef{}
	for _, r := range rows {
		ref := personRef{
			Name:      strVal(r["name"]),
			Code:      strVal(r["unique_code"]),
			ShortCode: shortCode(strVal(r["unique_code"])),
			ID:        toInt64(r["id"]),
		}
		if ref.Code != "" {
			byCode[ref.Code] = ref
		}
		byID[ref.ID] = ref
	}
	return byCode, byID, nil
}

// resolveRef 先按唯一ID精确解析，再按姓名兜底（仅当唯一ID缺失时）。
func resolveRef(code, fallbackName string, byCode map[string]personRef, byID map[int64]personRef) personRef {
	code = strings.TrimSpace(code)
	if code != "" {
		if ref, ok := byCode[code]; ok {
			return ref
		}
		var pid int64
		if n, _ := fmt.Sscanf(code, "%d", &pid); n == 1 {
			if ref, ok := byID[pid]; ok {
				return ref
			}
		}
		return personRef{Name: fallbackName, Code: code, ShortCode: shortCode(code)}
	}
	return personRef{Name: fallbackName}
}

func parseCodes(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == '；' || r == ',' || r == '，' || r == '|' })
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// BuildPersonCard 依据 person.id 生成人物卡片完整数据（PDF 与网站共用）。
func BuildPersonCard(id int64) (*PersonCard, error) {
	row, err := qOne("SELECT * FROM person WHERE id=? AND flag=1", id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, stateErr("未找到该在册人员")
	}
	byCode, byID, err := cardIndex()
	if err != nil {
		return nil, err
	}
	card := buildPersonCardFromRow(row, byCode, byID)
	return card, nil
}

func buildPersonCardFromRow(row map[string]any, byCode map[string]personRef, byID map[int64]personRef) *PersonCard {
	c := &PersonCard{
		ID:              toInt64(row["id"]),
		Name:            strVal(row["name"]),
		Gender:          strVal(row["gender"]),
		Generation:      toInt64(row["generation"]),
		GenLabel:        strVal(row["generation_label"]),
		PType:           strVal(row["person_type"]),
		RankLabel:       strVal(row["rank_label"]),
		Code:            strVal(row["unique_code"]),
		IsAlive:         strVal(row["is_alive"]),
		BirthDate:       strVal(row["birth_date"]),
		DeathDate:       strVal(row["death_date"]),
		Zi:              strVal(row["zi"]),
		Hao:             strVal(row["hao"]),
		GenNameRel:      strVal(row["gen_name_rel"]),
		Biography:       strVal(row["biography"]),
		Remark:          strVal(row["remark"]),
		DataSource:      strVal(row["data_source"]),
		OriginRecordID:  strVal(row["origin_record_id"]),
		PhotoPath:       strVal(row["photo_path"]),
		Reliability:     strVal(row["reliability"]),
		ChildrenCount:   toInt64(row["children_count"]),
		DescendantCount: toInt64(row["descendant_count"]),
	}
	if c.GenLabel == "" && c.Generation > 0 {
		c.GenLabel = cnGeneration(c.Generation) + "世"
	}
	c.Father = resolveRef(strVal(row["father_code"]), "", byCode, byID)
	c.Grandfather = resolveRef(strVal(row["grandfather_code"]), "", byCode, byID)
	c.Mother = resolveRef(strVal(row["mother_code"]), "", byCode, byID)
	for _, code := range parseCodes(strVal(row["spouse_code"])) {
		if ref := resolveRef(code, "", byCode, byID); ref.Name != "" {
			c.Spouses = append(c.Spouses, ref)
		}
	}
	for _, code := range parseCodes(strVal(row["child_codes"])) {
		if ref := resolveRef(code, "", byCode, byID); ref.Name != "" {
			c.Children = append(c.Children, ref)
		}
	}
	// 分支名称
	if bid := toInt64(row["branch_id"]); bid > 0 {
		if b, _ := qOne("SELECT branch_name FROM branch WHERE id=?", bid); b != nil {
			c.BranchName = strVal(b["branch_name"])
		}
	}
	// 关联姓名兜底：若唯一ID未命中，尝试 kinship 关系
	if c.Father.Name == "" || c.Mother.Name == "" || len(c.Children) == 0 {
		rels, _ := qList("SELECT relation_type, person1_id, person2_id FROM kinship WHERE flag=1 AND (person1_id=? OR person2_id=?)", c.ID, c.ID)
		for _, r := range rels {
			rt := strVal(r["relation_type"])
			p1, p2 := toInt64(r["person1_id"]), toInt64(r["person2_id"])
			other := p2
			if p1 == c.ID {
				other = p2
			} else {
				other = p1
			}
			ref, ok := byID[other]
			if !ok {
				continue
			}
			switch rt {
			case "父子", "父女":
				if p2 == c.ID && c.Father.Name == "" {
					c.Father = ref
				}
				if p1 == c.ID {
					c.Children = appendUniqueRef(c.Children, ref)
				}
			case "母子", "母女":
				if p2 == c.ID && c.Mother.Name == "" {
					c.Mother = ref
				}
				if p1 == c.ID {
					c.Children = appendUniqueRef(c.Children, ref)
				}
			case "配偶":
				c.Spouses = appendUniqueRef(c.Spouses, ref)
			}
		}
	}
	return c
}

func appendUniqueRef(list []personRef, ref personRef) []personRef {
	for _, x := range list {
		if x.ID == ref.ID || x.Code == ref.Code {
			return list
		}
	}
	return append(list, ref)
}

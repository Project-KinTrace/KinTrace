package clan

import (
	"fmt"
	"sort"
	"strings"
)

// ---------- REP-01 族谱成员综合查询（Q-01）----------

func ReportPersonQuery(p map[string]string, page, size int) (*Page, error) {
	where := []string{"p.flag = 1", "p.archive_status = '正常'"}
	args := []any{}
	if s := strings.TrimSpace(p["archiveStatus"]); s != "" {
		if s == "全部" || s == "all" {
			where = where[:1]
		} else {
			where = where[:1]
			where = append(where, "p.archive_status = ?")
			args = append(args, s)
		}
	}
	if kw := strings.TrimSpace(p["name"]); kw != "" {
		where = append(where, "p.name LIKE ?")
		args = append(args, "%"+kw+"%")
	}
	if v := strings.TrimSpace(p["gender"]); v != "" {
		where = append(where, "p.gender = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(p["personType"]); v != "" {
		where = append(where, "p.person_type = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(p["branchId"]); v != "" {
		where = append(where, "p.branch_id = ?")
		args = append(args, toInt64(v))
	}
	if v := strings.TrimSpace(p["generationFrom"]); v != "" {
		where = append(where, "p.generation >= ?")
		args = append(args, toInt64(v))
	}
	if v := strings.TrimSpace(p["generationTo"]); v != "" {
		where = append(where, "p.generation <= ?")
		args = append(args, toInt64(v))
	}
	if v := strings.TrimSpace(p["isAlive"]); v != "" {
		where = append(where, "p.is_alive = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(p["showInMain"]); v == "true" || v == "1" || v == "是" {
		where = append(where, "p.show_in_main = TRUE")
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")
	total, err := qCount(`SELECT COUNT(*) FROM person p`+whereSQL, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(`SELECT p.id, p.name, p.gender, p.generation, p.person_type, COALESCE(b.branch_name,'') AS branch_name,
		p.gen_name_rel, p.rank, p.is_alive, p.birth_date, p.death_date, p.adoption_type, p.archive_status
		FROM person p LEFT JOIN branch b ON b.id = p.branch_id AND b.flag = 1`+whereSQL+
		` ORDER BY p.generation ASC, p.rank ASC, p.sort_order ASC, p.id ASC LIMIT ? OFFSET ?`,
		append(args, size, (page-1)*size)...)
	if err != nil {
		return nil, err
	}
	return &Page{List: camelRows(rows), Total: total, Page: page, Size: size}, nil
}

// ---------- REP-02 世代人口分布统计表（Q-02）----------

func ReportGenStats(p map[string]string) ([]map[string]any, error) {
	where := []string{"flag = 1", "archive_status = '正常'"}
	args := []any{}
	if v := strings.TrimSpace(p["branchId"]); v != "" {
		where = append(where, "branch_id = ?")
		args = append(args, toInt64(v))
	}
	if v := strings.TrimSpace(p["showInMain"]); v == "true" || v == "1" || v == "是" {
		where = append(where, "show_in_main = TRUE")
	}
	rows, err := qList(`SELECT generation,
		SUM(CASE WHEN gender='男' THEN 1 ELSE 0 END) AS male_count,
		SUM(CASE WHEN gender='女' THEN 1 ELSE 0 END) AS female_count,
		SUM(CASE WHEN gender NOT IN ('男','女') THEN 1 ELSE 0 END) AS unknown_gender_count,
		COUNT(*) AS total_count,
		SUM(CASE WHEN is_alive='是' THEN 1 ELSE 0 END) AS alive_count,
		SUM(CASE WHEN is_alive='否' THEN 1 ELSE 0 END) AS dead_count
		FROM person WHERE `+strings.Join(where, " AND ")+` GROUP BY generation ORDER BY generation ASC`, args...)
	if err != nil {
		return nil, err
	}
	return camelRows(rows), nil
}

// ---------- REP-03 分支人口汇总报表（Q-03）----------

func ReportBranchStats(p map[string]string, page, size int) (*Page, error) {
	where := []string{"b.flag = 1"}
	args := []any{}
	if kw := strings.TrimSpace(p["branchName"]); kw != "" {
		where = append(where, "b.branch_name LIKE ?")
		args = append(args, "%"+kw+"%")
	}
	if v := strings.TrimSpace(p["parentBranchId"]); v != "" {
		where = append(where, "b.parent_branch_id = ?")
		args = append(args, toInt64(v))
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")
	total, err := qCount("SELECT COUNT(*) FROM branch b"+whereSQL, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(`SELECT b.id, b.branch_name, COALESCE(pb.branch_name,'') AS parent_branch_name, b.branch_type, b.generation_offset,
		COALESCE(sp.name,'') AS start_person_name,
		COUNT(p.id) AS total_count,
		COALESCE(SUM(CASE WHEN p.gender='男' THEN 1 ELSE 0 END),0) AS male_count,
		COALESCE(SUM(CASE WHEN p.gender='女' THEN 1 ELSE 0 END),0) AS female_count,
		COALESCE(SUM(CASE WHEN p.is_alive='是' THEN 1 ELSE 0 END),0) AS alive_count,
		COALESCE(SUM(CASE WHEN p.is_alive='否' THEN 1 ELSE 0 END),0) AS dead_count,
		COALESCE(MIN(p.generation),0) AS min_generation, COALESCE(MAX(p.generation),0) AS max_generation
		FROM branch b
		LEFT JOIN branch pb ON pb.id = b.parent_branch_id AND pb.flag = 1
		LEFT JOIN person sp ON sp.id = b.start_person_id
		LEFT JOIN person p ON p.branch_id = b.id AND p.flag = 1 AND p.archive_status='正常'
		`+whereSQL+` GROUP BY b.id, b.branch_name, pb.branch_name, b.branch_type, b.generation_offset, sp.name
		ORDER BY b.generation_offset ASC, b.branch_name ASC LIMIT ? OFFSET ?`,
		append(args, size, (page-1)*size)...)
	if err != nil {
		return nil, err
	}
	return &Page{List: camelRows(rows), Total: total, Page: page, Size: size}, nil
}

// ---------- REP-04 数据校验问题分布统计表（Q-04）----------

func ReportIssueStats(p map[string]string) ([]map[string]any, error) {
	where := []string{"flag = 1"}
	args := []any{}
	if v := strings.TrimSpace(p["scanBatchNo"]); v != "" {
		where = append(where, "scan_batch_no = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(p["severity"]); v != "" {
		where = append(where, "severity = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(p["category"]); v != "" {
		where = append(where, "category = ?")
		args = append(args, v)
	}
	rows, err := qList(`SELECT check_code, issue_name, severity,
		SUM(CASE WHEN handle_status='待处理' THEN 1 ELSE 0 END) AS pending_count,
		SUM(CASE WHEN handle_status='已忽略' THEN 1 ELSE 0 END) AS ignored_count,
		SUM(CASE WHEN handle_status='已确认' THEN 1 ELSE 0 END) AS confirmed_count,
		SUM(CASE WHEN handle_status='已修复' THEN 1 ELSE 0 END) AS fixed_count,
		COUNT(*) AS total_count
		FROM quality_issue WHERE `+strings.Join(where, " AND ")+`
		GROUP BY check_code, issue_name, severity ORDER BY pending_count DESC, total_count DESC, check_code ASC`, args...)
	if err != nil {
		return nil, err
	}
	return camelRows(rows), nil
}

// ---------- REP-05 族谱人口概况总览（Q-05）----------

func ReportOverview(p map[string]string) (map[string]any, error) {
	where := []string{"flag = 1", "archive_status = '正常'"}
	args := []any{}
	if v := strings.TrimSpace(p["branchId"]); v != "" {
		where = append(where, "branch_id = ?")
		args = append(args, toInt64(v))
	}
	row, err := qOne(`SELECT COUNT(*) AS total_persons,
		COALESCE(SUM(CASE WHEN gender='男' THEN 1 ELSE 0 END),0) AS male_count,
		COALESCE(SUM(CASE WHEN gender='女' THEN 1 ELSE 0 END),0) AS female_count,
		COALESCE(SUM(CASE WHEN is_alive='是' THEN 1 ELSE 0 END),0) AS alive_count,
		COALESCE(SUM(CASE WHEN is_alive='否' THEN 1 ELSE 0 END),0) AS dead_count,
		COUNT(DISTINCT generation) AS generation_count,
		COALESCE(SUM(CASE WHEN person_type='主要男性' THEN 1 ELSE 0 END),0) AS main_male_count,
		COALESCE(SUM(CASE WHEN person_type='主要女性' THEN 1 ELSE 0 END),0) AS main_female_count,
		COALESCE(SUM(CASE WHEN person_type='配偶' THEN 1 ELSE 0 END),0) AS spouse_count,
		COALESCE(SUM(CASE WHEN person_type='未婚女儿' THEN 1 ELSE 0 END),0) AS unmarried_daughter_count,
		COALESCE(SUM(CASE WHEN person_type='出嫁女儿' THEN 1 ELSE 0 END),0) AS married_daughter_count,
		COALESCE(SUM(CASE WHEN person_type='招婿女儿' THEN 1 ELSE 0 END),0) AS uxorilocal_daughter_count
		FROM person WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return nil, err
	}
	branchCount, _ := qCount("SELECT COUNT(*) FROM branch WHERE flag=1")
	gensetCount, _ := qCount("SELECT COUNT(*) FROM gen_name_set WHERE flag=1")
	out := camelRow(row)
	out["branchCount"] = branchCount
	out["gensetCount"] = gensetCount
	out["branch_count"] = branchCount
	out["genset_count"] = gensetCount
	return out, nil
}

// ---------- 跳选框/下拉选择辅助 ----------

// PersonOptions 人员选择列表（供跳选框搜索）。
func PersonOptions(keyword string, limit int) ([]map[string]any, error) {
	if limit <= 0 || limit > 5000 {
		limit = 50
	}
	rows, err := qList(`SELECT id, name, gender, generation, person_type, branch_id, is_alive, unique_code FROM person
		WHERE flag=1 AND archive_status='正常' AND (name LIKE ? OR CAST(id AS TEXT)=? OR unique_code LIKE ?) ORDER BY generation, id LIMIT ?`,
		"%"+keyword+"%", strings.TrimSpace(keyword), "%"+strings.TrimSpace(keyword)+"%", limit)
	if err != nil {
		return nil, err
	}
	return camelRows(rows), nil
}

// ---------- 关系图谱与世系树数据（附加只读可视化页）----------

// RelationGraphData 返回关系图谱节点与边（人员 + 亲属关系）。
func RelationGraphData(limit int) (map[string]any, error) {
	if limit <= 0 || limit > 1500 {
		limit = 800
	}
	persons, err := qList(`SELECT id, name, gender, generation, person_type, branch_id, is_alive FROM person
		WHERE flag=1 AND archive_status='正常' ORDER BY generation, id LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	idSet := map[int64]bool{}
	nodes := make([]map[string]any, 0, len(persons))
	for _, p := range persons {
		pid := toInt64(p["id"])
		idSet[pid] = true
		nodes = append(nodes, map[string]any{
			"id": pid, "name": strVal(p["name"]), "gender": strVal(p["gender"]),
			"generation": toInt64(p["generation"]), "personType": strVal(p["person_type"]),
			"isAlive": strVal(p["is_alive"]), "branchId": toInt64(p["branch_id"]),
		})
	}
	rels, err := qList(`SELECT id, relation_type, person1_id, person2_id, relation_subtype FROM kinship WHERE flag=1 ORDER BY id LIMIT ?`, limit*3)
	if err != nil {
		return nil, err
	}
	edges := make([]map[string]any, 0, len(rels))
	for _, r := range rels {
		p1, p2 := toInt64(r["person1_id"]), toInt64(r["person2_id"])
		if !idSet[p1] || !idSet[p2] {
			continue
		}
		edges = append(edges, map[string]any{
			"id": toInt64(r["id"]), "source": p1, "target": p2,
			"relationType": strVal(r["relation_type"]), "relationSubtype": strVal(r["relation_subtype"]),
		})
	}
	return map[string]any{"nodes": nodes, "edges": edges}, nil
}

// LineageTreeData 返回以指定根人员为根的 2D 世系树（按父子/父女关系向下展开，最多 400 节点）。
func LineageTreeData(rootID int64) (map[string]any, error) {
	if rootID <= 0 {
		row, _ := qOne("SELECT id FROM person WHERE flag=1 AND archive_status='正常' ORDER BY generation ASC, id ASC LIMIT 1")
		if row == nil {
			return map[string]any{"rootId": 0, "nodes": []any{}, "edges": []any{}}, nil
		}
		rootID = toInt64(row["id"])
	}
	root, err := qOne("SELECT * FROM person WHERE id=? AND flag=1", rootID)
	if err != nil {
		return nil, err
	}
	if root == nil {
		return nil, notFoundErr("根人员")
	}
	allPersons, err := qList("SELECT id, name, gender, generation, person_type, is_alive FROM person WHERE flag=1 AND archive_status='正常'")
	if err != nil {
		return nil, err
	}
	pMap := map[int64]map[string]any{}
	for _, p := range allPersons {
		pMap[toInt64(p["id"])] = p
	}
	// 父子/父女 关系：person1=父, person2=子
	rels, err := qList("SELECT person1_id, person2_id FROM kinship WHERE flag=1 AND relation_type IN ('父子','父女')")
	if err != nil {
		return nil, err
	}
	children := map[int64][]int64{}
	for _, r := range rels {
		children[toInt64(r["person1_id"])] = append(children[toInt64(r["person1_id"])], toInt64(r["person2_id"]))
	}
	// BFS 展开（深度最多 6 层，节点最多 400）
	type item struct {
		id    int64
		depth int
	}
	nodes := []map[string]any{}
	edges := []map[string]any{}
	visited := map[int64]bool{}
	queue := []item{{rootID, 0}}
	visited[rootID] = true
	for len(queue) > 0 && len(nodes) < 400 {
		cur := queue[0]
		queue = queue[1:]
		p := pMap[cur.id]
		if p == nil {
			continue
		}
		nodes = append(nodes, map[string]any{
			"id": cur.id, "name": strVal(p["name"]), "gender": strVal(p["gender"]),
			"generation": toInt64(p["generation"]), "personType": strVal(p["person_type"]),
			"isAlive": strVal(p["is_alive"]), "depth": cur.depth,
		})
		if cur.depth >= 6 {
			continue
		}
		kids := append([]int64{}, children[cur.id]...)
		sort.Slice(kids, func(i, j int) bool { return kids[i] < kids[j] })
		for _, kid := range kids {
			if visited[kid] || pMap[kid] == nil {
				continue
			}
			visited[kid] = true
			edges = append(edges, map[string]any{"source": cur.id, "target": kid})
			queue = append(queue, item{kid, cur.depth + 1})
		}
	}
	return map[string]any{"rootId": rootID, "rootName": strVal(root["name"]), "nodes": nodes, "edges": edges}, nil
}

// ---------- 五服与九族计算（FUNC-31）----------

type kPerson struct {
	ID         int64
	Name       string
	Gender     string
	Generation int64
}

// KinshipCalculate 以基准人为中心计算九族表与五服表。
func KinshipCalculate(baseID int64, includeMaternal bool) (map[string]any, error) {
	base, err := qOne("SELECT * FROM person WHERE id=? AND flag=1", baseID)
	if err != nil {
		return nil, err
	}
	if base == nil {
		return nil, notFoundErr("基准人员")
	}
	all, err := qList("SELECT id, name, gender, generation FROM person WHERE flag=1 AND archive_status='正常'")
	if err != nil {
		return nil, err
	}
	pm := map[int64]kPerson{}
	for _, p := range all {
		pm[toInt64(p["id"])] = kPerson{ID: toInt64(p["id"]), Name: strVal(p["name"]), Gender: strVal(p["gender"]), Generation: toInt64(p["generation"])}
	}
	rels, err := qList("SELECT relation_type, person1_id, person2_id FROM kinship WHERE flag=1")
	if err != nil {
		return nil, err
	}
	fatherOf := map[int64]int64{}
	motherOf := map[int64]int64{}
	childrenOf := map[int64][]int64{}
	for _, r := range rels {
		rt := strVal(r["relation_type"])
		p1, p2 := toInt64(r["person1_id"]), toInt64(r["person2_id"])
		switch rt {
		case "父子", "父女":
			fatherOf[p2] = p1
			childrenOf[p1] = appendUnique(childrenOf[p1], p2)
		case "母子", "母女":
			motherOf[p2] = p1
			childrenOf[p1] = appendUnique(childrenOf[p1], p2)
		}
	}
	// 同父的兄弟（用于平辈）
	siblingsOf := func(pid int64) []int64 {
		out := []int64{}
		fid := fatherOf[pid]
		if fid > 0 {
			for _, c := range childrenOf[fid] {
				if c != pid {
					out = append(out, c)
				}
			}
		}
		return out
	}
	ancestor := func(start int64, steps int) int64 {
		cur := start
		for i := 0; i < steps; i++ {
			next := fatherOf[cur]
			if next == 0 {
				return 0
			}
			cur = next
		}
		return cur
	}
	jiuzu := []map[string]any{}
	paths := []string{}
	addRow := func(rel, title string, pid int64, path string) {
		row := map[string]any{"relation": rel, "title": title, "personId": pid, "name": "未记录", "generation": int64(0), "path": path}
		if pid > 0 {
			if kp, ok := pm[pid]; ok {
				row["name"] = kp.Name
				row["generation"] = kp.Generation
			}
		}
		jiuzu = append(jiuzu, row)
	}

	// 向上四代（父系）
	f1 := fatherOf[baseID]
	f2 := ancestor(baseID, 2)
	f3 := ancestor(baseID, 3)
	f4 := ancestor(baseID, 4)
	addRow("父", "父亲", f1, "基准人 → 父")
	addRow("祖父", "祖父", f2, "基准人 → 父 → 祖父")
	addRow("曾祖父", "曾祖父", f3, "基准人 → 父 → 祖父 → 曾祖父")
	addRow("高祖父", "高祖父", f4, "基准人 → 父 → 祖父 → 曾祖父 → 高祖父")

	// 母系路径（可选）
	m1 := motherOf[baseID]
	if includeMaternal {
		addRow("母", "母亲", m1, "基准人 → 母")
		if m1 > 0 {
			mf := fatherOf[m1] // 外祖父
			addRow("外祖父", "外祖父", mf, "基准人 → 母 → 外祖父")
			mff := int64(0)
			if mf > 0 {
				mff = fatherOf[mf]
			}
			addRow("外曾祖父", "外曾祖父", mff, "基准人 → 母 → 外祖父 → 外曾祖父")
			mfff := int64(0)
			if mff > 0 {
				mfff = fatherOf[mff]
			}
			addRow("外高祖父", "外高祖父", mfff, "基准人 → 母 → 外祖父 → 外曾祖父 → 外高祖父")
			paths = append(paths, fmt.Sprintf("母系路径：基准人 %s → 母 %s", strVal(base["name"]), nameOf(pm, m1)))
		} else {
			paths = append(paths, "母系路径：该人员无母子关系记录")
		}
	}

	// 平辈
	addRow("己身", "己身", baseID, "基准人")
	for _, sib := range siblingsOf(baseID) {
		title := "兄弟"
		if kp, ok := pm[sib]; ok && kp.Gender == "女" {
			title = "姐妹"
		}
		addRow("兄弟", title, sib, "基准人 → 父 → 兄弟/姐妹")
	}
	if f1 > 0 {
		for _, sib := range siblingsOf(f1) {
			for _, cousin := range childrenOf[sib] {
				addRow("堂兄弟", "堂兄弟", cousin, "基准人 → 父 → 伯叔 → 堂兄弟")
			}
		}
	}
	if f2 > 0 {
		for _, sib := range siblingsOf(f2) {
			for _, c := range childrenOf[sib] {
				for _, c2 := range childrenOf[c] {
					addRow("再从兄弟", "再从兄弟", c2, "基准人 → 祖父 → 伯叔祖 → 再从兄弟")
				}
			}
		}
	}

	// 向下四代
	c1 := childrenOf[baseID]
	for _, c := range c1 {
		title := "子"
		if kp, ok := pm[c]; ok && kp.Gender == "女" {
			title = "女"
		}
		addRow("子", title, c, "基准人 → 子/女")
	}
	seenDown := map[int64]bool{}
	for _, c := range c1 {
		seenDown[c] = true
	}
	for _, c := range c1 {
		for _, g := range childrenOf[c] {
			if seenDown[g] {
				continue
			}
			seenDown[g] = true
			addRow("孙", "孙", g, "基准人 → 子 → 孙")
			for _, gg := range childrenOf[g] {
				if seenDown[gg] {
					continue
				}
				seenDown[gg] = true
				addRow("曾孙", "曾孙", gg, "基准人 → 子 → 孙 → 曾孙")
				for _, ggg := range childrenOf[gg] {
					if seenDown[ggg] {
						continue
					}
					seenDown[ggg] = true
					addRow("玄孙", "玄孙", ggg, "基准人 → 子 → 孙 → 曾孙 → 玄孙")
				}
			}
		}
	}

	// 五服表（服等 | 包含称谓 | 实际匹配人员）
	findByTitle := func(titles ...string) []map[string]any {
		out := []map[string]any{}
		for _, t := range titles {
			for _, row := range jiuzu {
				if strVal(row["relation"]) == t && toInt64(row["personId"]) > 0 {
					out = append(out, map[string]any{"title": strVal(row["title"]), "personId": row["personId"], "name": row["name"]})
				}
			}
		}
		return out
	}
	wufu := []map[string]any{
		{"level": "斩衰三年", "titles": "子为父、嫡孙承重为祖父、妻为夫", "matched": findByTitle("父", "祖父")},
		{"level": "齐衰期年", "titles": "父在为母、夫为妻、祖父母、伯叔父母、兄弟、众子、兄弟之子", "matched": findByTitle("母", "祖父", "兄弟", "子", "女")},
		{"level": "齐衰五月", "titles": "曾祖父母", "matched": findByTitle("曾祖父", "曾祖母")},
		{"level": "齐衰三月", "titles": "高祖父母", "matched": findByTitle("高祖父")},
		{"level": "大功九月", "titles": "从父兄弟（堂兄弟）、众孙、已嫁姑姊妹及女", "matched": findByTitle("堂兄弟", "孙")},
		{"level": "小功五月", "titles": "从祖父母（伯叔祖父母）、从祖兄弟（再从兄弟）、外祖父母、母舅", "matched": findByTitle("再从兄弟", "外祖父")},
		{"level": "缌麻三月", "titles": "族曾祖父母、族祖父母、族父母、族兄弟、曾孙、玄孙、外孙、岳父母、女婿、外甥", "matched": findByTitle("曾孙", "玄孙")},
	}

	return map[string]any{
		"basePerson": map[string]any{
			"id": toInt64(base["id"]), "name": strVal(base["name"]),
			"gender": strVal(base["gender"]), "generation": toInt64(base["generation"]),
		},
		"includeMaternal": includeMaternal,
		"jiuzu":           jiuzu,
		"wufu":            wufu,
		"paths":           paths,
	}, nil
}

func appendUnique(list []int64, v int64) []int64 {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

func nameOf(pm map[int64]kPerson, id int64) string {
	if id <= 0 {
		return "未记录"
	}
	if kp, ok := pm[id]; ok {
		return kp.Name
	}
	return "未记录"
}

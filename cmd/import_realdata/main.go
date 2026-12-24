// Command import_realdata —— 将《铺背罗氏四修族谱》校勘 Excel（唯一ID版）导入族谱系统。
// 按唯一ID精确还原父子/母女/配偶/子女关系、家庭、女儿详情、人生事件与导入批次留痕。
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"gitcode.com/opic-ontology/opic-techbase/internal/config"
	"gitcode.com/opic-ontology/opic-techbase/internal/store"
)

type Row map[string]string

func g(r Row, k string) string { return strings.TrimSpace(r[k]) }

func splitIDs(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ';' || r == '；' || r == ',' || r == '，' || r == ' '
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

var cnDigit = map[rune]int{'零': 0, '〇': 0, '一': 1, '二': 2, '两': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9}

// parseGeneration 解析「远祖五十六世」「十九世」「十二」「第廿三世」为整数世次。
func parseGeneration(s string) int {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "远祖")
	s = strings.TrimPrefix(s, "第")
	s = strings.TrimSuffix(s, "世")
	s = strings.TrimSuffix(s, "代")
	s = strings.TrimSpace(s)
	if n, err := strconv.Atoi(s); err == nil && n >= 1 {
		return n
	}
	total, cur, has := 0, 0, false
	for _, r := range s {
		switch r {
		case '十':
			if cur == 0 {
				cur = 1
			}
			total += cur * 10
			cur = 0
			has = true
		case '廿':
			total += 20
			has = true
		case '卅':
			total += 30
			has = true
		default:
			if d, ok := cnDigit[r]; ok {
				cur = d
				has = true
			}
		}
	}
	total += cur
	if !has || total < 1 {
		return 1
	}
	return total
}

var rankMap = map[string]int{
	"长子": 1, "长女": 1, "次子": 2, "次女": 2, "三子": 3, "三女": 3,
	"四子": 4, "四女": 4, "五子": 5, "五女": 5, "六子": 6, "六女": 6, "七子": 7,
}

func personType(r Row) string {
	gender := g(r, "性别")
	marry := g(r, "婚姻类型")
	if gender == "女" {
		switch marry {
		case "出嫁":
			return "出嫁女儿"
		case "招婿":
			return "招婿女儿"
		case "未婚":
			return "未婚女儿"
		}
		if g(r, "配偶ID") != "" {
			return "配偶"
		}
		return "主要女性"
	}
	return "主要男性"
}

func isAlive(s string) string {
	switch s {
	case "在世", "是":
		return "是"
	case "否":
		return "否"
	default:
		return "未知"
	}
}

func marriageType(s string) string {
	switch s {
	case "已婚", "出嫁", "招婿":
		return "已婚"
	case "未婚":
		return "未婚"
	default:
		return "未婚"
	}
}

func adoptionType(s string) string {
	if strings.Contains(s, "过继") {
		return "过继"
	}
	if strings.Contains(s, "领养") {
		return "领养"
	}
	if strings.Contains(s, "兼祧") {
		return "兼祧"
	}
	return "无"
}

func photoPath(s string) string {
	if s == "" {
		return ""
	}
	return "/" + strings.TrimPrefix(s, "/")
}

func main() {
	src := "rea_analysis/realdata.json"
	if len(os.Args) > 1 {
		src = os.Args[1]
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		log.Fatalf("读取 %s 失败: %v", src, err)
	}
	var rows []Row
	if err := json.Unmarshal(raw, &rows); err != nil {
		log.Fatalf("解析 JSON 失败: %v", err)
	}
	fmt.Printf("载入真实数据 %d 行\n", len(rows))

	config.Init("")
	if err := store.Open(); err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	db := store.DB
	now := time.Now().Format("2006-01-02 15:04:05")

	// 分支映射
	branchNames := []string{"远祖世系", "铺背兆昌系", "珠系先祖"}
	branchIDs := map[string]int64{}
	for i, name := range branchNames {
		var id int64
		if err := db.Raw(`SELECT id FROM branch WHERE branch_name=? AND flag=1 LIMIT 1`, name).Scan(&id).Error; err != nil || id == 0 {
			if err := db.Exec(`INSERT INTO branch (branch_name, branch_type, generation_offset, description, flag, created_at, updated_at)
				VALUES (?, 'branch', 0, ?, 1, ?, ?)`, name, "《铺背罗氏四修族谱》"+name, now, now).Error; err != nil {
				log.Fatalf("插入分支失败: %v", err)
			}
			id, _ = getID(db, `SELECT id FROM branch WHERE branch_name=? AND flag=1 ORDER BY id DESC LIMIT 1`, name)
		}
		branchIDs[name] = id
		_ = i
	}
	fmt.Println("分支:", branchIDs)

	err = db.Transaction(func(tx *gorm.DB) error {
		// 清空业务数据（保留账号、权限、菜单、流程定义、预置保护词条与项目档案）
		tables := []string{
			"repair_snapshot", "quality_issue", "import_line", "import_batch",
			"life_event", "daughter_detail", "family_child", "family",
			"kinship", "gen_name", "gen_name_set", "person",
		}
		for _, t := range tables {
			if err := tx.Exec("TRUNCATE TABLE " + t + " RESTART IDENTITY CASCADE").Error; err != nil {
				return fmt.Errorf("清空 %s: %w", t, err)
			}
		}
		// 重建分支（避免旧 start_person_id 残留）
		if err := tx.Exec("TRUNCATE TABLE branch RESTART IDENTITY CASCADE").Error; err != nil {
			return err
		}
		branchIDs = map[string]int64{}
		for _, name := range branchNames {
			if err := tx.Exec(`INSERT INTO branch (branch_name, branch_type, generation_offset, description, flag, created_at, updated_at)
				VALUES (?, 'branch', 0, ?, 1, ?, ?)`, name, "《铺背罗氏四修族谱》"+name, now, now).Error; err != nil {
				return err
			}
			id, err := getID(tx, `SELECT id FROM branch WHERE branch_name=? LIMIT 1`, name)
			if err != nil {
				return err
			}
			branchIDs[name] = id
		}

		// 1) 插入人员，建立 唯一ID → 库内 id 映射
		code2id := map[string]int64{}
		code2row := map[string]Row{}
		for _, r := range rows {
			code := g(r, "唯一ID")
			if code == "" {
				continue
			}
			bid := branchIDs[g(r, "所属分支")]
			if bid == 0 {
				bid = branchIDs["铺背兆昌系"]
			}
			gen := parseGeneration(g(r, "世代"))
			rank := rankMap[g(r, "排行")]
			desc, _ := strconv.Atoi(g(r, "后代数量"))
			if err := tx.Exec(`INSERT INTO person (
				name, gender, generation, person_type, branch_id, gen_name_rel, is_alive,
				birth_date, lunar_birth, death_date, lunar_death, birth_place, burial_place,
				zi, hao, biao, hui, kao, bi, former_name, marriage_type, rank, show_in_main,
				sort_order, adoption_type, adoption_note, children_count, death_cause, honor,
				biography, important_dates, contact, photo_path, data_source, reliability,
				remark, archive_status, flag, created_at, updated_at, create_by, update_by,
				unique_code, father_code, mother_code, spouse_code, child_codes,
				grandfather_code, origin_record_id, generation_label, descendant_count,
				rank_label, marriage_label, bi_label
			) VALUES (
				?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,TRUE,?,?,?,?,?,?,?,?,?,?,?,?,?,'正常',1,?,?,0,0,
				?,?,?,?,?,?,?,?,?,?,?,?
			)`,
				g(r, "姓名"), g(r, "性别"), gen, personType(r), bid, "", isAlive(g(r, "是否在世")),
				g(r, "公历出生"), g(r, "农历出生"), g(r, "公历死亡"), g(r, "农历死亡"),
				g(r, "出生地点"), g(r, "葬地"), g(r, "字"), g(r, "号"), g(r, "表"), g(r, "讳"),
				g(r, "考"), "", g(r, "曾用名"), marriageType(g(r, "婚姻类型")),
				rank, 0, adoptionType(g(r, "宗法类型")), g(r, "领养说明"), 0, g(r, "卒因"),
				g(r, "功名荣誉"), g(r, "事迹简介"), g(r, "重要日期"), g(r, "联系方式"),
				photoPath(g(r, "照片路径")), g(r, "数据来源"), g(r, "可信度"), g(r, "备注"),
				now, now,
				code, g(r, "父亲ID"), g(r, "母亲ID"), g(r, "配偶ID"), g(r, "子女ID"),
				g(r, "祖父ID"), g(r, "原记录ID"), g(r, "世代"), desc,
				g(r, "排行"), g(r, "婚姻类型"), g(r, "妣"),
			).Error; err != nil {
				return fmt.Errorf("插入人员 %s (%s): %w", g(r, "姓名"), code, err)
			}
			id, err := getID(tx, `SELECT id FROM person WHERE unique_code=? LIMIT 1`, code)
			if err != nil {
				return err
			}
			code2id[code] = id
			code2row[code] = r
		}
		fmt.Printf("  人员导入完成: %d\n", len(code2id))

		// 2) 精确构建亲属关系（父子/父女/母子/母女/配偶），以 (p1,p2,type) 去重
		type edgeKey struct{ a, b int64; typ string }
		edges := map[edgeKey]bool{}
		addEdge := func(typ, sub string, a, b int64) {
			if a <= 0 || b <= 0 || a == b {
				return
			}
			k := edgeKey{a, b, typ}
			if edges[k] {
				return
			}
			edges[k] = true
			if err := tx.Exec(`INSERT INTO kinship (relation_type, person1_id, person2_id, relation_subtype, remark, flag, created_at, updated_at)
				VALUES (?,?,?,?,'',1,?,?)`, typ, a, b, sub, now, now).Error; err != nil {
				// 唯一索引冲突忽略
				if !strings.Contains(err.Error(), "duplicate") {
					panic(fmt.Sprintf("插入关系失败 %s %d->%d: %v", typ, a, b, err))
				}
			}
		}

		for _, r := range rows {
			selfCode := g(r, "唯一ID")
			selfID := code2id[selfCode]
			if selfID == 0 {
				continue
			}
			selfGender := g(r, "性别")
			sub := "亲生"
			if adoptionType(g(r, "宗法类型")) == "过继" {
				sub = "过继"
			}
			// 父亲ID → 父子/父女
			for _, fc := range splitIDs(g(r, "父亲ID")) {
				if fid := code2id[fc]; fid > 0 {
					typ := "父子"
					if selfGender == "女" {
						typ = "父女"
					}
					addEdge(typ, sub, fid, selfID)
				}
			}
			// 母亲ID → 母子/母女
			for _, mc := range splitIDs(g(r, "母亲ID")) {
				if mid := code2id[mc]; mid > 0 {
					typ := "母子"
					if selfGender == "女" {
						typ = "母女"
					}
					addEdge(typ, "亲生", mid, selfID)
				}
			}
			// 子女ID → 补齐反向血缘（若子女行未登记父亲/母亲ID）
			for _, cc := range splitIDs(g(r, "子女ID")) {
				if cid := code2id[cc]; cid > 0 {
					child := code2row[cc]
					hasFather := len(splitIDs(g(child, "父亲ID"))) > 0
					hasMother := len(splitIDs(g(child, "母亲ID"))) > 0
					if selfGender == "男" && !hasFather {
						typ := "父子"
						if g(child, "性别") == "女" {
							typ = "父女"
						}
						addEdge(typ, sub, selfID, cid)
					}
					if selfGender == "女" && !hasMother {
						typ := "母子"
						if g(child, "性别") == "女" {
							typ = "母女"
						}
						addEdge(typ, "亲生", selfID, cid)
					}
				}
			}
			// 配偶ID → 配偶关系（统一小ID在前，避免双向重复）
			for _, sc := range splitIDs(g(r, "配偶ID")) {
				if sid := code2id[sc]; sid > 0 && sid != selfID {
					a, b := selfID, sid
					if a > b {
						a, b = b, a
					}
					addEdge("配偶", "配偶", a, b)
				}
			}
		}
		fmt.Printf("  亲属关系导入完成: %d\n", len(edges))

		// 3) 按父子/父女关系派生 children_count（父侧有效关系口径）
		if err := tx.Exec(`UPDATE person SET children_count = (
			SELECT COUNT(*) FROM kinship k WHERE k.person1_id = person.id
			  AND k.relation_type IN ('父子','父女') AND k.flag = 1
		)`).Error; err != nil {
			return fmt.Errorf("派生子嗣数量失败: %w", err)
		}

		// 4) 家庭 + 家庭子女（每个夫妻配偶对建 1 个家庭，并挂接共同子女）
		familyCount, childCount := 0, 0
		seenFamily := map[string]bool{}
		for _, r := range rows {
			scodes := splitIDs(g(r, "配偶ID"))
			if len(scodes) == 0 {
				continue
			}
			selfCode := g(r, "唯一ID")
			selfID := code2id[selfCode]
			if g(r, "性别") != "男" {
				continue // 由男方行统一建家庭
			}
			for _, sc := range scodes {
				wifeID := code2id[sc]
				if wifeID == 0 {
					continue
				}
				fkey := fmt.Sprintf("%d-%d", selfID, wifeID)
				if seenFamily[fkey] {
					continue
				}
				seenFamily[fkey] = true
				if err := tx.Exec(`INSERT INTO family (husband_id, wife_id, marriage_date, marriage_place, is_primary, is_matrilocal, remark, flag, created_at, updated_at)
					VALUES (?,?,?,?,TRUE,FALSE,'',1,?,?)`, selfID, wifeID, "", "", now, now).Error; err != nil {
					return fmt.Errorf("插入家庭失败: %w", err)
				}
				fid, err := getID(tx, `SELECT id FROM family WHERE husband_id=? AND wife_id=? LIMIT 1`, selfID, wifeID)
				if err != nil {
					return err
				}
				familyCount++
				// 子女：父亲ID=self 或 母亲ID=wife
				childSet := map[int64]int{}
				for _, cr := range rows {
					cc := g(cr, "唯一ID")
					belongs := false
					for _, fc := range splitIDs(g(cr, "父亲ID")) {
						if fc == selfCode {
							belongs = true
						}
					}
					for _, mc := range splitIDs(g(cr, "母亲ID")) {
						if mc == sc {
							belongs = true
						}
					}
					if belongs {
						childSet[code2id[cc]] = rankMap[g(cr, "排行")]
					}
				}
				cids := make([]int64, 0, len(childSet))
				for cid := range childSet {
					if cid > 0 {
						cids = append(cids, cid)
					}
				}
				sort.Slice(cids, func(i, j int) bool { return cids[i] < cids[j] })
				for idx, cid := range cids {
					order := childSet[cid]
					if order == 0 {
						order = idx + 1
					}
					if err := tx.Exec(`INSERT INTO family_child (family_id, child_id, child_order, relationship_type, remark, flag, created_at, updated_at)
						VALUES (?,?,?,'亲生','',1,?,?)`, fid, cid, order, now, now).Error; err != nil {
						return fmt.Errorf("插入家庭子女失败: %w", err)
					}
					childCount++
				}
			}
		}
		fmt.Printf("  家庭导入完成: %d 户, %d 条家庭子女\n", familyCount, childCount)

		// 5) 女儿详情（出嫁/招婿女儿，有配偶或夫家信息）
		daughterCount := 0
		for _, r := range rows {
			pt := personType(r)
			if pt != "出嫁女儿" && pt != "招婿女儿" {
				continue
			}
			id := code2id[g(r, "唯一ID")]
			if id == 0 {
				continue
			}
			husbandName := ""
			if sc := splitIDs(g(r, "配偶ID")); len(sc) > 0 {
				if sr, ok := code2row[sc[0]]; ok {
					husbandName = g(sr, "姓名")
				}
			}
			if husbandName == "" && g(r, "妣") == "" && g(r, "备注") == "" {
				continue
			}
			if err := tx.Exec(`INSERT INTO daughter_detail (person_id, marry_out_time, husband_name, husband_addr, husband_father, husband_contact, children_names, flag, created_at, updated_at)
				VALUES (?,?,?,?,?,?,?,1,?,?)`, id, "", husbandName, "", "", "", "", now, now).Error; err != nil {
				return fmt.Errorf("插入女儿详情失败: %w", err)
			}
			daughterCount++
		}
		fmt.Printf("  女儿详情导入完成: %d\n", daughterCount)

		// 6) 人生事件（出生/死亡）
		eventCount := 0
		for _, r := range rows {
			id := code2id[g(r, "唯一ID")]
			if id == 0 {
				continue
			}
			bdate, ldate := g(r, "公历出生"), g(r, "农历出生")
			ddate, ld := g(r, "公历死亡"), g(r, "农历死亡")
			if bdate != "" || ldate != "" {
				desc := "农历出生：" + ldate
				if len([]rune(desc)) > 500 {
					desc = string([]rune(desc)[:500])
				}
				if err := tx.Exec(`INSERT INTO life_event (event_type, person_id, event_date, lunar_date, event_place, description, remark, flag, created_at, updated_at)
					VALUES ('BIRTH',?,?,?,?,?,'',1,?,?)`, id, bdate, ldate, g(r, "出生地点"), desc, now, now).Error; err != nil {
					return fmt.Errorf("插入出生事件失败: %w", err)
				}
				eventCount++
			}
			if ddate != "" || ld != "" {
				desc := "农历死亡：" + ld
				if len([]rune(desc)) > 500 {
					desc = string([]rune(desc)[:500])
				}
				if err := tx.Exec(`INSERT INTO life_event (event_type, person_id, event_date, lunar_date, event_place, description, remark, flag, created_at, updated_at)
					VALUES ('DEATH',?,?,?,?,?,'',1,?,?)`, id, ddate, ld, g(r, "葬地"), desc, now, now).Error; err != nil {
					return fmt.Errorf("插入死亡事件失败: %w", err)
				}
				eventCount++
			}
		}
		fmt.Printf("  人生事件导入完成: %d\n", eventCount)

		// 7) 导入批次 + 明细行留痕
		if err := tx.Exec(`INSERT INTO import_batch (
			batch_no, batch_name, source_file, field_mapping, total_rows, planned_new,
			imported_count, skipped_count, failed_count, batch_status, audit_opinion,
			submit_time, flag, created_at, updated_at, create_by
		) VALUES (?,?,?,?,?,?,?,0,0,'已通过','真实族谱全量导入（唯一ID版精确关系还原）',?,1,?,?,3)`,
			"IMP-REAL-20261222",
			"铺背罗氏四修族谱·唯一ID版（20261222校勘）",
			"铺背罗氏四修族谱_知烛导入数据_唯一ID版_20261222校勘.xlsx",
			`{"姓名":"姓名","性别":"性别","世代":"世代","唯一ID":"唯一ID"}`,
			len(rows), len(rows), len(rows), now, now, now).Error; err != nil {
			return fmt.Errorf("插入导入批次失败: %w", err)
		}
		bid, err := getID(tx, `SELECT id FROM import_batch WHERE batch_no='IMP-REAL-20261222' LIMIT 1`)
		if err != nil {
			return err
		}
		for i, r := range rows {
			rowJSON, _ := json.Marshal(r)
			if err := tx.Exec(`INSERT INTO import_line (batch_id, line_no, row_data, handle_result, fail_reason, person_id, flag, created_at, updated_at)
				VALUES (?,?,?,'已新增','',?,1,?,?)`, bid, i+1, string(rowJSON), code2id[g(r, "唯一ID")], now, now).Error; err != nil {
				return fmt.Errorf("插入导入明细 %d 失败: %w", i+1, err)
			}
		}
		fmt.Printf("  导入批次留痕完成: batch=%d, %d 条明细\n", bid, len(rows))

		// 8) 项目档案（堂号：豫章堂）
		if err := tx.Exec(`UPDATE project_meta SET project_name=?, hall_name=?, description=?, icon='shrine', updated_at=? WHERE id=1`,
			"铺背罗氏四修族谱", "豫章堂",
			"江西泰和铺背罗氏四修族谱（公元2002年岁次壬午端阳修纂）。全谱在册 "+strconv.Itoa(len(rows))+" 人，含远祖世系、珠系先祖、铺背兆昌系，逐页对照 720 张原谱照片与 OCR 转录校勘。",
			now).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		log.Fatalf("导入事务失败: %v", err)
	}
	fmt.Println("===== 真实族谱数据导入完成 =====")
}

func getID(db *gorm.DB, query string, args ...any) (int64, error) {
	var id int64
	err := db.Raw(query, args...).Scan(&id).Error
	return id, err
}

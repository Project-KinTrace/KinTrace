package clan

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/pbkdf2"
	"gorm.io/gorm"

	"gitcode.com/opic-ontology/opic-techbase/internal/store"
)

// ---------- 族谱 PDF 导出（FUNC-30）----------

// ExportFamilyPDF 生成族谱 PDF 文件字节（完整配置版式/封面/前后置/印刷参数）。
func ExportFamilyPDF(params map[string]any, actor Actor) ([]byte, error) {
	return BuildExportPDF(params)
}

// cnGeneration 把世次整数转为中文「第X世」。
func cnGeneration(n int64) string {
	digits := []string{"零", "一", "二", "三", "四", "五", "六", "七", "八", "九"}
	if n <= 0 {
		return fmt.Sprintf("第%d世", n)
	}
	if n < 10 {
		return "第" + digits[n] + "世"
	}
	if n < 20 {
		s := "第十"
		if n > 10 {
			s += digits[n-10]
		}
		return s + "世"
	}
	if n < 100 {
		t := digits[n/10] + "十"
		if n%10 > 0 {
			t += digits[n%10]
		}
		return "第" + t + "世"
	}
	return fmt.Sprintf("第%d世", n)
}

func appendUniqueStr(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

// ---------- 结构化数据导出（FUNC-29）----------

var exportFieldDefs = []struct{ Key, Label string }{
	{"name", "姓名"}, {"gender", "性别"}, {"generation", "世代"}, {"personType", "人员类型"}, {"branchName", "所属分支"},
	{"rank", "排行"}, {"spouses", "配偶"}, {"father", "父亲"}, {"mother", "母亲"}, {"childrenCount", "子嗣数量"},
	{"birthDate", "公历出生"}, {"lunarBirth", "农历出生"}, {"deathDate", "公历死亡"}, {"lunarDeath", "农历死亡"},
	{"deathCause", "卒因"}, {"isAlive", "是否在世"}, {"burialPlace", "葬地"}, {"honor", "功名荣誉"},
	{"remark", "备注"}, {"marriageType", "婚姻类型"}, {"adoptionType", "过继类型"}, {"genNameRel", "字辈关联"},
}

// ExportPersonData 按范围与字段导出人员数据（返回 CSV 带 BOM 字节与列定义）。
func ExportPersonData(params map[string]any) ([]byte, []map[string]string, error) {
	scope := strVal(params["scope"])
	if scope == "" {
		scope = "all"
	}
	where := []string{"p.flag=1", "p.archive_status='正常'"}
	args := []any{}
	switch scope {
	case "main":
		where = append(where, "p.show_in_main = TRUE")
	case "branch":
		bid := toInt64(params["branchId"])
		if bid <= 0 {
			return nil, nil, bizErr("请选择要导出的分支")
		}
		// 含下级分支（递归 CTE）
		where = append(where, "p.branch_id IN (WITH RECURSIVE bt AS (SELECT id FROM branch WHERE id=? AND flag=1 UNION ALL SELECT b.id FROM branch b JOIN bt ON b.parent_branch_id=bt.id WHERE b.flag=1) SELECT id FROM bt)")
		args = append(args, bid)
	case "generation":
		gf := toInt64(params["generationFrom"])
		gt := toInt64(params["generationTo"])
		if gf <= 0 || gt <= 0 {
			return nil, nil, bizErr("请选择起始世代和结束世代")
		}
		if gf > gt {
			return nil, nil, bizErr("起始世代不能大于结束世代")
		}
		where = append(where, "p.generation >= ? AND p.generation <= ?")
		args = append(args, gf, gt)
	}
	// 字段选择
	selected := map[string]bool{}
	if raw, ok := params["fields"].([]any); ok {
		for _, f := range raw {
			selected[strVal(f)] = true
		}
	}
	if len(selected) == 0 {
		for _, f := range exportFieldDefs {
			selected[f.Key] = true
		}
	}
	if !selected["name"] {
		return nil, nil, bizErr("导出字段必须包含「姓名」")
	}
	persons, err := qList(`SELECT p.*, COALESCE(b.branch_name,'') AS branch_name FROM person p
		LEFT JOIN branch b ON b.id=p.branch_id AND b.flag=1 WHERE `+strings.Join(where, " AND ")+`
		ORDER BY p.generation ASC, p.rank ASC, p.id ASC`, args...)
	if err != nil {
		return nil, nil, err
	}
	// 关系映射
	rels, _ := qList("SELECT relation_type, person1_id, person2_id FROM kinship WHERE flag=1")
	nameByID := map[int64]string{}
	for _, p := range persons {
		nameByID[toInt64(p["id"])] = strVal(p["name"])
	}
	fatherOf := map[int64]string{}
	motherOf := map[int64]string{}
	spouseOf := map[int64][]string{}
	for _, r := range rels {
		rt := strVal(r["relation_type"])
		p1, p2 := toInt64(r["person1_id"]), toInt64(r["person2_id"])
		n1, n2 := nameByID[p1], nameByID[p2]
		switch rt {
		case "父子", "父女":
			if n2 != "" {
				fatherOf[p2] = n1
			}
		case "母子", "母女":
			if n2 != "" {
				motherOf[p2] = n1
			}
		case "配偶":
			if n2 != "" {
				spouseOf[p1] = appendUniqueStr(spouseOf[p1], n2)
			}
			if n1 != "" {
				spouseOf[p2] = appendUniqueStr(spouseOf[p2], n1)
			}
		}
	}
	// 输出列
	cols := []map[string]string{}
	for _, f := range exportFieldDefs {
		if selected[f.Key] {
			cols = append(cols, map[string]string{"key": f.Key, "label": f.Label})
		}
	}
	// 写 CSV（带 BOM）
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(&buf)
	head := make([]string, 0, len(cols))
	for _, c := range cols {
		head = append(head, c["label"])
	}
	_ = w.Write(head)
	for _, p := range persons {
		pid := toInt64(p["id"])
		row := make([]string, 0, len(cols))
		for _, c := range cols {
			switch c["key"] {
			case "branchName":
				row = append(row, strVal(p["branch_name"]))
			case "father":
				row = append(row, fatherOf[pid])
			case "mother":
				row = append(row, motherOf[pid])
			case "spouses":
				row = append(row, strings.Join(spouseOf[pid], "、"))
			case "generation":
				row = append(row, cnGeneration(toInt64(p["generation"])))
			case "personType":
				row = append(row, strVal(p["person_type"]))
			case "birthDate":
				row = append(row, strVal(p["birth_date"]))
			case "lunarBirth":
				row = append(row, strVal(p["lunar_birth"]))
			case "deathDate":
				row = append(row, strVal(p["death_date"]))
			case "lunarDeath":
				row = append(row, strVal(p["lunar_death"]))
			case "deathCause":
				row = append(row, strVal(p["death_cause"]))
			case "isAlive":
				row = append(row, strVal(p["is_alive"]))
			case "burialPlace":
				row = append(row, strVal(p["burial_place"]))
			case "honor":
				row = append(row, strVal(p["honor"]))
			case "remark":
				row = append(row, strVal(p["remark"]))
			case "marriageType":
				row = append(row, strVal(p["marriage_type"]))
			case "adoptionType":
				row = append(row, strVal(p["adoption_type"]))
			case "genNameRel":
				row = append(row, strVal(p["gen_name_rel"]))
			case "childrenCount":
				row = append(row, strVal(p["children_count"]))
			case "rank":
				row = append(row, strVal(p["rank"]))
			default:
				row = append(row, strVal(p[c["key"]]))
			}
		}
		_ = w.Write(row)
	}
	w.Flush()
	return buf.Bytes(), cols, nil
}

// ---------- 备份 / 恢复 / 重置 ----------

var backupTables = []string{
	"person", "kinship", "family", "family_child", "branch", "gen_name_set", "gen_name",
	"daughter_detail", "life_event", "import_batch", "import_line", "quality_issue", "replace_entry", "project_meta",
}

const backupMagic = "CLANBAK1"

// BackupExport 导出密码保护备份（FUNC-32）：AES-256-GCM + PBKDF2。
func BackupExport(password string, actor Actor) ([]byte, error) {
	if len(password) < 4 {
		return nil, bizErr("备份密码不能少于 4 位")
	}
	data := map[string]any{"version": "1.0", "createdAt": nowText(), "tables": map[string]any{}}
	tables := data["tables"].(map[string]any)
	for _, t := range backupTables {
		rows, err := qList("SELECT * FROM " + t + " ORDER BY id ASC")
		if err != nil {
			return nil, err
		}
		tables[t] = rows
	}
	plain, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}
	key := pbkdf2.Key([]byte(password), salt, 100000, 32, sha256.New)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	cipherText := gcm.Seal(nil, nonce, plain, nil)
	var out bytes.Buffer
	out.WriteString(backupMagic)
	out.Write(salt)
	out.Write(nonce)
	out.Write(cipherText)
	return out.Bytes(), nil
}

func decryptBackup(password string, fileBytes []byte) (map[string]any, error) {
	if len(fileBytes) < len(backupMagic)+16+12 || string(fileBytes[:len(backupMagic)]) != backupMagic {
		return nil, bizErr("备份文件格式不正确（非本系统密码保护备份文件）")
	}
	pos := len(backupMagic)
	salt := fileBytes[pos : pos+16]
	pos += 16
	nonce := fileBytes[pos : pos+12]
	pos += 12
	cipherText := fileBytes[pos:]
	key := pbkdf2.Key([]byte(password), salt, 100000, 32, sha256.New)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, cipherText, nil)
	if err != nil {
		return nil, bizErr("备份密码错误或备份文件已损坏")
	}
	var data map[string]any
	if err := json.Unmarshal(plain, &data); err != nil {
		return nil, bizErr("备份内容解析失败")
	}
	return data, nil
}

// autoSnapshotJSON 恢复/重置前自动备份当前库为明文 JSON 文件。
func autoSnapshotJSON(prefix string) (string, error) {
	dir := filepath.Join("data", "backups")
	_ = os.MkdirAll(dir, 0o755)
	data := map[string]any{"createdAt": nowText(), "tables": map[string]any{}}
	tables := data["tables"].(map[string]any)
	for _, t := range backupTables {
		rows, err := qList("SELECT * FROM " + t + " ORDER BY id ASC")
		if err != nil {
			return "", err
		}
		tables[t] = rows
	}
	raw, _ := json.MarshalIndent(data, "", "  ")
	path := filepath.Join(dir, fmt.Sprintf("%s_%s.json", prefix, time.Now().Format("20060102_150405")))
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// BackupRestore 从密码保护备份恢复数据（FUNC-33）。
func BackupRestore(password string, fileBytes []byte, actor Actor) (map[string]any, error) {
	data, err := decryptBackup(password, fileBytes)
	if err != nil {
		return nil, err
	}
	tables, _ := data["tables"].(map[string]any)
	if tables == nil {
		return nil, bizErr("备份内容缺少数据表")
	}
	autoFile, err := autoSnapshotJSON("pre_restore")
	if err != nil {
		return nil, stateErr("恢复前自动备份失败：%v", err)
	}
	counts := map[string]int{}
	err = txRun(func(tx *gorm.DB) error {
		for _, t := range backupTables {
			if err := tx.Exec("DELETE FROM " + t).Error; err != nil {
				return err
			}
		}
		for _, t := range backupTables {
			rawList, _ := tables[t].([]any)
			for _, item := range rawList {
				m, _ := item.(map[string]any)
				if m == nil {
					continue
				}
				if err := insertRowsWithID(tx, t, []map[string]any{m}); err != nil {
					return err
				}
				counts[t]++
			}
			// 重置自增序列
			if err := tx.Exec(fmt.Sprintf("SELECT setval(pg_get_serial_sequence('%s','id'), COALESCE((SELECT MAX(id) FROM %s),1))", t, t)).Error; err != nil {
				// 空表时 setval 到 1 后下次插入从 2 开始，可接受；忽略无序列错误
				_ = err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"restored": counts, "autoBackupFile": autoFile}, nil
}

// DataReset 重置项目数据（FUNC-34）：清空全部业务数据并重置自增序列。
func DataReset(confirmText string, actor Actor) (map[string]any, error) {
	if strings.TrimSpace(confirmText) != "确认重置" {
		return nil, bizErr("请输入确认文本「确认重置」以完成二次确认")
	}
	autoFile, err := autoSnapshotJSON("pre_reset")
	if err != nil {
		return nil, stateErr("重置前自动备份失败：%v", err)
	}
	err = txRun(func(tx *gorm.DB) error {
		for _, t := range backupTables {
			if t == "project_meta" {
				continue
			}
			if err := tx.Exec("TRUNCATE TABLE " + t + " RESTART IDENTITY CASCADE").Error; err != nil {
				return err
			}
		}
		if err := tx.Exec("TRUNCATE TABLE repair_snapshot RESTART IDENTITY").Error; err != nil {
			return err
		}
		// 恢复默认项目档案行
		if err := tx.Exec(`INSERT INTO project_meta (id, project_name, hall_name, description, icon) VALUES (1, '', '', '', 'shrine')
			ON CONFLICT (id) DO UPDATE SET project_name='', hall_name='', description='', icon='shrine', updated_at=to_char(now(),'YYYY-MM-DD HH24:MI:SS')`).Error; err != nil {
			return err
		}
		// 重新播种预置保护词条
		if err := seedProtectEntriesTx(tx); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"reset": true, "autoBackupFile": autoFile}, nil
}

// 预置保护词条（简繁转换保护，只读参考）。
var protectEntries = []struct{ Orig, Target string }{
	{"裏", "里"}, {"發", "发"}, {"後", "后"}, {"於", "于"}, {"餘", "余"}, {"雲", "云"},
	{"範", "范"}, {"鍾", "钟"}, {"鍾", "钟"}, {"沈", "沈"}, {"蕭", "肖"}, {"傅", "付"},
}

func seedProtectEntriesTx(tx *gorm.DB) error {
	for _, e := range protectEntries {
		var cnt int64
		if err := tx.Model(&struct{}{}).Table("replace_entry").Where("original_word=?", e.Orig).Count(&cnt).Error; err != nil {
			return err
		}
		if cnt > 0 {
			continue
		}
		if err := tx.Exec("INSERT INTO replace_entry (original_word, target_word, is_protect, remark, flag, created_at, updated_at) VALUES (?,?,TRUE,'预置保护词条（只读参考）',1,?,?)",
			e.Orig, e.Target, nowText(), nowText()).Error; err != nil {
			return err
		}
	}
	return nil
}

// ExportSnapshotJSON 供调试/审计使用的表数据导出（不加密）。
func ExportTableDigest() map[string]any {
	out := map[string]any{}
	for _, t := range backupTables {
		n, _ := qCount("SELECT COUNT(*) FROM " + t)
		out[t] = n
	}
	return out
}

var _ = hex.EncodeToString
var _ = store.DB

// SeedProtectEntries 供种子调用：播种预置保护词条（只读参考）。
func SeedProtectEntries() error {
	return seedProtectEntriesTx(store.DB)
}

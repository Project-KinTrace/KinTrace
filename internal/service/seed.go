package service

import (
	"encoding/json"
	"strings"

	"gitcode.com/opic-ontology/opic-techbase/internal/pkg/ontology"
	"gitcode.com/opic-ontology/opic-techbase/internal/service/clan"
)

// GetRoleByCode 按编码取角色。
func GetRoleByCode(code string) (map[string]any, error) {
	return qOne(`SELECT * FROM sys_role WHERE code = ?`, code)
}

// SyncUserRolesByCodes 按角色编码全量同步用户角色(ZITADEL claim → 本地角色)。
// 仅映射本地已存在的角色;返回实际生效的本地角色编码。
func SyncUserRolesByCodes(userID int64, roleCodes []string) error {
	var roleIDs []any
	applied := map[string]bool{}
	for _, code := range roleCodes {
		code = strings.TrimSpace(code)
		if code == "" || applied[code] {
			continue
		}
		role, err := GetRoleByCode(code)
		if err != nil || role == nil {
			continue
		}
		applied[code] = true
		roleIDs = append(roleIDs, Int(role["id"]))
	}
	if len(roleIDs) == 0 {
		return nil
	}
	return SetUserRoles(userID, roleIDs)
}

// ---------- 种子数据(seed.py 对应) ----------

var seedRoles = []struct{ Code, Name, Desc string }{
	{"admin", "系统管理员", "系统内置超级管理员（对应 M5 技术角色）"},
	{"ROLE-FAMILY-ADMIN", "族谱管理员", "全业务维护、导入批次审批、校验修复、成谱导出与备份恢复"},
	{"ROLE-ENTRY-OPERATOR", "数据录入员", "核心档案录入修改、导入草稿与提交审核、扫描与忽略确认问题"},
	{"ROLE-CLAN-VIEWER", "族谱查阅员", "只读查询报表与五服计算"},
}

var seedPermissions = []struct{ Code, Name, TargetType, TargetRef string }{
	{"PERM-PERSON-SAVE", "保存人员", "BEHAVIOR", "Person_Save"},
	{"PERM-PERSON-ARCHIVE", "作废人员", "BEHAVIOR", "Person_Archive"},
	{"PERM-PERSON-RESTORE", "恢复已作废人员", "BEHAVIOR", "Person_Restore"},
	{"PERM-BRANCH-SAVE", "保存分支房派", "BEHAVIOR", "Branch_Save"},
	{"PERM-BRANCH-DELETE", "删除分支房派", "BEHAVIOR", "Branch_Delete"},
	{"PERM-GENSET-SAVE", "保存字辈表", "BEHAVIOR", "GenNameSet_Save"},
	{"PERM-GENSET-DELETE", "删除字辈表", "BEHAVIOR", "GenNameSet_Delete"},
	{"PERM-RELATION-SAVE", "保存亲属关系", "BEHAVIOR", "Relation_Save"},
	{"PERM-RELATION-DELETE", "解除亲属关系", "BEHAVIOR", "Relation_Delete"},
	{"PERM-FAMILY-SAVE", "保存家庭", "BEHAVIOR", "Family_Save"},
	{"PERM-FAMILY-DELETE", "删除家庭", "BEHAVIOR", "Family_Delete"},
	{"PERM-DAUGHTER-SAVE", "保存女儿详情", "BEHAVIOR", "DaughterDetail_Save"},
	{"PERM-DAUGHTER-DELETE", "删除女儿详情", "BEHAVIOR", "DaughterDetail_Delete"},
	{"PERM-EVENT-SAVE", "保存人生事件", "BEHAVIOR", "LifeEvent_Save"},
	{"PERM-EVENT-DELETE", "删除人生事件", "BEHAVIOR", "LifeEvent_Delete"},
	{"PERM-IMPORT-DRAFT-SAVE", "保存导入草稿", "BEHAVIOR", "Import_SaveDraft"},
	{"PERM-IMPORT-SUBMIT", "提交导入审核", "BEHAVIOR", "Import_Submit"},
	{"PERM-IMPORT-WITHDRAW", "撤回导入审核", "BEHAVIOR", "Import_Withdraw"},
	{"PERM-IMPORT-APPROVE", "导入批次审核通过", "BEHAVIOR", "Import_Approve"},
	{"PERM-IMPORT-REJECT", "导入批次审核驳回", "BEHAVIOR", "Import_Reject"},
	{"PERM-IMPORT-RETURN", "导入批次退回修改", "BEHAVIOR", "Import_Return"},
	{"PERM-ISSUE-SCAN", "执行数据校验扫描", "BEHAVIOR", "Issue_Scan"},
	{"PERM-ISSUE-FIX-SPAN", "修复父子世代跨度", "BEHAVIOR", "Issue_FixSpan"},
	{"PERM-ISSUE-MERGE", "合并重名人员", "BEHAVIOR", "Issue_MergePerson"},
	{"PERM-ISSUE-DELETE-ORPHAN", "删除孤立人员", "BEHAVIOR", "Issue_DeleteOrphan"},
	{"PERM-ISSUE-ROLLBACK", "回滚上次修复", "BEHAVIOR", "Issue_Rollback"},
	{"PERM-ISSUE-IGNORE", "忽略或取消忽略校验问题", "BEHAVIOR", "Issue_Ignore"},
	{"PERM-ISSUE-CONFIRM", "确认或取消确认校验问题", "BEHAVIOR", "Issue_Confirm"},
	{"PERM-DICT-REPLACE-SAVE", "保存替换词条", "BEHAVIOR", "ReplaceEntry_Save"},
	{"PERM-DICT-REPLACE-DELETE", "删除替换词条", "BEHAVIOR", "ReplaceEntry_Delete"},
	{"PERM-PROJECT-META-SAVE", "维护项目档案信息", "BEHAVIOR", "ProjectMeta_Save"},
	{"PERM-EXPORT-PERSON-DATA", "导出人员数据文件", "BEHAVIOR", "Export_PersonData"},
	{"PERM-EXPORT-FAMILY-PDF", "生成族谱 PDF", "BEHAVIOR", "Export_FamilyPdf"},
	{"PERM-KINSHIP-CALC", "五服与九族计算", "BEHAVIOR", "Kinship_Calculate"},
	{"PERM-BACKUP-EXPORT", "导出数据备份", "BEHAVIOR", "Data_BackupExport"},
	{"PERM-BACKUP-RESTORE", "恢复数据备份", "BEHAVIOR", "Data_BackupRestore"},
	{"PERM-DATA-RESET", "重置项目数据", "BEHAVIOR", "Data_Reset"},
	{"PERM-Q-PERSON-LIST", "族谱成员综合查询", "BEHAVIOR", "Person_QueryList"},
	{"PERM-Q-STATS-GEN", "世代人口分布统计", "BEHAVIOR", "Person_StatsByGeneration"},
	{"PERM-Q-STATS-BRANCH", "分支人口汇总查询", "BEHAVIOR", "Branch_StatsSummary"},
	{"PERM-Q-STATS-ISSUE", "数据校验问题分布统计", "BEHAVIOR", "Issue_StatsSummary"},
	{"PERM-Q-STATS-OVERVIEW", "族谱人口概况总览", "BEHAVIOR", "Person_OverviewStats"},
	{"system:manage", "系统管理", "BEHAVIOR", "System_Manage"},
	{"system:user:add", "用户新增", "BEHAVIOR", "User_Add"},
	{"system:user:edit", "用户编辑", "BEHAVIOR", "User_Edit"},
	{"system:user:delete", "用户删除", "BEHAVIOR", "User_Delete"},
	{"system:user:assign-role", "分配角色", "BEHAVIOR", "User_AssignRole"},
	{"system:user:reset-pwd", "重置密码", "BEHAVIOR", "User_ResetPassword"},
	{"system:role:add", "角色新增", "BEHAVIOR", "Role_Add"},
	{"system:role:edit", "角色编辑", "BEHAVIOR", "Role_Edit"},
	{"system:role:delete", "角色删除", "BEHAVIOR", "Role_Delete"},
	{"system:role:assign", "分配权限资源", "BEHAVIOR", "Role_Assign"},
	{"system:permission:add", "权限新增", "BEHAVIOR", "Permission_Add"},
	{"system:permission:edit", "权限编辑", "BEHAVIOR", "Permission_Edit"},
	{"system:permission:delete", "权限删除", "BEHAVIOR", "Permission_Delete"},
	{"system:resource:add", "资源新增", "BEHAVIOR", "Resource_Add"},
	{"system:resource:edit", "资源编辑", "BEHAVIOR", "Resource_Edit"},
	{"system:resource:delete", "资源删除", "BEHAVIOR", "Resource_Delete"},
	{"flow:definition:add", "流程新增", "BEHAVIOR", "Flow_Add"},
	{"flow:definition:edit", "流程编辑", "BEHAVIOR", "Flow_Edit"},
	{"flow:definition:publish", "流程发布", "BEHAVIOR", "Flow_Publish"},
	{"flow:instance:terminate", "强制终止", "BEHAVIOR", "Flow_Terminate"},
	{"flow:task:transfer", "任务转办", "BEHAVIOR", "Flow_Transfer"},
	{"flow:task:urge", "任务催办", "BEHAVIOR", "Flow_Urge"},
}

var seedResources = []struct{ Parent, Name, Code, PermCode, Type, Path, Icon string; Sort int }{
	{"", "工作台与总览", "menu-group-overview", "", "DIRECTORY", "", "Dashboard", 10},
	{"menu-group-overview", "统计总览", "menu-dashboard", "PERM-Q-STATS-OVERVIEW", "MENU", "/dashboard", "Dashboard", 11},
	{"menu-group-overview", "族谱成员查询", "menu-person-query", "PERM-Q-PERSON-LIST", "MENU", "/person/query", "Search", 12},
	{"", "族谱主数据", "menu-group-master", "", "DIRECTORY", "", "Team", 20},
	{"menu-group-master", "成员档案管理", "menu-person-maint", "PERM-Q-PERSON-LIST", "MENU", "/person", "Team", 21},
	{"menu-group-master", "分支房派管理", "menu-branch-maint", "PERM-Q-PERSON-LIST", "MENU", "/branch", "Apartment", 22},
	{"menu-group-master", "字辈表管理", "menu-genset-maint", "PERM-Q-PERSON-LIST", "MENU", "/genset", "OrderedList", 23},
	{"", "亲属与家庭", "menu-group-kinship", "", "DIRECTORY", "", "ShareAlt", 30},
	{"menu-group-kinship", "亲属关系管理", "menu-rel-maint", "PERM-Q-PERSON-LIST", "MENU", "/relation", "ShareAlt", 31},
	{"menu-group-kinship", "婚姻家庭管理", "menu-family-maint", "PERM-Q-PERSON-LIST", "MENU", "/family", "Home", 32},
	{"menu-group-kinship", "女儿详情管理", "menu-daughter-maint", "PERM-Q-PERSON-LIST", "MENU", "/daughter", "Heart", 33},
	{"menu-group-kinship", "人生事件管理", "menu-event-maint", "PERM-Q-PERSON-LIST", "MENU", "/event", "Calendar", 34},
	{"", "数据采集与审核", "menu-group-collect", "", "DIRECTORY", "", "CloudUpload", 40},
	{"menu-group-collect", "批量录入与导入", "menu-import-maint", "PERM-IMPORT-DRAFT-SAVE", "MENU", "/import", "CloudUpload", 41},
	{"menu-group-collect", "导入批次审核", "menu-import-audit", "PERM-IMPORT-APPROVE", "MENU", "/import-audit", "Audit", 42},
	{"", "数据治理与工具", "menu-group-gov", "", "DIRECTORY", "", "SafetyCertificate", 50},
	{"menu-group-gov", "数据校验中心", "menu-issue-maint", "PERM-ISSUE-SCAN", "MENU", "/quality", "SafetyCertificate", 51},
	{"menu-group-gov", "五服计算器", "menu-kinship-calc", "PERM-KINSHIP-CALC", "MENU", "/kinship-calc", "Calculator", 52},
	{"menu-group-gov", "词条管理", "menu-replace-maint", "PERM-Q-PERSON-LIST", "MENU", "/replace", "Book", 53},
	{"", "统计报表", "menu-group-report", "", "DIRECTORY", "", "BarChart", 60},
	{"menu-group-report", "分支人口汇总报表", "menu-branch-stats", "PERM-Q-STATS-BRANCH", "MENU", "/report/branch", "BarChart", 61},
	{"menu-group-report", "校验问题分布报表", "menu-issue-stats", "PERM-Q-STATS-ISSUE", "MENU", "/report/issue", "PieChart", 62},
	{"", "成谱与系统运维", "menu-group-export-ops", "", "DIRECTORY", "", "Book", 70},
	{"menu-group-export-ops", "成谱设置与导出", "menu-project-export", "PERM-PROJECT-META-SAVE", "MENU", "/project", "Book", 71},
	{"menu-group-export-ops", "备份恢复与重置", "menu-data-ops", "PERM-BACKUP-EXPORT", "MENU", "/data-ops", "Database", 72},
	{"", "可视化视图", "menu-group-visual", "", "DIRECTORY", "", "NodeIndex", 75},
	{"menu-group-visual", "世系树图", "menu-visual-lineage", "PERM-Q-PERSON-LIST", "MENU", "/visual/lineage", "NodeIndex", 76},
	{"menu-group-visual", "关系图谱", "menu-visual-graph", "PERM-Q-PERSON-LIST", "MENU", "/visual/graph", "ShareAlt", 77},
	{"", "审批中心", "menu-workbench", "", "DIRECTORY", "", "ClipboardList", 80},
	{"menu-workbench", "我的待办", "menu-workbench-todo", "", "MENU", "/workbench/todo", "Inbox", 81},
	{"menu-workbench", "我的已办", "menu-workbench-done", "", "MENU", "/workbench/done", "CheckSquare", 82},
	{"menu-workbench", "我的申请", "menu-workbench-requested", "", "MENU", "/workbench/requested", "FileText", 83},
	{"", "流程管理", "menu-flow", "", "DIRECTORY", "", "GitBranch", 90},
	{"menu-flow", "流程定义", "menu-flow-definition", "flow:manage", "MENU", "/flow/definitions", "Workflow", 91},
	{"menu-flow", "流程实例", "menu-flow-instance", "flow:manage", "MENU", "/flow/instances", "List", 92},
	{"menu-flow", "流程任务", "menu-flow-task", "flow:manage", "MENU", "/flow/tasks", "ListChecks", 93},
	{"", "系统管理", "menu-system", "", "DIRECTORY", "", "Settings", 100},
	{"menu-system", "用户管理", "menu-system-user", "system:manage", "MENU", "/system/users", "User", 101},
	{"menu-system", "角色管理", "menu-system-role", "system:manage", "MENU", "/system/roles", "Shield", 102},
	{"menu-system", "权限管理", "menu-system-permission", "system:manage", "MENU", "/system/permissions", "Key", 103},
	{"menu-system", "资源管理", "menu-system-resource", "system:manage", "MENU", "/system/resources", "Menu", 104},
}

var seedUsers = []struct{ Username, Password, RealName, RoleCode string }{
	{"admin", "admin123", "系统管理员", "admin"},
	{"shipu", "123456", "罗氏谱师", "ROLE-FAMILY-ADMIN"},
	{"luru", "123456", "房头录入员", "ROLE-ENTRY-OPERATOR"},
	{"zuyuan", "123456", "族人查阅", "ROLE-CLAN-VIEWER"},
}

var seedRolePermissions = map[string][]string{
	"ROLE-FAMILY-ADMIN":  {"PERM-PERSON-SAVE", "PERM-PERSON-ARCHIVE", "PERM-PERSON-RESTORE", "PERM-BRANCH-SAVE", "PERM-BRANCH-DELETE", "PERM-GENSET-SAVE", "PERM-GENSET-DELETE", "PERM-RELATION-SAVE", "PERM-RELATION-DELETE", "PERM-FAMILY-SAVE", "PERM-FAMILY-DELETE", "PERM-DAUGHTER-SAVE", "PERM-DAUGHTER-DELETE", "PERM-EVENT-SAVE", "PERM-EVENT-DELETE", "PERM-IMPORT-DRAFT-SAVE", "PERM-IMPORT-SUBMIT", "PERM-IMPORT-WITHDRAW", "PERM-IMPORT-APPROVE", "PERM-IMPORT-REJECT", "PERM-IMPORT-RETURN", "PERM-ISSUE-SCAN", "PERM-ISSUE-FIX-SPAN", "PERM-ISSUE-MERGE", "PERM-ISSUE-DELETE-ORPHAN", "PERM-ISSUE-ROLLBACK", "PERM-ISSUE-IGNORE", "PERM-ISSUE-CONFIRM", "PERM-DICT-REPLACE-SAVE", "PERM-DICT-REPLACE-DELETE", "PERM-PROJECT-META-SAVE", "PERM-EXPORT-PERSON-DATA", "PERM-EXPORT-FAMILY-PDF", "PERM-KINSHIP-CALC", "PERM-BACKUP-EXPORT", "PERM-BACKUP-RESTORE", "PERM-DATA-RESET", "PERM-Q-PERSON-LIST", "PERM-Q-STATS-GEN", "PERM-Q-STATS-BRANCH", "PERM-Q-STATS-ISSUE", "PERM-Q-STATS-OVERVIEW"},
	"ROLE-ENTRY-OPERATOR": {"PERM-PERSON-SAVE", "PERM-RELATION-SAVE", "PERM-RELATION-DELETE", "PERM-FAMILY-SAVE", "PERM-DAUGHTER-SAVE", "PERM-EVENT-SAVE", "PERM-EVENT-DELETE", "PERM-IMPORT-DRAFT-SAVE", "PERM-IMPORT-SUBMIT", "PERM-IMPORT-WITHDRAW", "PERM-ISSUE-SCAN", "PERM-ISSUE-IGNORE", "PERM-ISSUE-CONFIRM", "PERM-KINSHIP-CALC", "PERM-Q-PERSON-LIST", "PERM-Q-STATS-GEN", "PERM-Q-STATS-BRANCH", "PERM-Q-STATS-ISSUE", "PERM-Q-STATS-OVERVIEW"},
	"ROLE-CLAN-VIEWER":   {"PERM-KINSHIP-CALC", "PERM-Q-PERSON-LIST", "PERM-Q-STATS-GEN", "PERM-Q-STATS-BRANCH", "PERM-Q-STATS-ISSUE", "PERM-Q-STATS-OVERVIEW"},
}

// EnsureSeed 种子(幂等;users 非空则仅确保流程定义)。
func EnsureSeed() error {
	count, err := qCount(`SELECT COUNT(*) FROM sys_user`)
	if err != nil {
		return err
	}
	if count > 0 {
		return ensureFlowDefinitions()
	}
	// 角色
	roleIDs := map[string]int64{}
	for _, r := range seedRoles {
		if _, err := qExec(`INSERT INTO sys_role (name, code, parent_id, description, status) VALUES (?, ?, 0, ?, 1)`,
			r.Name, r.Code, r.Desc); err != nil {
			return err
		}
		row, err := qOne(`SELECT id FROM sys_role WHERE code = ?`, r.Code)
		if err != nil {
			return err
		}
		roleIDs[r.Code] = toInt(row["id"])
	}
	// 权限
	for _, p := range seedPermissions {
		if _, err := qExec(`
			INSERT INTO sys_permission (code, name, target_type, target_ref, data_scope, status)
			VALUES (?, ?, ?, ?, 'ALL', 1)`, p.Code, p.Name, p.TargetType, p.TargetRef); err != nil {
			return err
		}
	}
	perms, err := qList(`SELECT id, code FROM sys_permission`)
	if err != nil {
		return err
	}
	permIDByCode := map[string]any{}
	for _, p := range perms {
		permIDByCode[Str(p["code"])] = p["id"]
	}
	// 资源
	resIDs := map[string]int64{}
	for _, r := range seedResources {
		parentID := resIDs[r.Parent]
		if _, err := qExec(`
			INSERT INTO sys_resource (parent_id, name, code, permission_code, type, path, component, icon, sort_order, status)
			VALUES (?, ?, ?, ?, ?, ?, NULL, ?, ?, 1)`,
			parentID, r.Name, r.Code, r.PermCode, r.Type, r.Path, r.Icon, r.Sort); err != nil {
			return err
		}
		row, err := qOne(`SELECT id FROM sys_resource WHERE code = ?`, r.Code)
		if err != nil {
			return err
		}
		resIDs[r.Code] = toInt(row["id"])
	}
	// 用户
	for _, u := range seedUsers {
		if _, err := qExec(`
			INSERT INTO sys_user (username, password, real_name, actor_type, status)
			VALUES (?, ?, ?, 'HUMAN', 1)`, u.Username, HashPassword(u.Password), u.RealName); err != nil {
			return err
		}
		row, err := qOne(`SELECT id FROM sys_user WHERE username = ?`, u.Username)
		if err != nil {
			return err
		}
		uid := toInt(row["id"])
		if _, err := qExec(`INSERT INTO sys_user_role (user_id, role_id) VALUES (?, ?)`, uid, roleIDs[u.RoleCode]); err != nil {
			return err
		}
	}
	// 角色权限(admin 超管位由 GetPermissionCodes 代码层注入,不落数据)
	for roleCode, permCodes := range seedRolePermissions {
		roleID := roleIDs[roleCode]
		for _, pc := range permCodes {
			if _, err := qExec(`INSERT INTO sys_role_permission (role_id, permission_id) VALUES (?, ?)`,
				roleID, permIDByCode[pc]); err != nil {
				return err
			}
		}
	}
	if err := clan.SeedProtectEntries(); err != nil {
		return err
	}
	return ensureFlowDefinitions()
}

// ensureFlowDefinitions 从本体注册表 M6 流程定义导入(幂等)。
func ensureFlowDefinitions() error {
	reg := ontology.Load()
	for code, flow := range reg.Flows {
		if exists, err := qOne(`SELECT id FROM flow_definition WHERE code = ?`, code); err != nil {
			return err
		} else if exists != nil {
			continue
		}
		name, _ := flow["name"].(string)
		if name == "" {
			name = code
		}
		flowType, _ := flow["flowType"].(string)
		if flowType == "" {
			flowType = "APPROVAL"
		}
		triggerType := "MANUAL"
		triggerBehavior := ""
		if trigger, ok := flow["trigger"].(map[string]any); ok {
			if v, ok := trigger["triggerType"].(string); ok && v != "" {
				triggerType = v
			}
			if v, ok := trigger["behaviorRef"].(string); ok {
				triggerBehavior = v
			}
		}
		desc, _ := flow["description"].(string)
		nodeGraph := "null"
		if ng, ok := flow["nodeGraph"]; ok && ng != nil {
			raw, err := json.Marshal(ng)
			if err == nil {
				nodeGraph = string(raw)
			}
		}
		if _, err := qExec(`
			INSERT INTO flow_definition (code, name, flow_type, trigger_type, trigger_behavior, description, node_graph, version, status, created_by)
			VALUES (?, ?, ?, ?, ?, ?, ?, 1, 1, 1)`,
			code, name, flowType, triggerType, triggerBehavior, desc, nodeGraph); err != nil {
			return err
		}
	}
	return nil
}

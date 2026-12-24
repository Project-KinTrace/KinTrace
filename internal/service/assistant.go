// Package service —— AI 智能助理（v3 补齐：工作台业务问答与操作指引）。
//
// 口径：LLM 优先（管理控制台配置启用时，OpenAI 兼容协议），失败/未配置降级为
// 规则式应答（待办/客户/流程/指引，全部走既有只读查询）。
package service

import (
	"context"
	"fmt"
	"log"
	"strings"

	"gitcode.com/opic-ontology/opic-techbase/pkg/llmcfg"
)

// AssistantReply 助理应答。
type AssistantReply struct {
	Answer string   `json:"answer"`
	Hints  []string `json:"hints"`  // 建议追问
	Action string   `json:"action"` // 建议跳转路径(可空)
}

// AssistantChat 助理问答入口。accountID=0 → 首个启用账号;model 空 → 账号默认模型;
// temperature<=0 → 账号默认温度。LLM 失败/未配置一律降级规则应答。
func AssistantChat(uid int64, question string, accountID int64, model string, temperature float64) (*AssistantReply, error) {
	q := strings.TrimSpace(question)

	// LLM 优先（多供应商账号;系统提示词声明只读边界与角色）
	if acct := pickAccount(accountID); acct != nil {
		if model == "" {
			model = acct.DefaultModelResolve()
		}
		answer, err := llmcfg.ChatAccount(context.Background(), acct, model, temperature, []llmcfg.Message{
			{Role: "system", Content: "你是「脉迹 KinTrace」的 AI 智能助理。只回答与本系统相关的问题" +
				"（族谱成员/分支房派/字辈/导入审核/数据校验/五服九族/统计报表/成谱导出/待办与审批）。" +
				"你只能给出文字指引，不能执行任何写操作。" +
				"与系统无关的问题请礼貌拒绝。用中文简洁回答。"},
			{Role: "user", Content: q},
		})
		if err == nil {
			return &AssistantReply{Answer: answer, Hints: []string{"我有哪些待办？", "在册族谱有多少人？"}}, nil
		}
		log.Printf("[assistant] LLM(%s/%s) 调用失败,降级规则匹配: %v", acct.Name, model, err)
	} else if cfg := llmcfg.Current(); cfg != nil {
		// 兼容旧单行配置(未迁移成账号时)
		answer, err := llmcfg.Chat(context.Background(), cfg, []llmcfg.Message{
			{Role: "system", Content: "你是「脉迹 KinTrace」的 AI 智能助理。只回答与本系统相关的问题" +
				"（族谱成员/分支房派/字辈/导入审核/数据校验/五服九族/统计报表/成谱导出/待办与审批）。" +
				"你只能给出文字指引，不能执行任何写操作。" +
				"与系统无关的问题请礼貌拒绝。用中文简洁回答。"},
			{Role: "user", Content: q},
		})
		if err == nil {
			return &AssistantReply{Answer: answer, Hints: []string{"我有哪些待办？", "在册族谱有多少人？"}}, nil
		}
		log.Printf("[assistant] LLM 调用失败,降级规则匹配: %v", err)
	}

	lq := strings.ToLower(q)
	switch {
	case strings.Contains(q, "待办") || strings.Contains(lq, "todo"):
		tasks, err := WorkbenchTodo(uid, 1, 10)
		if err != nil {
			return nil, err
		}
		var b strings.Builder
		fmt.Fprintf(&b, "您当前有 %d 条待办任务。", tasks.Total)
		for i, t := range tasks.List {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&b, "\n%d. %s（%s，来自 %s）", i+1, t["activity_name"], t["customer_name"], t["applicant_name"])
		}
		if tasks.Total > 5 {
			fmt.Fprintf(&b, "\n……其余 %d 条请在「审批中心-我的待办」查看。", tasks.Total-5)
		}
		return &AssistantReply{Answer: b.String(), Action: "/workbench/todo",
			Hints: []string{"导入批次怎么审核？", "在册族谱有多少人？"}}, nil
	case strings.Contains(q, "人数") || strings.Contains(q, "人口") || strings.Contains(q, "多少") || strings.Contains(q, "统计"):
		row, err := qOne(`SELECT COUNT(*) AS n FROM person WHERE flag=1 AND archive_status='正常'`)
		if err != nil {
			return nil, err
		}
		return &AssistantReply{
			Answer: fmt.Sprintf("当前在册正常人员共 %d 人。可在「统计总览」查看世代分布、分支汇总与数据质量概况。", Int(row["n"])),
			Action: "/dashboard", Hints: []string{"我有哪些待办？", "数据校验怎么操作？"},
		}, nil
	case strings.Contains(q, "导入") || strings.Contains(q, "审核") || strings.Contains(q, "审批") || strings.Contains(q, "怎么操作") || strings.Contains(q, "如何"):
		return &AssistantReply{
			Answer: "导入审核指引：① 录入员在「批量录入与导入」上传 Excel/CSV，完成字段映射后保存草稿并提交；" +
				"② 族谱管理员在「导入批次审核」或「审批中心-我的待办」执行通过/驳回/退回；" +
				"③ 通过后系统按六维去重自动挂接父子与配偶关系并原子落库，行级失败不影响整批。" +
				"系统管理人员可从右上角进入「管理控制台」维护用户、角色与权限。",
			Action: "/import-audit", Hints: []string{"我有哪些待办？", "数据校验怎么操作？"},
		}, nil
	case strings.Contains(q, "校验") || strings.Contains(q, "质量") || strings.Contains(q, "修复") || strings.Contains(q, "五服"):
		return &AssistantReply{
			Answer: "数据治理指引：① 进入「数据校验中心」执行扫描，检出父子世代跨度异常、同世代重名、孤立人员等；" +
				"② 支持跨度修复、重名合并、孤立删除、忽略/确认，修复前自动快照并可回滚；" +
				"③ 「五服计算器」可按基准人计算九族亲属与五服丧服等级。",
			Action: "/quality", Hints: []string{"我有哪些待办？", "导入批次怎么审核？"},
		}, nil
	case strings.Contains(q, "流程") || strings.Contains(q, "节点"):
		return &AssistantReply{
			Answer: "导入审批流程（FLOW-IMPORT-APPROVAL）：保存草稿 → 提交审核 → 族谱管理员审批（通过/驳回/退回草稿）→ 通过后落库链 B-01~B-04 自动执行。" +
				"流程定义可在「管理控制台-流程管理」查看。",
			Action: "/flow/definitions", Hints: []string{"我有哪些待办？", "导入批次怎么审核？"},
		}, nil
	case strings.Contains(q, "管理台") || strings.Contains(q, "管理控制台") || strings.Contains(lq, "admin"):
		return &AssistantReply{
			Answer: "管理控制台（/admin）面向系统管理员：仪表盘、用户/角色/权限/资源管理、流程管理。" +
				"工作台右上角头像菜单可直达。界面采用原软件提取的宣纸米白 / 墨绿视觉体系。",
			Action: "/admin/dashboard", Hints: []string{"我有哪些待办？"},
		}, nil
	default:
		return &AssistantReply{
			Answer: "我是「脉迹 KinTrace」助理，可以帮您查询待办任务、在册人口、解释导入审核与数据校验流程、" +
				"指引五服计算与成谱导出。试试下方建议问题。",
			Hints: []string{"我有哪些待办？", "在册族谱有多少人？", "导入批次怎么审核？", "数据校验怎么操作？"},
		}, nil
	}
}

// pickAccount 选定供应商账号（accountID=0 → 首个启用账号;指定 id 须已启用）。
func pickAccount(accountID int64) *llmcfg.Account {
	accts := llmcfg.EnabledAccounts()
	if len(accts) == 0 {
		return nil
	}
	if accountID == 0 {
		return &accts[0]
	}
	for i := range accts {
		if accts[i].ID == accountID {
			return &accts[i]
		}
	}
	return nil
}

// AssistantModels 登录用户可选的模型清单（启用账号 × 模型目录）。
type AssistantModel struct {
	AccountID    int64    `json:"account_id"`
	AccountName  string   `json:"account_name"`
	Provider     string   `json:"provider"`
	Models       []string `json:"models"`
	DefaultModel string   `json:"default_model"`
}

// AssistantModelOptions 助理模型选择器数据源。
func AssistantModelOptions() []AssistantModel {
	accts := llmcfg.EnabledAccounts()
	out := make([]AssistantModel, 0, len(accts))
	for _, a := range accts {
		out = append(out, AssistantModel{
			AccountID: a.ID, AccountName: a.Name, Provider: a.Provider,
			Models: a.ModelList(), DefaultModel: a.DefaultModelResolve(),
		})
	}
	return out
}

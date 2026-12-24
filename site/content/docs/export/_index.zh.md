---
title: 成谱导出
linkTitle: 成谱导出
weight: 5
description: >-
  四版式 PDF、统一人物卡片契约与印刷参数。
---

## 四版式

| 版式 | 代码 | 说明 |
|---|---|---|
| 牒记式 | `card_flow` | 人物卡片流，按参考样式逐字段展示 |
| 欧式 | `european_grid` | 横格世系，每格一生平条目，男丁顶格金线标记 |
| 苏式竖排 | `su_vertical` | 竖排世系，右起向左读 |
| 宗法苏式 | `su_classic` | 男丁承轴、女眷附后，男主垂线与女眷挂线 |

## PDF 引擎

零依赖中文 PDF 引擎，嵌入思源宋体 SC TTF（Regular / Bold），使用 Type0 / Identity-H 字体编码，支持：

- 封面样式与落款（「脉迹 KinTrace · 敬制」）
- 前置谱序与后置页面
- 对开半叶与折痕
- 印刷参数（页边距、装订、字距等）
- 版面预估与方案 CRUD / 预览

## 统一人物卡片

`internal/service/clan/person_card.go` 定义 `PersonCard` / `personRef` 契约，`shortCode` 取唯一 ID 后 6 位，`BuildPersonCard(id)` 由 `father_code` / `grandfather_code` 精确解析关联亲属。

PDF 与网站详情共用同一契约与视觉风格：

- 宣纸米白底（`#FDFBF6`）、泥金细框（`#D8C18D`）
- 世代标签圆角底、右上唯一 ID
- 泥金左竖条高亮父 / 祖父行
- 事迹简介 / 生平、备注
- 虚线分隔 + 资料来源脚注
- 文本自动换行不截断

对应接口 `GET /api/clan/person-card/:id`（权限 `PERM-Q-PERSON-LIST`）。

## 全量齿录发布

除 PDF 成谱外，家谱资料站以 2,757 人全量静态 JSON 提供检索、四版式展示、世系树与关系图谱钻取，可参见家谱站仓库 `Project-KinTrace/docsite-jxgzluo`。

import { Button, Modal, Space, message } from 'antd'
import { UndoOutlined, StopOutlined } from '@ant-design/icons'
import { clanEntityApi, clanPersonApi } from '../../api/clan'
import { EntityCrudPage, StatusTag, useBranchOptions, type FieldDef, type EntityConfig } from './common'

const GENDERS = ['男', '女', '未知'].map((v) => ({ label: v, value: v }))
const PERSON_TYPES = ['主要男性', '主要女性', '配偶', '未婚女儿', '出嫁女儿', '招婿女儿'].map((v) => ({ label: v, value: v }))
const YES_NO = ['是', '否', '未知'].map((v) => ({ label: v, value: v }))
const RELIABILITY = ['高', '中', '低', '未知'].map((v) => ({ label: v, value: v }))
const ADOPTION = ['无', '过继', '领养', '兼祧'].map((v) => ({ label: v, value: v }))
const MARRIAGE = ['未婚', '已婚', '再婚', '离异', '丧偶'].map((v) => ({ label: v, value: v }))

export default function PersonMaintain() {
  const { options: branchOptions } = useBranchOptions()

  const fields: FieldDef[] = [
    { name: 'name', label: '姓名', required: true, placeholder: '必填' },
    { name: 'gender', label: '性别', type: 'select', options: GENDERS, required: true },
    { name: 'generation', label: '世代', type: 'number', required: true, placeholder: '正整数，如 12' },
    { name: 'personType', label: '人员类型', type: 'select', options: PERSON_TYPES, required: true },
    { name: 'branchId', label: '所属分支', type: 'branch', options: branchOptions },
    { name: 'genNameRel', label: '字辈关联' },
    { name: 'isAlive', label: '是否在世', type: 'select', options: YES_NO, required: true, defaultValue: '是' },
    { name: 'marriageType', label: '婚姻状况', type: 'select', options: MARRIAGE },
    { name: 'reliability', label: '资料可信度', type: 'select', options: RELIABILITY, required: true, defaultValue: '中' },
    { name: 'adoptionType', label: '过继类型', type: 'select', options: ADOPTION, required: true, defaultValue: '无' },
    { name: 'birthDate', label: '公历出生', type: 'date' },
    { name: 'deathDate', label: '公历死亡', type: 'date' },
    { name: 'lunarBirth', label: '农历出生' },
    { name: 'lunarDeath', label: '农历死亡' },
    { name: 'birthPlace', label: '出生地点' },
    { name: 'burialPlace', label: '葬地' },
    { name: 'zi', label: '字' },
    { name: 'hao', label: '号' },
    { name: 'biao', label: '表字' },
    { name: 'hui', label: '讳' },
    { name: 'kao', label: '谥号' },
    { name: 'bi', label: '笔名' },
    { name: 'formerName', label: '曾用名' },
    { name: 'rank', label: '排行', type: 'number' },
    { name: 'showInMain', label: '主页展示', type: 'switch', defaultValue: true },
    { name: 'sortOrder', label: '排序号', type: 'number' },
    { name: 'adoptionNote', label: '领养/过继说明' },
    { name: 'deathCause', label: '卒因' },
    { name: 'honor', label: '功名荣誉' },
    { name: 'contact', label: '联系方式' },
    { name: 'dataSource', label: '资料来源' },
    { name: 'biography', label: '事迹简介', type: 'textarea', span: 2 },
    { name: 'importantDates', label: '重要纪念日', type: 'textarea', span: 2 },
    { name: 'remark', label: '备注', type: 'textarea', span: 2 },
  ]

  const config: EntityConfig = {
    entity: 'person',
    title: '成员档案管理',
    subtitle: '维护人员基础档案；保存时自动执行 REF/INV 规则与子嗣数量联动；删除采用逻辑作废与引用保护',
    searchPlaceholder: '按姓名搜索',
    fields,
    defaultForm: { isAlive: '是', reliability: '中', adoptionType: '无', showInMain: true },
    columns: [
      { title: '姓名', dataIndex: 'name', width: 110, render: (v: string) => <b style={{ color: '#1F4433' }}>{v}</b> },
      { title: '世代', dataIndex: 'generation', width: 70, render: (v: number) => `${v}世` },
      { title: '性别', dataIndex: 'gender', width: 70, render: (v: string) => <StatusTag value={v} /> },
      { title: '人员类型', dataIndex: 'personType', width: 110 },
      { title: '分支', dataIndex: 'branchName', width: 100, render: (v: string) => v || '-' },
      { title: '在世', dataIndex: 'isAlive', width: 70, render: (v: string) => <StatusTag value={v} /> },
      { title: '子嗣数', dataIndex: 'childrenCount', width: 80, render: (v: number) => v ?? 0 },
      { title: '可信度', dataIndex: 'reliability', width: 80 },
      { title: '状态', dataIndex: 'archiveStatus', width: 90, render: (v: string) => <StatusTag value={v} /> },
    ],
    canDelete: (row) => row.archiveStatus !== '已作废',
    extraActions: (row, reload) => row.archiveStatus === '已作废' ? (
      <Button
        type="link" size="small" icon={<UndoOutlined />}
        onClick={() => Modal.confirm({
          title: `恢复人员「${row.name}」？`,
          content: '仅恢复人员主体，不自动恢复其关联关系与详情。',
          onOk: async () => {
            await clanPersonApi.restore(row.id)
            message.success('已恢复')
            reload()
          },
        })}
      >恢复</Button>
    ) : (
      <Button
        type="link" size="small" icon={<StopOutlined />}
        onClick={() => Modal.confirm({
          title: `作废人员「${row.name}」？`,
          content: '存在未解除引用时将被拒绝；作废后不计入统计与查询。',
          okButtonProps: { danger: true },
          onOk: async () => {
            await clanPersonApi.archive(row.id)
            message.success('已作废')
            reload()
          },
        })}
      >作废</Button>
    ),
  }

  return <EntityCrudPage config={config} />
}

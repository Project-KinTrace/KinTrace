import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Form, Input, InputNumber, Modal, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { PlusOutlined, DeleteOutlined, EditOutlined, ReloadOutlined } from '@ant-design/icons'
import { clanEntityApi, downloadBinary, type EntityPage } from '../../api/clan'
import { EntityCrudPage, PageHead, StatusTag, useBranchOptions, usePersonOptions, type EntityConfig, type FieldDef } from './common'

const YES_NO = ['是', '否', '未知'].map((v) => ({ label: v, value: v }))
const EVENT_TYPES = ['BIRTH', 'DEATH', 'MARRIAGE', 'DIVORCE', 'MOVE', 'STUDY', 'CAREER', 'HONOR', 'OTHER'].map((v) => ({ label: v, value: v }))

/** 分支房派管理 */
export function BranchPage() {
  const { options: branchOptions } = useBranchOptions()
  const { options: personOptions } = usePersonOptions()
  const fields: FieldDef[] = [
    { name: 'branchName', label: '分支名称', required: true },
    { name: 'parentBranchId', label: '上级分支', type: 'select', options: branchOptions },
    { name: 'branchType', label: '分支类型', defaultValue: 'branch', placeholder: 'branch / sub_branch' },
    { name: 'startPersonId', label: '起始人员', type: 'person', options: personOptions },
    { name: 'generationOffset', label: '世代偏移', type: 'number', defaultValue: 0 },
    { name: 'description', label: '说明', type: 'textarea', span: 2 },
  ]
  const config: EntityConfig = {
    entity: 'branch', title: '分支房派管理',
    subtitle: '维护宗族房派层级；存在子分支时禁止删除（R-03）',
    fields,
    columns: [
      { title: '分支名称', dataIndex: 'branchName', render: (v: string) => <b style={{ color: '#1F4433' }}>{v}</b> },
      { title: '上级分支', dataIndex: 'parentBranchName', render: (v: string) => v || '-' },
      { title: '类型', dataIndex: 'branchType', render: (v: string) => v || '-' },
      { title: '起始人员', dataIndex: 'startPersonName', render: (v: string) => v || '-' },
      { title: '世代偏移', dataIndex: 'generationOffset' },
      { title: '说明', dataIndex: 'description', render: (v: string) => v || '-' },
    ],
  }
  return <EntityCrudPage config={config} />
}

/** 字辈表管理（主从：genName） */
export function GenSetPage() {
  const [rows, setRows] = useState<any[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(10)
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState<any | null>(null)
  const [saving, setSaving] = useState(false)
  const [form] = Form.useForm()

  const load = useCallback(async (p = page, s = size) => {
    setLoading(true)
    try {
      const res: EntityPage = await clanEntityApi.list('gen_name_set', { page: p, size: s })
      setRows(res.list || [])
      setTotal(res.total || 0)
    } catch { /* ignore */ } finally { setLoading(false) }
  }, [page, size])

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ genName: [{ generation: 1, nameChar: '' }] })
    setOpen(true)
  }
  const openEdit = (row: any) => {
    setEditing(row)
    form.setFieldsValue({ ...row, genName: row.genName?.length ? row.genName : [] })
    setOpen(true)
  }
  const submit = async () => {
    try {
      const vals = await form.validateFields()
      if (editing) vals.id = editing.id
      setSaving(true)
      await clanEntityApi.save('gen_name_set', vals)
      message.success('字辈表已保存')
      setOpen(false)
      load()
    } catch { /* ignore */ } finally { setSaving(false) }
  }
  const doDelete = (row: any) => Modal.confirm({
    title: `删除字辈表「${row.name}」？`, okButtonProps: { danger: true },
    onOk: async () => { await clanEntityApi.remove('gen_name_set', row.id); message.success('已删除'); load() },
  })

  const columns: ColumnsType<any> = [
    { title: '字辈表名', dataIndex: 'name', render: (v: string) => <b style={{ color: '#1F4433' }}>{v}</b> },
    { title: '说明', dataIndex: 'description', render: (v: string) => v || '-' },
    {
      title: '字辈明细', dataIndex: 'genName',
      render: (v: any[]) => (
        <Space size={4} wrap>
          {(v || []).slice(0, 12).map((x, i) => <Tag key={i} className="clan-tag-gold">{x.generation}世·{x.nameChar}</Tag>)}
          {(v || []).length > 12 && <Tag>+{(v || []).length - 12}</Tag>}
        </Space>
      ),
    },
    {
      title: '操作', width: 140,
      render: (_, r) => (
        <Space size={4}>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(r)}>编辑</Button>
          <Button type="link" size="small" danger icon={<DeleteOutlined />} onClick={() => doDelete(r)}>删除</Button>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <PageHead title="字辈表管理" subtitle="主从维护字辈表与逐世代派语用字，世代须为正整数" />
      <Card>
        <Space style={{ marginBottom: 16 }}>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新增字辈表</Button>
          <Button icon={<ReloadOutlined />} onClick={() => load()}>刷新</Button>
        </Space>
        <Table rowKey="id" loading={loading} columns={columns} dataSource={rows} pagination={{
          current: page, pageSize: size, total, showTotal: (t) => `共 ${t} 条`,
          onChange: (p, s) => { setPage(p); setSize(s) },
        }} />
      </Card>
      <Modal title={editing ? '编辑字辈表' : '新增字辈表'} open={open} onCancel={() => setOpen(false)} onOk={submit}
        confirmLoading={saving} width={720} style={{ top: 20 }} styles={{ body: { maxHeight: '72vh', overflowY: 'auto' } }}>
        <Form form={form} layout="vertical" style={{ paddingTop: 12 }}>
          <Form.Item name="name" label="字辈表名称" rules={[{ required: true, message: '请输入名称' }]}>
            <Input placeholder="如：大宗字辈" />
          </Form.Item>
          <Form.Item name="description" label="说明"><Input.TextArea rows={2} /></Form.Item>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
            <b style={{ color: '#1F4433' }}>字辈明细（世代 → 用字）</b>
            <Button size="small" icon={<PlusOutlined />} onClick={() => form.setFieldsValue({
              genName: [...(form.getFieldValue('genName') || []), { generation: (form.getFieldValue('genName') || []).length + 1, nameChar: '' }],
            })}>添加行</Button>
          </div>
          <Form.List name="genName">
            {(subFields, { remove }) => subFields.map((sub) => (
              <Space key={sub.key} align="baseline" style={{ display: 'flex', marginBottom: 6 }}>
                <Form.Item {...sub} name={[sub.name, 'generation']} rules={[{ required: true, message: '世代必填' }]}>
                  <InputNumber min={1} placeholder="世代" style={{ width: 110 }} />
                </Form.Item>
                <Form.Item {...sub} name={[sub.name, 'nameChar']} rules={[{ required: true, message: '用字必填' }]}>
                  <Input placeholder="字辈用字" style={{ width: 160 }} />
                </Form.Item>
                <Button type="text" danger icon={<DeleteOutlined />} onClick={() => remove(sub.name)} />
              </Space>
            ))}
          </Form.List>
        </Form>
      </Modal>
    </div>
  )
}

/** 亲属关系管理 */
export function RelationPage() {
  const { options: personOptions } = usePersonOptions()
  const fields: FieldDef[] = [
    { name: 'relationType', label: '关系类型', type: 'select', required: true, options: ['父子', '父女', '母子', '母女', '配偶', '其他'].map((v) => ({ label: v, value: v })) },
    { name: 'person1Id', label: '关系人1', type: 'person', options: personOptions, required: true },
    { name: 'person2Id', label: '关系人2', type: 'person', options: personOptions, required: true },
    { name: 'relationSubtype', label: '关系子类', type: 'select', options: ['亲生', '过继', '领养', '兼祧', '配偶'].map((v) => ({ label: v, value: v })) },
    { name: 'belongFatherId', label: '所属父亲', type: 'person', options: personOptions },
    { name: 'remark', label: '备注', type: 'textarea', span: 2 },
  ]
  const config: EntityConfig = {
    entity: 'kinship', title: '亲属关系管理',
    subtitle: '维护父系/母系/配偶关系；保存后自动联动父辈子嗣数量，禁止自关系（INV-02）',
    fields,
    columns: [
      { title: '关系类型', dataIndex: 'relationType', render: (v: string) => <Tag color="green">{v}</Tag> },
      { title: '关系人1', dataIndex: 'person1Name', render: (v: any) => v || '-' },
      { title: '关系人2', dataIndex: 'person2Name', render: (v: any) => v || '-' },
      { title: '子类', dataIndex: 'relationSubtype', render: (v: string) => v || '-' },
      { title: '备注', dataIndex: 'remark', render: (v: string) => v || '-' },
    ],
  }
  return <EntityCrudPage config={config} />
}

/** 婚姻家庭管理（主从：familyChild） */
export function FamilyPage() {
  const { options: personOptions } = usePersonOptions()
  const [rows, setRows] = useState<any[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(10)
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState<any | null>(null)
  const [saving, setSaving] = useState(false)
  const [form] = Form.useForm()

  const load = useCallback(async (p = page, s = size) => {
    setLoading(true)
    try {
      const res: EntityPage = await clanEntityApi.list('family', { page: p, size: s })
      setRows(res.list || [])
      setTotal(res.total || 0)
    } catch { /* ignore */ } finally { setLoading(false) }
  }, [page, size])
  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null); form.resetFields()
    form.setFieldsValue({ isPrimary: true, isMatrilocal: false, familyChild: [] })
    setOpen(true)
  }
  const openEdit = (row: any) => {
    setEditing(row)
    form.setFieldsValue({ ...row, familyChild: row.familyChild || [] })
    setOpen(true)
  }
  const submit = async () => {
    try {
      const vals = await form.validateFields()
      if (editing) vals.id = editing.id
      setSaving(true)
      await clanEntityApi.save('family', vals)
      message.success('家庭档案已保存')
      setOpen(false); load()
    } catch { /* ignore */ } finally { setSaving(false) }
  }
  const doDelete = (row: any) => Modal.confirm({
    title: '删除该家庭档案？', okButtonProps: { danger: true },
    onOk: async () => { await clanEntityApi.remove('family', row.id); message.success('已删除'); load() },
  })

  const columns: ColumnsType<any> = [
    { title: '丈夫', dataIndex: 'husbandName', render: (v: any) => v || '-' },
    { title: '妻子', dataIndex: 'wifeName', render: (v: any) => v || '-' },
    { title: '结婚日期', dataIndex: 'marriageDate', render: (v: string) => v || '-' },
    { title: '主家庭', dataIndex: 'isPrimary', render: (v: boolean) => v ? <Tag color="green">是</Tag> : '-' },
    { title: '入赘', dataIndex: 'isMatrilocal', render: (v: boolean) => v ? <Tag color="gold">是</Tag> : '-' },
    { title: '子女数', dataIndex: 'familyChild', render: (v: any[]) => (v || []).length },
    {
      title: '操作', width: 140,
      render: (_, r) => (
        <Space size={4}>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(r)}>编辑</Button>
          <Button type="link" size="small" danger icon={<DeleteOutlined />} onClick={() => doDelete(r)}>删除</Button>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <PageHead title="婚姻家庭管理" subtitle="主从维护夫妻与子女关系（家庭子表 familyChild）" />
      <Card>
        <Space style={{ marginBottom: 16 }}>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新增家庭</Button>
          <Button icon={<ReloadOutlined />} onClick={() => load()}>刷新</Button>
        </Space>
        <Table rowKey="id" loading={loading} columns={columns} dataSource={rows} pagination={{
          current: page, pageSize: size, total, showTotal: (t) => `共 ${t} 条`,
          onChange: (p, s) => { setPage(p); setSize(s) },
        }} />
      </Card>
      <Modal title={editing ? '编辑家庭档案' : '新增家庭档案'} open={open} onCancel={() => setOpen(false)} onOk={submit}
        confirmLoading={saving} width={760} style={{ top: 20 }} styles={{ body: { maxHeight: '72vh', overflowY: 'auto' } }}>
        <Form form={form} layout="vertical" style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0 16px', paddingTop: 12 }}>
          <Form.Item name="husbandId" label="丈夫" rules={[{ required: true, message: '请选择丈夫' }]}>
            <Select showSearch optionFilterProp="label" options={personOptions} placeholder="选择丈夫" />
          </Form.Item>
          <Form.Item name="wifeId" label="妻子">
            <Select showSearch allowClear optionFilterProp="label" options={personOptions} placeholder="选择妻子" />
          </Form.Item>
          <Form.Item name="marriageDate" label="结婚日期"><Input placeholder="YYYY-MM-DD" /></Form.Item>
          <Form.Item name="marriagePlace" label="结婚地点"><Input /></Form.Item>
          <Form.Item name="divorceDate" label="离异日期"><Input placeholder="YYYY-MM-DD" /></Form.Item>
          <Form.Item name="spouseLabel" label="配偶称谓"><Input /></Form.Item>
          <Form.Item name="isPrimary" label="主家庭"><Select options={[{ label: '是', value: true }, { label: '否', value: false }]} /></Form.Item>
          <Form.Item name="isMatrilocal" label="是否入赘"><Select options={[{ label: '是', value: true }, { label: '否', value: false }]} /></Form.Item>
          <Form.Item name="remark" label="备注" style={{ gridColumn: "span 2" }}><Input.TextArea rows={2} /></Form.Item>
        </Form>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
          <b style={{ color: '#1F4433' }}>家庭子女</b>
          <Button size="small" icon={<PlusOutlined />} onClick={() => form.setFieldsValue({
            familyChild: [...(form.getFieldValue('familyChild') || []), { childOrder: (form.getFieldValue('familyChild') || []).length + 1, relationshipType: '亲生' }],
          })}>添加子女</Button>
        </div>
        <Form.List name="familyChild">
          {(subFields, { remove }) => subFields.map((sub) => (
            <Space key={sub.key} align="baseline" style={{ display: 'flex', marginBottom: 6 }}>
              <Form.Item {...sub} name={[sub.name, 'childId']} rules={[{ required: true, message: '选择子女' }]}>
                <Select showSearch optionFilterProp="label" options={personOptions} placeholder="选择子女" style={{ width: 220 }} />
              </Form.Item>
              <Form.Item {...sub} name={[sub.name, 'childOrder']}>
                <InputNumber min={0} placeholder="排行" style={{ width: 90 }} />
              </Form.Item>
              <Form.Item {...sub} name={[sub.name, 'relationshipType']} rules={[{ required: true }]}>
                <Select style={{ width: 120 }} options={['亲生', '过继', '领养', '兼祧'].map((v) => ({ label: v, value: v }))} />
              </Form.Item>
              <Button type="text" danger icon={<DeleteOutlined />} onClick={() => remove(sub.name)} />
            </Space>
          ))}
        </Form.List>
      </Modal>
    </div>
  )
}

/** 女儿详情管理 */
export function DaughterPage() {
  const { options: personOptions } = usePersonOptions()
  const fields: FieldDef[] = [
    { name: 'personId', label: '关联女儿', type: 'person', options: personOptions, required: true },
    { name: 'marryOutTime', label: '出嫁时间' },
    { name: 'husbandName', label: '夫君姓名' },
    { name: 'husbandAddr', label: '夫家地址' },
    { name: 'husbandFather', label: '夫家父亲' },
    { name: 'husbandContact', label: '夫家联系' },
    { name: 'childrenNames', label: '子女姓名', type: 'textarea', span: 2 },
  ]
  const config: EntityConfig = {
    entity: 'daughter_detail', title: '女儿详情管理',
    subtitle: '女儿详情单源维护（出嫁/夫家/子女信息），一名女儿仅一条详情',
    fields,
    columns: [
      { title: '女儿', dataIndex: 'personName', render: (v: any) => v || '-' },
      { title: '出嫁时间', dataIndex: 'marryOutTime', render: (v: string) => v || '-' },
      { title: '夫君姓名', dataIndex: 'husbandName', render: (v: string) => v || '-' },
      { title: '夫家地址', dataIndex: 'husbandAddr', render: (v: string) => v || '-' },
      { title: '子女姓名', dataIndex: 'childrenNames', render: (v: string) => v || '-' },
    ],
  }
  return <EntityCrudPage config={config} />
}

/** 人生事件管理 */
export function EventPage() {
  const { options: personOptions } = usePersonOptions()
  const fields: FieldDef[] = [
    { name: 'eventType', label: '事件类型', type: 'select', options: EVENT_TYPES, required: true },
    { name: 'personId', label: '关联人员', type: 'person', options: personOptions },
    { name: 'familyId', label: '关联家庭ID', type: 'number' },
    { name: 'eventDate', label: '公历日期', type: 'date' },
    { name: 'lunarDate', label: '农历日期' },
    { name: 'eventPlace', label: '事件地点' },
    { name: 'description', label: '事件描述', type: 'textarea', span: 2 },
    { name: 'remark', label: '备注', type: 'textarea', span: 2 },
  ]
  const config: EntityConfig = {
    entity: 'life_event', title: '人生事件管理',
    subtitle: '出生/婚嫁/迁徙/功名等人生事件；须至少归属人员或家庭之一（INV-04）',
    fields,
    columns: [
      { title: '事件类型', dataIndex: 'eventType', render: (v: string) => <Tag color="blue">{v}</Tag> },
      { title: '关联人员', dataIndex: 'personName', render: (v: any) => v || '-' },
      { title: '公历日期', dataIndex: 'eventDate', render: (v: string) => v || '-' },
      { title: '农历日期', dataIndex: 'lunarDate', render: (v: string) => v || '-' },
      { title: '地点', dataIndex: 'eventPlace', render: (v: string) => v || '-' },
      { title: '描述', dataIndex: 'description', render: (v: string) => v || '-' },
    ],
  }
  return <EntityCrudPage config={config} />
}

/** 替换词条管理 */
export function ReplacePage() {
  const fields: FieldDef[] = [
    { name: 'originalWord', label: '原词', required: true, placeholder: '如：鍾' },
    { name: 'targetWord', label: '目标词', required: true, placeholder: '如：钟' },
    { name: 'isProtect', label: '系统保护词条', type: 'switch', defaultValue: false, help: '保护词条只读不可删除，仅预置' },
    { name: 'remark', label: '备注', span: 2 },
  ]
  const config: EntityConfig = {
    entity: 'replace_entry', title: '词条管理',
    subtitle: '导入与数据清洗时的异构字/异体字替换词典；预置保护词条只读',
    fields,
    columns: [
      { title: '原词', dataIndex: 'originalWord', render: (v: string) => <b>{v}</b> },
      { title: '目标词', dataIndex: 'targetWord', render: (v: string) => <b style={{ color: '#1F4433' }}>{v}</b> },
      { title: '保护', dataIndex: 'isProtect', render: (v: boolean) => v ? <Tag className="clan-tag-gold">系统保护</Tag> : <Tag>用户词条</Tag> },
      { title: '备注', dataIndex: 'remark', render: (v: string) => v || '-' },
    ],
    canDelete: (row) => !row.isProtect,
  }
  return <EntityCrudPage config={config} />
}

/** 成谱设置与导出（项目档案 + PDF/Excel 导出） */
export function ProjectPage() {
  const [form] = Form.useForm()
  const [proj, setProj] = useState<any | null>(null)
  const [saving, setSaving] = useState(false)
  const [includeUnmarriedDaughter, setIncludeUnmarriedDaughter] = useState(true)
  const load = async () => {
    try {
      const res: EntityPage = await clanEntityApi.list('project_meta', { size: 10 })
      const first = res.list?.[0]
      setProj(first || null)
      form.setFieldsValue(first || {})
    } catch { /* ignore */ }
  }
  useEffect(() => { load() }, [])

  const submit = async () => {
    try {
      const vals = await form.validateFields()
      if (proj) vals.id = proj.id
      setSaving(true)
      await clanEntityApi.save('project_meta', vals)
      message.success('项目档案已保存')
      load()
    } catch { /* ignore */ } finally { setSaving(false) }
  }

  const doPdf = async () => {
    try {
      await downloadBinary('/api/clan/export/family-pdf', { includeUnmarriedDaughter }, '族谱导出.pdf')
      message.success('PDF 族谱已生成')
    } catch (e: any) { message.error(e.message || '导出失败') }
  }
  const doExcel = async () => {
    try {
      await downloadBinary('/api/clan/export/person-data?format=csv', { scope: 'all' }, '族谱人员导出.csv')
      message.success('CSV 人员数据已导出')
    } catch (e: any) { message.error(e.message || '导出失败') }
  }

  return (
    <div>
      <PageHead title="成谱设置与导出" subtitle="维护宗族项目档案，生成内嵌中文字体的 PDF 族谱与结构化人员数据" />
      <Card title="项目档案" style={{ marginBottom: 16 }}>
        <Form form={form} layout="vertical" style={{ maxWidth: 680 }}>
          <Form.Item name="projectName" label="族谱名称" rules={[{ required: true, message: '请输入族谱名称' }]}>
            <Input placeholder="如：罗氏宗族世系谱" />
          </Form.Item>
          <Form.Item name="hallName" label="堂号"><Input placeholder="如：敦本堂" /></Form.Item>
          <Form.Item name="description" label="族谱简介"><Input.TextArea rows={3} /></Form.Item>
          <Form.Item name="icon" label="图标标识"><Input /></Form.Item>
          <Button type="primary" loading={saving} onClick={submit}>保存项目档案</Button>
        </Form>
      </Card>
      <Card title="成谱导出">
        <Space direction="vertical" size={12} style={{ width: '100%' }}>
          <Space>
            <span>包含未婚女儿：</span>
            <Select value={includeUnmarriedDaughter} onChange={setIncludeUnmarriedDaughter}
              options={[{ label: '是', value: true }, { label: '否', value: false }]} style={{ width: 90 }} />
          </Space>
          <Space wrap>
            <Button type="primary" onClick={doPdf}>生成族谱 PDF</Button>
            <Button onClick={doExcel}>导出人员 CSV</Button>
          </Space>
          <div style={{ color: '#6B6B6B', fontSize: 13 }}>
            PDF 使用零外部依赖的中文嵌入字体引擎生成，含项目档案与在册成员名录；CSV 带 UTF-8 BOM，可直接用 Excel 打开。
          </div>
        </Space>
      </Card>
    </div>
  )
}

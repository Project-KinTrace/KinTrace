import { useCallback, useEffect, useMemo, useState } from 'react'
import { Button, Card, DatePicker, Form, Input, InputNumber, Modal, Select, Space, Switch, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { PlusOutlined, ReloadOutlined, EditOutlined, DeleteOutlined, SearchOutlined } from '@ant-design/icons'
import dayjs from 'dayjs'
import { clanEntityApi, clanPersonApi, type EntityPage } from '../../api/clan'

export function PageHead({ title, subtitle, extra }: { title: string; subtitle?: string; extra?: React.ReactNode }) {
  return (
    <div className="clan-page-head">
      <div>
        <h2>{title}</h2>
        <div className="clan-gold-rule" />
        {subtitle && <p className="clan-subtitle" style={{ marginTop: 6 }}>{subtitle}</p>}
      </div>
      {extra && <Space wrap>{extra}</Space>}
    </div>
  )
}

export type FieldType = 'text' | 'number' | 'select' | 'date' | 'switch' | 'textarea' | 'person' | 'branch'

export interface FieldDef {
  name: string
  label: string
  type?: FieldType
  options?: { label: string; value: any }[]
  required?: boolean
  placeholder?: string
  span?: number
  defaultValue?: any
  help?: string
}

export interface EntityConfig {
  entity: string
  title: string
  subtitle?: string
  columns: ColumnsType<any>
  fields: FieldDef[]
  searchPlaceholder?: string
  searchKey?: string
  extraQuery?: Record<string, unknown>
  defaultForm?: Record<string, any>
  canDelete?: (row: any) => boolean
  extraActions?: (row: any, reload: () => void) => React.ReactNode
  toolbarExtra?: (reload: () => void, selected: any[]) => React.ReactNode
  rowSelection?: boolean
}

/** 人员下拉选项（全量在册人员，带姓名/世代/性别/唯一ID尾号消歧） */
export function usePersonOptions() {
  const [options, setOptions] = useState<{ label: string; value: number }[]>([])
  const load = useCallback(async (keyword?: string) => {
    try {
      const rows = await clanPersonApi.options(keyword, 5000)
      const nameCount: Record<string, number> = {}
      for (const r of rows || []) nameCount[r.name] = (nameCount[r.name] || 0) + 1
      setOptions((rows || []).map((r: any) => {
        const dup = (nameCount[r.name] || 0) > 1
        const uid = r.uniqueCode ? String(r.uniqueCode).slice(-4) : ''
        const extra = dup ? `·${uid || '#' + r.id}` : ''
        return {
          label: `${r.name}（${r.generation}世·${r.gender}${extra}）`,
          value: r.id,
        }
      }))
    } catch {
      /* 拦截器提示 */
    }
  }, [])
  useEffect(() => { load() }, [load])
  return { options, reload: load }
}

/** 分支下拉选项 */
export function useBranchOptions() {
  const [options, setOptions] = useState<{ label: string; value: number }[]>([])
  const load = useCallback(async () => {
    try {
      const res = await clanEntityApi.list('branch', { size: 200 })
      setOptions((res.list || []).map((r: any) => ({
        label: r.branchName,
        value: r.id,
      })))
    } catch {
      /* ignore */
    }
  }, [])
  useEffect(() => { load() }, [load])
  return { options, reload: load }
}

/** 动态字段表单（Modal 内） */
export function DynamicFormFields({
  fields,
  personOptions,
  branchOptions,
}: {
  fields: FieldDef[]
  personOptions: { label: string; value: number }[]
  branchOptions: { label: string; value: number }[]
}) {
  return (
    <>
      {fields.map((f) => {
        const rules = f.required ? [{ required: true, message: `请输入${f.label}` }] : undefined
        const opts = f.options || (f.type === 'person' ? personOptions : f.type === 'branch' ? branchOptions : [])
        let control: React.ReactNode
        switch (f.type) {
          case 'number':
            control = <InputNumber min={0} style={{ width: '100%' }} placeholder={f.placeholder} />
            break
          case 'select':
          case 'person':
          case 'branch':
            control = (
              <Select
                allowClear={!f.required}
                showSearch
                optionFilterProp="label"
                options={opts}
                placeholder={f.placeholder || `请选择${f.label}`}
              />
            )
            break
          case 'date':
            control = <DatePicker style={{ width: '100%' }} placeholder={f.placeholder || `选择${f.label}`} />
            break
          case 'switch':
            control = <Switch />
            break
          case 'textarea':
            control = <Input.TextArea rows={3} placeholder={f.placeholder} />
            break
          default:
            control = <Input placeholder={f.placeholder || `请输入${f.label}`} />
        }
        return (
          <Form.Item
            key={f.name}
            name={f.name}
            label={f.label}
            rules={rules}
            valuePropName={f.type === 'switch' ? 'checked' : 'value'}
            extra={f.help}
            style={{ gridColumn: `span ${f.span || 1}` }}
          >
            {control}
          </Form.Item>
        )
      })}
    </>
  )
}

/** 通用实体 CRUD 页 */
export function EntityCrudPage({ config }: { config: EntityConfig }) {
  const [rows, setRows] = useState<any[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(10)
  const [keyword, setKeyword] = useState('')
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState<any | null>(null)
  const [saving, setSaving] = useState(false)
  const [selected, setSelected] = useState<any[]>([])
  const [form] = Form.useForm()
  const { options: personOptions } = usePersonOptions()
  const { options: branchOptions } = useBranchOptions()

  const load = useCallback(async (p = page, s = size, kw = keyword) => {
    setLoading(true)
    try {
      const res: EntityPage = await clanEntityApi.list(config.entity, {
        page: p,
        size: s,
        ...(kw ? { [config.searchKey || 'keyword']: kw } : {}),
        ...(config.extraQuery || {}),
      })
      setRows(res.list || [])
      setTotal(res.total || 0)
    } catch {
      /* 拦截器提示 */
    } finally {
      setLoading(false)
    }
  }, [config.entity, config.searchKey, config.extraQuery, page, size, keyword])

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    const init: Record<string, any> = { ...(config.defaultForm || {}) }
    for (const f of config.fields) {
      if (f.defaultValue !== undefined && init[f.name] === undefined) init[f.name] = f.defaultValue
      if (f.type === 'switch' && init[f.name] === undefined) init[f.name] = false
    }
    form.setFieldsValue(init)
    setOpen(true)
  }

  const openEdit = (row: any) => {
    setEditing(row)
    const init: Record<string, any> = { ...row }
    for (const f of config.fields) {
      if (f.type === 'date' && init[f.name]) init[f.name] = dayjs(init[f.name])
      if (f.type === 'switch') init[f.name] = !!init[f.name]
    }
    form.setFieldsValue(init)
    setOpen(true)
  }

  const submit = async () => {
    try {
      const vals = await form.validateFields()
      const body: Record<string, any> = {}
      for (const [k, v] of Object.entries(vals)) {
        if (v === undefined || v === null || v === '') continue
        body[k] = dayjs.isDayjs(v) ? v.format('YYYY-MM-DD') : v
      }
      if (editing) body.id = editing.id
      setSaving(true)
      await clanEntityApi.save(config.entity, body)
      message.success('保存成功')
      setOpen(false)
      load()
    } catch {
      /* 拦截器提示 */
    } finally {
      setSaving(false)
    }
  }

  const doDelete = (row: any) => {
    Modal.confirm({
      title: `确认删除「${row.branchName || row.name || row.issueName || row.originalWord || row.eventType || '记录'}」？`,
      content: '删除将执行业务引用保护校验，被引用时可能无法删除。',
      okText: '确认删除',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: async () => {
        await clanEntityApi.remove(config.entity, row.id)
        message.success('删除成功')
        load()
      },
    })
  }

  const columns = useMemo<ColumnsType<any>>(() => [
    ...config.columns,
    {
      title: '操作',
      key: '__op',
      fixed: 'right',
      width: 160,
      render: (_, row) => (
        <Space size={4}>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(row)}>编辑</Button>
          {(!config.canDelete || config.canDelete(row)) && (
            <Button type="link" size="small" danger icon={<DeleteOutlined />} onClick={() => doDelete(row)}>删除</Button>
          )}
          {config.extraActions?.(row, () => load())}
        </Space>
      ),
    },
  ], [config, load])

  return (
    <div>
      <PageHead title={config.title} subtitle={config.subtitle} />
      <Card>
        <Space style={{ marginBottom: 16 }} wrap>
          <Input.Search
            allowClear
            placeholder={config.searchPlaceholder || '按名称/关键字搜索'}
            style={{ width: 260 }}
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
            onSearch={(v) => { setKeyword(v); setPage(1); load(1, size, v) }}
            prefix={<SearchOutlined />}
          />
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新增</Button>
          <Button icon={<ReloadOutlined />} onClick={() => load()}>刷新</Button>
          {config.toolbarExtra?.(() => load(), selected)}
        </Space>
        <Table
          rowKey="id"
          size="middle"
          loading={loading}
          columns={columns}
          dataSource={rows}
          rowSelection={config.rowSelection ? { selectedRowKeys: selected.map((r) => r.id), onChange: (_, s) => setSelected(s) } : undefined}
          scroll={{ x: 'max-content' }}
          pagination={{
            current: page,
            pageSize: size,
            total,
            showSizeChanger: true,
            pageSizeOptions: [10, 20, 50, 100],
            showTotal: (t) => `共 ${t} 条`,
            onChange: (p, s) => { setPage(p); setSize(s) },
          }}
        />
      </Card>

      <Modal
        title={editing ? `编辑 · ${config.title}` : `新增 · ${config.title}`}
        open={open}
        onCancel={() => setOpen(false)}
        onOk={submit}
        confirmLoading={saving}
        width={760}
        style={{ top: 20 }}
        styles={{ body: { maxHeight: '72vh', overflowY: 'auto' } }}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0 16px', paddingTop: 12 }}>
          <DynamicFormFields fields={config.fields} personOptions={personOptions} branchOptions={branchOptions} />
        </Form>
      </Modal>
    </div>
  )
}

export function StatusTag({ value }: { value?: string }) {
  if (!value) return <Tag>-</Tag>
  const map: Record<string, string> = {
    '正常': 'green', '已作废': 'default', '待处理': 'processing', '已修复': 'success',
    '已忽略': 'default', '已确认': 'warning', '硬错': 'red', '待判': 'orange', '噪音': 'default',
    '草稿': 'default', '待审核': 'processing', '已通过': 'success', '已驳回': 'error',
    '男': 'blue', '女': 'magenta',
  }
  return <Tag color={map[value] || 'geekblue'}>{value}</Tag>
}

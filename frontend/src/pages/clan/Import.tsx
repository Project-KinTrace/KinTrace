import { useCallback, useEffect, useState } from 'react'
import { Alert, Button, Card, Col, Form, Input, Modal, Row, Select, Space, Steps, Table, Upload, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { InboxOutlined, ReloadOutlined, SendOutlined, UndoOutlined, CheckCircleOutlined, CloseCircleOutlined } from '@ant-design/icons'
import * as XLSX from 'xlsx'
import { clanEntityApi, clanImportApi, clanWorkbenchApi, type EntityPage } from '../../api/clan'
import { PageHead, StatusTag } from './common'

/** 批量录入与导入：上传 Excel/CSV → 字段映射 → 保存草稿 → 提交审核 */
export function ImportPage() {
  const [current, setCurrent] = useState(0)
  const [batchName, setBatchName] = useState('')
  const [fileName, setFileName] = useState('')
  const [headers, setHeaders] = useState<string[]>([])
  const [rows, setRows] = useState<string[][]>([])
  const [mapping, setMapping] = useState<Record<string, string>>({})
  const [fieldOptions, setFieldOptions] = useState<{ label: string; value: string }[]>([])
  const [saving, setSaving] = useState(false)
  const [batches, setBatches] = useState<any[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(10)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    clanImportApi.fieldOptions().then(setFieldOptions).catch(() => {})
  }, [])

  const loadBatches = useCallback(async (p = page, s = size) => {
    setLoading(true)
    try {
      const res: EntityPage = await clanEntityApi.list('import_batch', { page: p, size: s })
      setBatches(res.list || [])
      setTotal(res.total || 0)
    } catch { /* ignore */ } finally { setLoading(false) }
  }, [page, size])
  useEffect(() => { loadBatches() }, [loadBatches])

  const parseFile = async (file: File) => {
    try {
      const buf = await file.arrayBuffer()
      const wb = XLSX.read(buf, { type: 'array' })
      const ws = wb.Sheets[wb.SheetNames[0]]
      const matrix = XLSX.utils.sheet_to_json<any[]>(ws, { header: 1, defval: '', raw: false })
      if (!matrix.length) { message.error('文件内容为空'); return false }
      const hs = (matrix[0] || []).map((x: any) => String(x ?? '').trim())
      const rs = matrix.slice(1).map((r: any[]) => (r || []).map((c: any) => String(c ?? '').trim()))
      setHeaders(hs)
      setRows(rs)
      setFileName(file.name)
      if (!batchName) setBatchName(file.name.replace(/\.(xlsx|xls|csv)$/i, ''))
      const prev = await clanImportApi.preview(hs, rs.slice(0, 5))
      setMapping(prev?.suggestedMapping || {})
      setCurrent(1)
      return false
    } catch (e: any) {
      message.error(`解析文件失败：${e.message || e}`)
      return false
    }
  }

  const doSaveDraft = async () => {
    if (!mapping['姓名'] || !mapping['世代'] || !mapping['性别']) {
      message.warning('字段映射必须包含「姓名」「世代」「性别」三项必填字段')
      return
    }
    setSaving(true)
    try {
      const res = await clanImportApi.saveDraft({ batchName, sourceFile: fileName, headers, rows, mapping })
      message.success(`草稿已保存（批次 ${res.batchNo}），共 ${rows.length} 行`)
      setCurrent(2)
      loadBatches()
    } catch { /* ignore */ } finally { setSaving(false) }
  }

  const doSubmit = async (id: number) => {
    await clanImportApi.submit(id)
    message.success('已提交审核，等待族谱管理员审批')
    loadBatches()
  }
  const doWithdraw = (id: number) => Modal.confirm({
    title: '撤回该导入批次？', content: '撤回后批次回到草稿状态，可修改或重新提交。',
    onOk: async () => { await clanImportApi.withdraw(id); message.success('已撤回'); loadBatches() },
  })

  const batchColumns: ColumnsType<any> = [
    { title: '批次编号', dataIndex: 'batchNo', width: 120 },
    { title: '批次名称', dataIndex: 'batchName', render: (v: string) => <b style={{ color: '#1F4433' }}>{v}</b> },
    { title: '来源文件', dataIndex: 'sourceFile', render: (v: string) => v || '手工录入' },
    { title: '状态', dataIndex: 'batchStatus', width: 100, render: (v: string) => <StatusTag value={v} /> },
    { title: '总行数', dataIndex: 'totalRows', width: 80 },
    { title: '预计新增', dataIndex: 'plannedNew', width: 90 },
    { title: '新增', dataIndex: 'importedCount', width: 70, render: (v: number) => <span style={{ color: '#2E7D32' }}>{v ?? 0}</span> },
    { title: '跳过', dataIndex: 'skippedCount', width: 70 },
    { title: '失败', dataIndex: 'failedCount', width: 70, render: (v: number) => <span style={{ color: v ? '#A94442' : undefined }}>{v ?? 0}</span> },
    { title: '审核意见', dataIndex: 'auditOpinion', render: (v: string) => v || '-' },
    {
      title: '操作', width: 150, fixed: 'right',
      render: (_, r) => (
        <Space size={4}>
          {r.batchStatus === '草稿' && <Button type="link" size="small" icon={<SendOutlined />} onClick={() => doSubmit(r.id)}>提交审核</Button>}
          {r.batchStatus === '待审核' && <Button type="link" size="small" icon={<UndoOutlined />} onClick={() => doWithdraw(r.id)}>撤回</Button>}
        </Space>
      ),
    },
  ]

  return (
    <div>
      <PageHead
        title="批量录入与导入"
        subtitle="Excel/CSV 字段映射 → 六维去重 → 草稿提交 → 管理员审批通过后原子落库；行级失败不回滚整批"
        extra={<Button icon={<ReloadOutlined />} onClick={() => loadBatches()}>刷新批次</Button>}
      />

      <Card style={{ marginBottom: 16 }}>
        <Steps current={current} items={[
          { title: '上传表格', description: '选择 Excel / CSV' },
          { title: '字段映射', description: '对应标准字段' },
          { title: '保存并提交', description: '进入审批流程' },
        ]} />
        <div style={{ marginTop: 20 }}>
          {current === 0 && (
            <div style={{ maxWidth: 620 }}>
              <Form.Item label="批次名称"><Input value={batchName} onChange={(e) => setBatchName(e.target.value)} placeholder="如：罗氏第01批导入" /></Form.Item>
              <Upload.Dragger accept=".xlsx,.xls,.csv" showUploadList={false} beforeUpload={parseFile}>
                <p className="ant-upload-drag-icon"><InboxOutlined /></p>
                <p className="ant-upload-text">点击或拖拽 Excel / CSV 文件到此处</p>
                <p className="ant-upload-hint">首行须为表头；支持中文列名自动建议映射（姓名、世代、性别、父亲、母亲、配偶、出生日期等）</p>
              </Upload.Dragger>
            </div>
          )}
          {current === 1 && (
            <div>
              <Alert type="info" showIcon style={{ marginBottom: 14 }}
                message={`已解析 ${fileName}：${headers.length} 列 / ${rows.length} 行`}
                description="请确认每列表头对应的标准字段；「姓名」「世代」「性别」为必填映射（R-02）。" />
              <Row gutter={[12, 10]}>
                {headers.map((h) => (
                  <Col xs={24} sm={12} md={8} key={h}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <span style={{ minWidth: 90, textAlign: 'right', color: '#6B6B6B' }}>{h} →</span>
                      <Select style={{ flex: 1 }} allowClear placeholder="不导入该列"
                        value={mapping[h]} onChange={(v) => setMapping({ ...mapping, [h]: v })}
                        options={fieldOptions} />
                    </div>
                  </Col>
                ))}
              </Row>
              <Table size="small" style={{ marginTop: 16 }} rowKey={(_, i) => String(i)}
                pagination={false} scroll={{ x: 'max-content' }}
                columns={headers.map((h) => ({ title: h, dataIndex: h }))}
                dataSource={rows.slice(0, 6).map((r) => {
                  const o: Record<string, string> = {}
                  headers.forEach((h, i) => { o[h] = r[i] || '' })
                  return o
                })} />
              <Space style={{ marginTop: 16 }}>
                <Button onClick={() => setCurrent(0)}>重新上传</Button>
                <Button type="primary" loading={saving} onClick={doSaveDraft}>保存草稿</Button>
              </Space>
            </div>
          )}
          {current === 2 && (
            <div style={{ textAlign: 'center', padding: '24px 0' }}>
              <CheckCircleOutlined style={{ fontSize: 48, color: '#2E7D32' }} />
              <h3 style={{ color: '#1F4433', marginTop: 12 }}>导入草稿已保存</h3>
              <p style={{ color: '#6B6B6B' }}>请在下方批次列表中点击「提交审核」，由族谱管理员审批后正式落库。</p>
              <Button onClick={() => { setCurrent(0); setHeaders([]); setRows([]); setMapping({}); setBatchName(''); setFileName('') }}>继续导入下一批</Button>
            </div>
          )}
        </div>
      </Card>

      <Card title="导入批次列表">
        <Table rowKey="id" size="middle" loading={loading} columns={batchColumns} dataSource={batches}
          scroll={{ x: 'max-content' }}
          pagination={{
            current: page, pageSize: size, total, showSizeChanger: true,
            showTotal: (t) => `共 ${t} 批`, onChange: (p, s) => { setPage(p); setSize(s) },
          }} />
      </Card>
    </div>
  )
}

/** 导入批次审核：基于 M6 FLOW-IMPORT-APPROVAL 审批中心待办 */
export function ImportAuditPage() {
  const [todos, setTodos] = useState<any[]>([])
  const [batches, setBatches] = useState<any[]>([])
  const [loading, setLoading] = useState(false)
  const [current, setCurrent] = useState<any | null>(null)
  const [comment, setComment] = useState('')
  const [acting, setActing] = useState(false)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const [t, b] = await Promise.all([
        clanWorkbenchApi.todo({ size: 100 }),
        clanEntityApi.list('import_batch', { size: 100 }),
      ])
      setTodos(t.list || [])
      setBatches(b.list || [])
    } catch { /* ignore */ } finally { setLoading(false) }
  }, [])
  useEffect(() => { load() }, [load])

  const act = async (action: 'approve' | 'reject' | 'return') => {
    if (!current) return
    setActing(true)
    try {
      if (action === 'approve') await clanWorkbenchApi.approve(current.id, comment)
      else if (action === 'reject') await clanWorkbenchApi.reject(current.id, comment)
      else await clanWorkbenchApi.returnTask(current.id, comment)
      message.success(action === 'approve' ? '审批通过，数据已落库' : action === 'reject' ? '已驳回' : '已退回草稿')
      setCurrent(null); setComment(''); load()
    } catch { /* ignore */ } finally { setActing(false) }
  }

  const todoColumns: ColumnsType<any> = [
    { title: '批次名称', dataIndex: 'customer_name', render: (v: string) => <b style={{ color: '#1F4433' }}>{v}</b> },
    { title: '审批节点', dataIndex: 'activity_name' },
    { title: '提交人', dataIndex: 'applicant_name', render: (v: string) => v || '-' },
    { title: '提交时间', dataIndex: 'started_at', render: (v: string) => v || '-' },
    {
      title: '操作', width: 100,
      render: (_, r) => <Button type="primary" size="small" onClick={() => { setCurrent(r); setComment('') }}>审核</Button>,
    },
  ]
  const batchColumns: ColumnsType<any> = [
    { title: '批次编号', dataIndex: 'batchNo', width: 120 },
    { title: '批次名称', dataIndex: 'batchName' },
    { title: '状态', dataIndex: 'batchStatus', width: 100, render: (v: string) => <StatusTag value={v} /> },
    { title: '新增', dataIndex: 'importedCount', width: 70 },
    { title: '跳过', dataIndex: 'skippedCount', width: 70 },
    { title: '失败', dataIndex: 'failedCount', width: 70 },
    { title: '审核意见', dataIndex: 'auditOpinion', render: (v: string) => v || '-' },
  ]

  return (
    <div>
      <PageHead title="导入批次审核" subtitle="审核待入库批次；通过后执行六维去重、父子/配偶自动挂接与原子落库" />
      <Card title={`待我审核（${todos.length}）`} style={{ marginBottom: 16 }}>
        <Table rowKey="id" size="middle" loading={loading} columns={todoColumns} dataSource={todos} pagination={false} />
      </Card>
      <Card title="全部导入批次">
        <Table rowKey="id" size="middle" loading={loading} columns={batchColumns} dataSource={batches} pagination={{ pageSize: 10 }} />
      </Card>
      <Modal title="导入批次审核" open={!!current} onCancel={() => setCurrent(null)}
        footer={
          <Space>
            <Button danger loading={acting} onClick={() => act('reject')}>驳回</Button>
            <Button loading={acting} onClick={() => act('return')}>退回草稿</Button>
            <Button type="primary" loading={acting} onClick={() => act('approve')}>通过并入库</Button>
          </Space>
        }>
        <p style={{ color: '#6B6B6B' }}>
          批次：{current?.customer_name || '-'} · 节点：{current?.activity_name}
        </p>
        <Input.TextArea rows={3} value={comment} onChange={(e) => setComment(e.target.value)} placeholder="审核意见（可空）" />
      </Modal>
    </div>
  )
}

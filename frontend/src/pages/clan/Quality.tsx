import { useCallback, useEffect, useState } from 'react'
import { Alert, Button, Card, Input, InputNumber, Modal, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { ReloadOutlined, SearchOutlined, UndoOutlined, CheckOutlined, CloseOutlined } from '@ant-design/icons'
import { clanEntityApi, clanQualityApi, type EntityPage } from '../../api/clan'
import { PageHead, StatusTag, usePersonOptions } from './common'

export default function QualityPage() {
  const [issues, setIssues] = useState<any[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(20)
  const [loading, setLoading] = useState(false)
  const [scanResult, setScanResult] = useState<any>(null)
  const [selected, setSelected] = useState<any[]>([])
  const [filter, setFilter] = useState<Record<string, any>>({})
  const [mergeOpen, setMergeOpen] = useState<any | null>(null)
  const [mainId, setMainId] = useState<number>()
  const [subId, setSubId] = useState<number>()
  const [reason, setReason] = useState('')
  const { options: personOptions } = usePersonOptions()

  const load = useCallback(async (p = page, s = size, f = filter) => {
    setLoading(true)
    try {
      const res: EntityPage = await clanEntityApi.list('quality_issue', { page: p, size: s, ...f })
      setIssues(res.list || [])
      setTotal(res.total || 0)
    } catch { /* ignore */ } finally { setLoading(false) }
  }, [page, size, filter])
  useEffect(() => { load() }, [load])

  const doScan = async () => {
    const res = await clanQualityApi.scan()
    setScanResult(res)
    message.success('校验扫描完成')
    load()
  }

  const doFixSpan = (all: boolean) => Modal.confirm({
    title: all ? '一键修复全部父子世代跨度异常？' : '修复所选世代跨度异常？',
    content: '修复前自动保存快照，可通过「回滚上次修复」恢复。',
    onOk: async () => {
      const res = await clanQualityApi.fixSpan({ all, issueIds: all ? undefined : selected.map((x) => x.id) })
      message.success(`已修复 ${res.fixed ?? 0} 项`)
      load()
    },
  })

  const doRollback = () => Modal.confirm({
    title: '回滚上次数据修复？', content: '将恢复最近一次修复操作的快照。',
    onOk: async () => { await clanQualityApi.rollback(); message.success('已回滚'); load() },
  })

  const openMerge = (row: any) => {
    let ids: number[] = []
    try { ids = JSON.parse(row.personIdsJson || '[]') } catch { /* ignore */ }
    setMainId(ids[0])
    setSubId(ids[1])
    setMergeOpen(row)
  }

  const doMerge = async () => {
    if (!mainId || !subId) { message.warning('请选择主记录与次记录'); return }
    await clanQualityApi.merge({ mainId, subId, issueIds: mergeOpen ? [mergeOpen.id] : [] })
    message.success('人员已合并，次记录作废并迁移引用')
    setMergeOpen(null); load()
  }

  const doDeleteOrphan = (row: any) => Modal.confirm({
    title: '删除孤立人员？', content: '将逻辑作废该孤立人员并标记问题已修复。',
    okButtonProps: { danger: true },
    onOk: async () => {
      let ids: number[] = []
      try { ids = JSON.parse(row.personIdsJson || '[]') } catch { /* ignore */ }
      await clanQualityApi.deleteOrphan({ personId: ids[0], issueIds: [row.id] })
      message.success('孤立人员已删除'); load()
    },
  })

  const doStatus = (row: any, target: string) => {
    const ok = async () => {
      await clanQualityApi.setStatus(row.id, target, reason)
      message.success('状态已更新'); load()
    }
    if (target === 'ignore' || target === 'confirm') {
      Modal.confirm({
        title: `${target === 'ignore' ? '忽略' : '确认'}该问题？`,
        content: <Input placeholder="处理说明（可空）" value={reason} onChange={(e) => setReason(e.target.value)} />,
        onOk: ok,
      })
    } else ok()
  }

  const columns: ColumnsType<any> = [
    { title: 'ID', dataIndex: 'id', width: 65 },
    { title: '严重度', dataIndex: 'severity', width: 85, render: (v: string) => <StatusTag value={v} /> },
    { title: '问题类型', dataIndex: 'issueName', width: 160 },
    { title: '分类', dataIndex: 'category', width: 90 },
    { title: '问题描述', dataIndex: 'issueDesc', render: (v: string) => v || '-' },
    { title: '修复建议', dataIndex: 'suggestion', render: (v: string) => v || '-' },
    { title: '状态', dataIndex: 'handleStatus', width: 100, render: (v: string) => <StatusTag value={v} /> },
    {
      title: '操作', width: 260, fixed: 'right',
      render: (_, r) => (
        <Space size={2} wrap>
          {r.checkCode === 'SPAN_PARENT_GEN' && r.handleStatus === '待处理' && (
            <Button type="link" size="small" icon={<CheckOutlined />} onClick={() => doFixSpan(false)}>修复</Button>
          )}
          {r.checkCode === 'DUP_SAME_GEN' && r.handleStatus === '待处理' && (
            <Button type="link" size="small" onClick={() => openMerge(r)}>合并</Button>
          )}
          {r.checkCode === 'ORPHAN' && r.handleStatus === '待处理' && (
            <Button type="link" size="small" danger onClick={() => doDeleteOrphan(r)}>删除孤立</Button>
          )}
          {r.handleStatus === '待处理' && (
            <>
              <Button type="link" size="small" onClick={() => doStatus(r, 'confirm')}>确认</Button>
              <Button type="link" size="small" onClick={() => doStatus(r, 'ignore')}>忽略</Button>
            </>
          )}
          {r.handleStatus === '已忽略' && <Button type="link" size="small" onClick={() => doStatus(r, 'unignore')}>取消忽略</Button>}
          {r.handleStatus === '已确认' && <Button type="link" size="small" onClick={() => doStatus(r, 'unconfirm')}>取消确认</Button>}
        </Space>
      ),
    },
  ]

  return (
    <div>
      <PageHead
        title="数据校验中心"
        subtitle="扫描世代跨度、同世代重名、孤立人员等质量问题；修复前自动快照，支持回滚"
        extra={
          <>
            <Button type="primary" onClick={doScan}>执行校验扫描</Button>
            <Button icon={<UndoOutlined />} onClick={doRollback}>回滚上次修复</Button>
            <Button icon={<ReloadOutlined />} onClick={() => load()}>刷新</Button>
          </>
        }
      />
      {scanResult && (
        <Alert type="success" showIcon style={{ marginBottom: 14 }}
          message={`扫描完成（批次 ${scanResult.scanBatchNo}）：跨度异常 ${scanResult.spanCount ?? 0} · 同世代重名 ${scanResult.dupCount ?? 0} · 孤立人员 ${scanResult.orphanCount ?? 0}`} />
      )}
      <Card>
        <Space style={{ marginBottom: 16 }} wrap>
          <Input.Search allowClear prefix={<SearchOutlined />} placeholder="按问题名称/描述搜索" style={{ width: 240 }}
            value={filter.keyword || ''} onChange={(e) => setFilter({ ...filter, keyword: e.target.value })}
            onSearch={() => { setPage(1); load(1, size, filter) }} />
          <Select allowClear placeholder="问题代码" style={{ width: 180 }}
            options={[
              { label: '父子世代跨度异常', value: 'SPAN_PARENT_GEN' },
              { label: '同世代重名', value: 'DUP_SAME_GEN' },
              { label: '孤立人员', value: 'ORPHAN' },
              { label: '硬错待处理', value: 'HARD_UNRESOLVED' },
            ]}
            value={filter.checkCode} onChange={(v) => { const f = { ...filter, checkCode: v }; setFilter(f); setPage(1); load(1, size, f) }} />
          <Select allowClear placeholder="处理状态" style={{ width: 130 }}
            options={['待处理', '已忽略', '已确认', '已修复'].map((v) => ({ label: v, value: v }))}
            value={filter.handleStatus} onChange={(v) => { const f = { ...filter, handleStatus: v }; setFilter(f); setPage(1); load(1, size, f) }} />
          <Button icon={<CloseOutlined />} onClick={() => { setFilter({}); setPage(1); load(1, size, {}) }}>重置</Button>
          {selected.length > 0 && (
            <Button type="primary" onClick={() => doFixSpan(false)}>修复所选（{selected.length}）</Button>
          )}
          <Button onClick={() => doFixSpan(true)}>一键修复全部跨度异常</Button>
        </Space>
        <Table
          rowKey="id" size="middle" loading={loading} columns={columns} dataSource={issues}
          rowSelection={{ selectedRowKeys: selected.map((x) => x.id), onChange: (_, s) => setSelected(s) }}
          scroll={{ x: 'max-content' }}
          pagination={{
            current: page, pageSize: size, total, showSizeChanger: true,
            showTotal: (t) => `共 ${t} 条`, onChange: (p, s) => { setPage(p); setSize(s) },
          }}
        />
      </Card>

      <Modal title="合并重名人员" open={!!mergeOpen} onCancel={() => setMergeOpen(null)} onOk={doMerge}>
        <p style={{ color: '#6B6B6B' }}>{mergeOpen?.issueDesc}</p>
        <div style={{ marginBottom: 12 }}>
          <div style={{ marginBottom: 4 }}>主记录（保留，优先）</div>
          <Select style={{ width: '100%' }} showSearch optionFilterProp="label" options={personOptions} value={mainId} onChange={setMainId} />
        </div>
        <div>
          <div style={{ marginBottom: 4 }}>次记录（作废，引用迁移至主记录）</div>
          <Select style={{ width: '100%' }} showSearch optionFilterProp="label" options={personOptions} value={subId} onChange={setSubId} />
        </div>
      </Modal>
    </div>
  )
}

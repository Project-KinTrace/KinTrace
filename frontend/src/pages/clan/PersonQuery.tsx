import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Col, Drawer, Input, Row, Select, Table, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { DownloadOutlined, ReloadOutlined, SearchOutlined, EyeOutlined } from '@ant-design/icons'
import * as XLSX from 'xlsx'
import { clanPersonApi, clanReportApi, clanToolApi, type EntityPage, type PersonCardData } from '../../api/clan'
import { PageHead, StatusTag, useBranchOptions } from './common'
import PersonCard from './PersonCard'

export default function PersonQuery() {
  const [rows, setRows] = useState<any[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(20)
  const [loading, setLoading] = useState(false)
  const [filters, setFilters] = useState<Record<string, any>>({})
  const [card, setCard] = useState<PersonCardData | null>(null)
  const [exporting, setExporting] = useState(false)
  const { options: branchOptions } = useBranchOptions()

  const load = useCallback(async (p = page, s = size, f = filters) => {
    setLoading(true)
    try {
      const params: Record<string, any> = { page: p, size: s, ...f }
      if (params.keyword !== undefined) {
        params.name = params.keyword
        delete params.keyword
      }
      if (params.generation !== undefined && params.generation !== '') {
        params.generationFrom = params.generation
        params.generationTo = params.generation
        delete params.generation
      }
      const res: EntityPage = await clanReportApi.person(params)
      setRows(res.list || [])
      setTotal(res.total || 0)
    } catch {
      /* 拦截器提示 */
    } finally {
      setLoading(false)
    }
  }, [page, size, filters])

  useEffect(() => { load() }, [load])

  const openDetail = async (id: number) => {
    try {
      const c = await clanPersonApi.card(id)
      setCard(c)
    } catch {
      /* ignore */
    }
  }

  const exportXlsx = async () => {
    setExporting(true)
    try {
      const res = await clanToolApi.exportPersonData({ scope: 'all' })
      const ws = XLSX.utils.json_to_sheet(res.rows || [])
      const wb = XLSX.utils.book_new()
      XLSX.utils.book_append_sheet(wb, ws, '族谱成员')
      XLSX.writeFile(wb, '族谱成员导出.xlsx')
      message.success(`已导出 ${(res.rows || []).length} 条成员记录`)
    } catch {
      /* 拦截器提示 */
    } finally {
      setExporting(false)
    }
  }

  const columns: ColumnsType<any> = [
    { title: 'ID', dataIndex: 'id', width: 70, sorter: (a, b) => a.id - b.id },
    { title: '姓名', dataIndex: 'name', width: 120, fixed: 'left', render: (v, r) => <b style={{ color: '#1F4433' }}>{v}</b> },
    { title: '世代', dataIndex: 'generation', width: 75, render: (v, r) => r.generationLabel || (v ? `${v}世` : '-') },
    { title: '性别', dataIndex: 'gender', width: 70, render: (v) => <StatusTag value={v} /> },
    { title: '人员类型', dataIndex: 'personType', width: 110 },
    { title: '分支', dataIndex: 'branchName', width: 110, render: (v) => v || '-' },
    { title: '是否在世', dataIndex: 'isAlive', width: 80, render: (v) => <StatusTag value={v} /> },
    { title: '公历出生', dataIndex: 'birthDate', width: 110, render: (v) => v || '-' },
    { title: '公历死亡', dataIndex: 'deathDate', width: 110, render: (v) => v || '-' },
    { title: '唯一ID', dataIndex: 'uniqueCode', width: 175, render: (v) => v ? <span style={{ fontFamily: 'monospace', fontSize: 12, color: '#6B6B6B' }}>{v}</span> : '-' },
    {
      title: '原谱', dataIndex: 'photoPath', width: 70,
      render: (v: string) => v ? <a href={v} target="_blank" rel="noreferrer" title="查看原谱照片"><img src={v} alt="原谱" style={{ width: 36, height: 46, objectFit: 'cover', border: '1px solid #E8E4D9', borderRadius: 3 }} /></a> : '-',
    },
    {
      title: '操作', key: 'op', width: 90, fixed: 'right',
      render: (_, r) => <Button type="link" size="small" icon={<EyeOutlined />} onClick={() => openDetail(r.id)}>详情</Button>,
    },
  ]

  return (
    <div>
      <PageHead
        title="族谱成员查询"
        subtitle="REP-01 · 全量正常在册人员检索（逻辑作废人员不计入）"
        extra={
          <>
            <Button icon={<ReloadOutlined />} onClick={() => load()}>刷新</Button>
            <Button type="primary" icon={<DownloadOutlined />} loading={exporting} onClick={exportXlsx}>导出 Excel</Button>
          </>
        }
      />
      <Card>
        <Row gutter={[12, 12]} style={{ marginBottom: 16 }}>
          <Col xs={24} sm={8} md={6}>
            <Input.Search
              allowClear
              prefix={<SearchOutlined />}
              placeholder="姓名 / 字 / 号 关键字"
              value={filters.keyword || ''}
              onChange={(e) => setFilters({ ...filters, keyword: e.target.value })}
              onSearch={() => { setPage(1); load(1, size, filters) }}
            />
          </Col>
          <Col xs={12} sm={4} md={4}>
            <Select
              allowClear placeholder="性别" style={{ width: '100%' }}
              options={['男', '女', '未知'].map((v) => ({ label: v, value: v }))}
              value={filters.gender}
              onChange={(v) => { const f = { ...filters, gender: v }; setFilters(f); setPage(1); load(1, size, f) }}
            />
          </Col>
          <Col xs={12} sm={4} md={4}>
            <Input
              type="number" min={1} placeholder="世代，如 3"
              value={filters.generation}
              onChange={(e) => setFilters({ ...filters, generation: e.target.value })}
              onPressEnter={() => { setPage(1); load(1, size, filters) }}
            />
          </Col>
          <Col xs={12} sm={4} md={4}>
            <Select
              allowClear placeholder="分支房派" style={{ width: '100%' }}
              options={branchOptions}
              value={filters.branchId}
              onChange={(v) => { const f = { ...filters, branchId: v }; setFilters(f); setPage(1); load(1, size, f) }}
            />
          </Col>
          <Col xs={12} sm={4} md={4}>
            <Select
              allowClear placeholder="人员类型" style={{ width: '100%' }}
              options={['主要男性', '主要女性', '配偶', '未婚女儿', '出嫁女儿', '招婿女儿'].map((v) => ({ label: v, value: v }))}
              value={filters.personType}
              onChange={(v) => { const f = { ...filters, personType: v }; setFilters(f); setPage(1); load(1, size, f) }}
            />
          </Col>
          <Col xs={12} sm={4} md={2}>
            <Button block onClick={() => { setFilters({}); setPage(1); load(1, size, {}) }}>重置</Button>
          </Col>
        </Row>
        <Table
          rowKey="id" size="middle" loading={loading} columns={columns} dataSource={rows}
          scroll={{ x: 'max-content' }}
          pagination={{
            current: page, pageSize: size, total, showSizeChanger: true,
            pageSizeOptions: [10, 20, 50, 100], showTotal: (t) => `共 ${t} 人`,
            onChange: (p, s) => { setPage(p); setSize(s) },
          }}
        />
      </Card>

      <Drawer title={card ? `${card.name} · 人物卡片` : '人物卡片'} open={!!card} onClose={() => setCard(null)} width={680}>
        {card && (
          <div>
            <PersonCard card={card} onSelect={openDetail} />
            {card.photoPath && (
              <div style={{ marginTop: 16, textAlign: 'center', background: '#F5F2EB', padding: 12, borderRadius: 8 }}>
                <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 8 }}>原谱影像（点击放大）</div>
                <a href={card.photoPath} target="_blank" rel="noreferrer">
                  <img src={card.photoPath} alt="原谱照片" style={{ maxWidth: '100%', maxHeight: 340, borderRadius: 4, border: '1px solid #E8E4D9' }} />
                </a>
              </div>
            )}
            {card.originRecordId && (
              <div style={{ marginTop: 12, fontSize: 12, color: '#8B857D' }}>
                OCR 转录溯源：
                <a href={`/md/pages/${String(card.originRecordId).split(':')[0]}`} target="_blank" rel="noreferrer">
                  {card.originRecordId}
                </a>
              </div>
            )}
            <div style={{ marginTop: 12, fontSize: 12, color: '#8B857D' }}>
              {card.branchName && <span>分支：{card.branchName}　</span>}
              {card.reliability && <span>可信度：{card.reliability}　</span>}
              {card.childrenCount > 0 && <span>子嗣：{card.childrenCount}　</span>}
              {card.descendantCount > 0 && <span>后代：{card.descendantCount}</span>}
            </div>
          </div>
        )}
      </Drawer>
    </div>
  )
}

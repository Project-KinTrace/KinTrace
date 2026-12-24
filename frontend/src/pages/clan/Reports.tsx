import { useEffect, useState } from 'react'
import { Alert, Button, Card, Col, Empty, Row, Select, Space, Switch, Table, Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { CalculatorOutlined } from '@ant-design/icons'
import { clanReportApi, clanToolApi, type EntityPage } from '../../api/clan'
import { PageHead, StatusTag, usePersonOptions } from './common'

/** 五服计算器 */
export function KinshipCalcPage() {
  const { options: personOptions } = usePersonOptions()
  const [basePersonId, setBasePersonId] = useState<number>()
  const [includeMaternal, setIncludeMaternal] = useState(true)
  const [result, setResult] = useState<any>(null)
  const [loading, setLoading] = useState(false)

  const calc = async () => {
    if (!basePersonId) return
    setLoading(true)
    try {
      const r = await clanToolApi.kinshipCalculate(basePersonId, includeMaternal)
      setResult(r)
    } catch { /* ignore */ } finally { setLoading(false) }
  }

  const jiuzuColumns: ColumnsType<any> = [
    { title: '称谓', dataIndex: 'title', width: 120, render: (v: string) => <b style={{ color: '#1F4433' }}>{v}</b> },
    { title: '关系', dataIndex: 'relation', width: 110 },
    { title: '姓名', dataIndex: 'name', width: 120 },
    { title: '世代', dataIndex: 'generation', width: 80 },
    { title: '追溯路径', dataIndex: 'path' },
  ]

  return (
    <div>
      <PageHead title="五服计算器" subtitle="按基准人计算九族亲属与五服丧服等级（含/不含母系）" />
      <Card style={{ marginBottom: 16 }}>
        <Space wrap size={16}>
          <span>基准人：</span>
          <Select showSearch allowClear optionFilterProp="label" placeholder="选择基准人"
            style={{ width: 260 }} options={personOptions} value={basePersonId} onChange={setBasePersonId} />
          <span>包含母系：</span>
          <Switch checked={includeMaternal} onChange={setIncludeMaternal} />
          <Button type="primary" icon={<CalculatorOutlined />} loading={loading} onClick={calc}>计算五服九族</Button>
        </Space>
      </Card>
      {result && (
        <>
          <Alert type="info" showIcon style={{ marginBottom: 16 }}
            message={`基准人：${result.basePerson?.name}（第 ${result.basePerson?.generation} 世 · ${result.basePerson?.gender}）`}
            description={(result.paths || []).join('；') || '无异常提示'} />
          <Row gutter={[16, 16]}>
            <Col xs={24} lg={12}>
              <Card title="九族亲属">
                <Table rowKey={(_, i) => String(i)} size="small" pagination={false} columns={jiuzuColumns} dataSource={result.jiuzu || []} scroll={{ x: 'max-content' }} />
              </Card>
            </Col>
            <Col xs={24} lg={12}>
              <Card title="五服等级">
                <Space direction="vertical" style={{ width: '100%' }} size={10}>
                  {(result.wufu || []).map((w: any, i: number) => (
                    <div key={i} style={{ borderLeft: '3px solid #E6C96A', padding: '6px 12px', background: '#FBF9F5' }}>
                      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                        <b style={{ color: '#1F4433' }}>{w.level}</b>
                        <Tag color={(w.matched || []).length ? 'green' : 'default'}>{w.matched?.length || 0} 人</Tag>
                      </div>
                      <div style={{ fontSize: 12, color: '#6B6B6B', marginTop: 4 }}>适用：{w.titles}</div>
                      {(w.matched || []).length > 0 && (
                        <div style={{ fontSize: 13, marginTop: 4 }}>
                          {(w.matched || []).map((m: any, j: number) => `${m.title}·${m.name}`).join('、')}
                        </div>
                      )}
                    </div>
                  ))}
                </Space>
              </Card>
            </Col>
          </Row>
        </>
      )}
    </div>
  )
}

/** 分支人口汇总报表 REP-03 */
export function BranchStatsPage() {
  const [rows, setRows] = useState<any[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(20)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    setLoading(true)
    clanReportApi.branchStats({ page, size }).then((r: EntityPage) => {
      setRows(r.list || []); setTotal(r.total || 0)
    }).catch(() => {}).finally(() => setLoading(false))
  }, [page, size])

  const columns: ColumnsType<any> = [
    { title: '分支名称', dataIndex: 'branchName', render: (v: string) => <b style={{ color: '#1F4433' }}>{v}</b> },
    { title: '上级分支', dataIndex: 'parentBranchName', render: (v: string) => v || '-' },
    { title: '起始人员', dataIndex: 'startPersonName', render: (v: string) => v || '-' },
    { title: '总人数', dataIndex: 'totalCount', sorter: (a, b) => a.totalCount - b.totalCount },
    { title: '男', dataIndex: 'maleCount' },
    { title: '女', dataIndex: 'femaleCount' },
    { title: '在世', dataIndex: 'aliveCount' },
    { title: '已故', dataIndex: 'deadCount' },
    { title: '世代区间', key: 'span', render: (_, r) => r.minGeneration ? `${r.minGeneration} ~ ${r.maxGeneration}世` : '-' },
  ]
  const max = Math.max(1, ...rows.map((r) => r.totalCount || 0))

  return (
    <div>
      <PageHead title="分支人口汇总报表" subtitle="REP-03 · 按房派统计在册人口、性别、在世状态及世代区间" />
      <Card style={{ marginBottom: 16 }} title="各分支人口对比">
        {rows.length === 0 ? <Empty description="暂无分支数据" /> : (
          <Space direction="vertical" style={{ width: '100%' }} size={10}>
            {rows.map((r) => (
              <div key={r.id} style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                <span style={{ width: 110, textAlign: 'right', color: '#363636' }}>{r.branchName}</span>
                <div style={{ flex: 1, background: '#F0EDE7', borderRadius: 6, height: 22, overflow: 'hidden' }}>
                  <div style={{ width: `${Math.max(4, (r.totalCount / max) * 100)}%`, height: '100%', background: 'linear-gradient(90deg, #1F4433, #2D5E48)', borderRight: '3px solid #E6C96A' }} />
                </div>
                <span style={{ width: 45, fontWeight: 600, color: '#1F4433' }}>{r.totalCount}</span>
              </div>
            ))}
          </Space>
        )}
      </Card>
      <Card>
        <Table rowKey="id" size="middle" loading={loading} columns={columns} dataSource={rows}
          pagination={{ current: page, pageSize: size, total, showTotal: (t) => `共 ${t} 个分支`, onChange: (p, s) => { setPage(p); setSize(s) } }} />
      </Card>
    </div>
  )
}

/** 校验问题分布报表 REP-04 */
export function IssueStatsPage() {
  const [rows, setRows] = useState<any[]>([])
  useEffect(() => {
    clanReportApi.issueStats().then(setRows).catch(() => {})
  }, [])

  const columns: ColumnsType<any> = [
    { title: '问题代码', dataIndex: 'checkCode', width: 180 },
    { title: '问题名称', dataIndex: 'issueName', render: (v: string) => <b>{v}</b> },
    { title: '严重度', dataIndex: 'severity', width: 90, render: (v: string) => <StatusTag value={v} /> },
    { title: '总数', dataIndex: 'totalCount', width: 80 },
    { title: '待处理', dataIndex: 'pendingCount', width: 80, render: (v: number) => <span style={{ color: v ? '#A94442' : undefined, fontWeight: 600 }}>{v}</span> },
    { title: '已忽略', dataIndex: 'ignoredCount', width: 80 },
    { title: '已确认', dataIndex: 'confirmedCount', width: 80 },
    { title: '已修复', dataIndex: 'fixedCount', width: 80, render: (v: number) => <span style={{ color: '#2E7D32' }}>{v}</span> },
  ]

  return (
    <div>
      <PageHead title="校验问题分布报表" subtitle="REP-04 · 按校验规则汇总问题总量与处理状态分布" />
      <Card>
        <Table rowKey="checkCode" size="middle" columns={columns} dataSource={rows} pagination={false} />
      </Card>
    </div>
  )
}

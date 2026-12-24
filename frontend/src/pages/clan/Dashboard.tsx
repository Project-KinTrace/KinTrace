import { useEffect, useRef, useState } from 'react'
import { Card, Col, Row, Space, Tag, Button, Spin, Empty } from 'antd'
import { useNavigate } from 'react-router-dom'
import {
  TeamOutlined, ApartmentOutlined, OrderedListOutlined, SafetyCertificateOutlined,
  CloudUploadOutlined, NodeIndexOutlined, BookOutlined, SearchOutlined,
} from '@ant-design/icons'
import { clanReportApi } from '../../api/clan'
import { PageHead } from './common'

export default function Dashboard() {
  const [overview, setOverview] = useState<any>(null)
  const [genStats, setGenStats] = useState<any[]>([])
  const [issueStats, setIssueStats] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const genRef = useRef<HTMLDivElement>(null)
  const navigate = useNavigate()

  useEffect(() => {
    Promise.all([
      clanReportApi.overview(),
      clanReportApi.genStats(),
      clanReportApi.issueStats(),
    ]).then(([o, g, i]) => {
      setOverview(o || {})
      setGenStats(g || [])
      setIssueStats(i || [])
    }).catch(() => {}).finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    if (genRef.current && genStats.length > 12) {
      // 世代较多时自动滚动到人口峰值附近
      const peak = genStats.reduce((best, g, i) => (g.totalCount > (genStats[best]?.totalCount || 0) ? i : best), 0)
      genRef.current.scrollLeft = Math.max(0, peak * 50 - genRef.current.clientWidth / 2)
    }
  }, [genStats])

  const statCards = [
    { label: '在册总人数', value: overview?.totalPersons ?? 0, icon: <TeamOutlined />, to: '/person/query' },
    { label: '在世 / 已故', value: `${overview?.aliveCount ?? 0} / ${overview?.deadCount ?? 0}`, icon: <BookOutlined />, to: '/report/branch' },
    { label: '男 / 女', value: `${overview?.maleCount ?? 0} / ${overview?.femaleCount ?? 0}`, icon: <TeamOutlined />, to: '/person/query' },
    { label: '分支房派', value: overview?.branchCount ?? 0, icon: <ApartmentOutlined />, to: '/branch' },
    { label: '已录世代', value: overview?.generationCount ?? 0, icon: <OrderedListOutlined />, to: '/genset' },
    { label: '待处理校验问题', value: issueStats.reduce((s: number, x: any) => s + (x.pendingCount || 0), 0), icon: <SafetyCertificateOutlined />, to: '/quality' },
  ]

  const maxGen = Math.max(1, ...genStats.map((g) => g.totalCount || 0))
  const quickLinks = [
    { title: '族谱成员查询', desc: '按姓名、世代、分支、性别检索在册成员', icon: <SearchOutlined />, to: '/person/query' },
    { title: '批量录入与导入', desc: 'Excel 字段映射、六维去重、草稿提交审核', icon: <CloudUploadOutlined />, to: '/import' },
    { title: '导入批次审核', desc: '审批通过、驳回或退回导入批次', icon: <SafetyCertificateOutlined />, to: '/import-audit' },
    { title: '世系树图', desc: '按父系血缘展开世系树', icon: <NodeIndexOutlined />, to: '/visual/lineage' },
  ]

  if (loading) return <div style={{ textAlign: 'center', padding: 80 }}><Spin size="large" /></div>

  return (
    <div>
      <PageHead
        title="族谱统计总览"
        subtitle="脉迹 KinTrace · CGAT 宗族世系管理平台 · 全量在册人口与数据质量概览"
        extra={<Button type="primary" onClick={() => navigate('/person/query')}>进入成员查询</Button>}
      />

      <Row gutter={[16, 16]}>
        {statCards.map((c) => (
          <Col xs={12} sm={8} lg={4} key={c.label}>
            <Card
              hoverable
              className="clan-stat-card"
              onClick={() => navigate(c.to)}
              styles={{ body: { padding: '16px 18px' } }}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', color: '#6B6B6B', fontSize: 13 }}>
                <span>{c.label}</span>
                <span style={{ color: '#1F4433', fontSize: 18 }}>{c.icon}</span>
              </div>
              <div className="clan-stat-num" style={{ marginTop: 8, whiteSpace: 'nowrap', fontSize: String(c.value).length > 4 ? 20 : 30 }}>{c.value}</div>
            </Card>
          </Col>
        ))}
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col xs={24} lg={14}>
          <Card title="世代人口分布（REP-02）" extra={<a onClick={() => navigate('/report/branch')}>详细报表</a>}>
            {genStats.length === 0 ? <Empty description="暂无世代数据" /> : (
              <div ref={genRef} style={{ display: 'flex', alignItems: 'flex-end', gap: 8, height: 230, padding: '10px 8px 0', overflowX: 'auto' }}>
                {genStats.map((g) => {
                  const h = Math.max(16, Math.round(Math.sqrt(g.totalCount / maxGen) * 165))
                  return (
                    <div key={g.generation} style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', minWidth: 42, flexShrink: 0 }}>
                      <div style={{ fontSize: 11, color: '#6B6B6B', marginBottom: 4 }}>{g.totalCount}</div>
                      <div
                        title={`第${g.generation}世：男 ${g.maleCount} / 女 ${g.femaleCount} / 在世 ${g.aliveCount} / 已故 ${g.deadCount}`}
                        style={{
                          width: 26, height: h, flexShrink: 0, borderRadius: '6px 6px 0 0',
                          background: 'linear-gradient(180deg, #2D5E48, #1F4433)',
                          borderTop: '3px solid #E6C96A',
                        }}
                      />
                      <div style={{ fontSize: 11, marginTop: 6, color: '#363636', whiteSpace: 'nowrap' }}>{g.generation}世</div>
                    </div>
                  )
                })}
              </div>
            )}
          </Card>
        </Col>
        <Col xs={24} lg={10}>
          <Card title="数据校验问题分布（REP-04）" extra={<a onClick={() => navigate('/quality')}>进入校验中心</a>}>
            {issueStats.length === 0 ? <Empty description="暂无校验问题" /> : (
              <Space direction="vertical" style={{ width: '100%' }} size={12}>
                {issueStats.map((x) => (
                  <div key={x.checkCode} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                    <Space>
                      <Tag color={x.severity === '硬错' ? 'red' : x.severity === '待判' ? 'orange' : 'default'}>{x.severity}</Tag>
                      <span>{x.issueName}</span>
                    </Space>
                    <span style={{ color: '#6B6B6B', fontSize: 13 }}>
                      待处理 <b style={{ color: '#A94442' }}>{x.pendingCount}</b> / 共 {x.totalCount}
                    </span>
                  </div>
                ))}
              </Space>
            )}
          </Card>
        </Col>
      </Row>

      <Card title="常用入口" style={{ marginTop: 16 }}>
        <Row gutter={[16, 16]}>
          {quickLinks.map((q) => (
            <Col xs={24} sm={12} lg={6} key={q.to}>
              <Card size="small" hoverable onClick={() => navigate(q.to)} styles={{ body: { borderLeft: '3px solid #E6C96A' } }}>
                <Space align="start">
                  <span style={{ fontSize: 22, color: '#1F4433' }}>{q.icon}</span>
                  <div>
                    <div style={{ fontWeight: 600, color: '#1F4433' }}>{q.title}</div>
                    <div style={{ fontSize: 12, color: '#6B6B6B', marginTop: 4 }}>{q.desc}</div>
                  </div>
                </Space>
              </Card>
            </Col>
          ))}
        </Row>
      </Card>
    </div>
  )
}

import { useCallback, useEffect, useMemo, useState } from 'react'
import { ReactFlow, Background, Controls, MiniMap, Handle, Position, MarkerType, type Node, type Edge, type NodeProps } from '@xyflow/react'
import '@xyflow/react/dist/style.css'
import { Button, Card, Input, Select, Space, Spin, Tag, message } from 'antd'
import { ReloadOutlined } from '@ant-design/icons'
import { clanToolApi, clanPersonApi } from '../../api/clan'
import { PageHead, usePersonOptions } from './common'

const NODE_W = 148
const NODE_H = 64
const H_GAP = 44
const V_GAP = 130

function ClanNode({ data }: NodeProps) {
  const d = data as any
  const female = d.gender === '女'
  return (
    <div style={{
      width: NODE_W, minHeight: NODE_H,
      background: female ? '#FDF4F3' : '#FFFFFF',
      border: `1.5px solid ${female ? '#D9A9A7' : '#1F4433'}`,
      borderTop: `4px solid ${female ? '#A94442' : '#E6C96A'}`,
      borderRadius: 8,
      boxShadow: '0 4px 14px rgba(31, 68, 51, 0.1)',
      padding: '6px 10px',
      fontFamily: "'Source Han Serif SC', 'Songti SC', serif",
      textAlign: 'center',
    }}>
      <Handle type="target" position={Position.Top} style={{ background: '#1F4433', width: 6, height: 6 }} />
      <div style={{ fontSize: 15, fontWeight: 700, color: '#1F4433' }}>{d.name}</div>
      <div style={{ fontSize: 11, color: '#6B6B6B', marginTop: 2 }}>
        {d.generation ? `${d.generation}世` : ''} · {d.gender || '未知'} · {d.isAlive === '是' ? '在世' : d.isAlive === '否' ? '已故' : ''}
      </div>
      <Handle type="source" position={Position.Bottom} style={{ background: '#1F4433', width: 6, height: 6 }} />
    </div>
  )
}
const nodeTypes = { clan: ClanNode }

const defaultEdgeOptions = {
  type: 'smoothstep',
  markerEnd: { type: MarkerType.ArrowClosed, color: '#8A9E92' },
  style: { stroke: '#8A9E92', strokeWidth: 1.6 },
}

/** 世系树图（按父系血缘层级展开） */
export function LineageTreePage() {
  const [rootId, setRootId] = useState<number | undefined>()
  const [data, setData] = useState<any>(null)
  const [loading, setLoading] = useState(false)
  const { options: personOptions } = usePersonOptions()

  const load = useCallback(async (rid?: number) => {
    setLoading(true)
    try {
      const r = await clanToolApi.lineageTree(rid)
      setData(r)
    } catch { /* ignore */ } finally { setLoading(false) }
  }, [])
  useEffect(() => { load(rootId) }, [load, rootId])

  const { nodes, edges } = useMemo(() => {
    const rawNodes: any[] = data?.nodes || []
    const rawEdges: any[] = data?.edges || []
    if (!rawNodes.length) return { nodes: [] as Node[], edges: [] as Edge[] }
    // 按 depth 分组，逐层居中排布
    const byDepth: Record<number, any[]> = {}
    for (const n of rawNodes) {
      const d = Number(n.depth || 0)
      ;(byDepth[d] ||= []).push(n)
    }
    const depths = Object.keys(byDepth).map(Number).sort((a, b) => a - b)
    const maxCount = Math.max(...depths.map((d) => byDepth[d].length))
    const totalW = maxCount * (NODE_W + H_GAP)
    const pos: Record<number, { x: number; y: number }> = {}
    depths.forEach((d, di) => {
      const arr = byDepth[d]
      const rowW = arr.length * (NODE_W + H_GAP) - H_GAP
      const startX = (totalW - rowW) / 2
      arr.forEach((n, i) => {
        pos[n.id] = { x: startX + i * (NODE_W + H_GAP), y: di * V_GAP }
      })
    })
    const ns: Node[] = rawNodes.map((n) => ({
      id: String(n.id), type: 'clan', position: pos[n.id] || { x: 0, y: 0 }, data: { ...n },
    }))
    const es: Edge[] = rawEdges.map((e, i) => ({
      id: `e-${i}`, source: String(e.source), target: String(e.target),
    }))
    return { nodes: ns, edges: es }
  }, [data])

  return (
    <div>
      <PageHead
        title="世系树图"
        subtitle="按父系血缘关系自动逐代展开；可指定起始祖先查看分支 subtree"
        extra={
          <>
            <Select allowClear showSearch optionFilterProp="label" placeholder="选择起始祖先（默认根）"
              style={{ width: 240 }} options={personOptions} value={rootId} onChange={setRootId} />
            <Button icon={<ReloadOutlined />} onClick={() => load(rootId)}>刷新</Button>
          </>
        }
      />
      <Card styles={{ body: { padding: 0, height: 'calc(100vh - 240px)', minHeight: 520 } }}>
        {loading ? <div style={{ textAlign: 'center', padding: 100 }}><Spin size="large" /></div> : nodes.length === 0 ? (
          <div style={{ textAlign: 'center', padding: 100, color: '#6B6B6B' }}>暂无世系数据，请先录入人员与父子关系</div>
        ) : (
          <ReactFlow nodes={nodes} edges={edges} nodeTypes={nodeTypes} defaultEdgeOptions={defaultEdgeOptions}
            fitView fitViewOptions={{ padding: 0.2 }} proOptions={{ hideAttribution: true }}>
            <Background color="#D8D2C3" gap={20} size={1} />
            <Controls />
            <MiniMap style={{ background: '#F5F2EB' }} nodeColor={(n) => (n.data as any)?.gender === '女' ? '#A94442' : '#1F4433'} />
          </ReactFlow>
        )}
      </Card>
    </div>
  )
}

/** 关系图谱（含父子/母女/配偶等全部关系） */
export function RelationGraphPage() {
  const [limit, setLimit] = useState(400)
  const [data, setData] = useState<any>(null)
  const [loading, setLoading] = useState(false)

  const load = useCallback(async () => {
    setLoading(true)
    try { setData(await clanToolApi.relationGraph(limit)) }
    catch { /* ignore */ } finally { setLoading(false) }
  }, [limit])
  useEffect(() => { load() }, [load])

  const { nodes, edges } = useMemo(() => {
    const rawNodes: any[] = data?.nodes || []
    const rawEdges: any[] = data?.edges || []
    if (!rawNodes.length) return { nodes: [] as Node[], edges: [] as Edge[] }
    // 按世代分层，同世代横向排布
    const byGen: Record<number, any[]> = {}
    for (const n of rawNodes) {
      const g = Number(n.generation || 1)
      ;(byGen[g] ||= []).push(n)
    }
    const gens = Object.keys(byGen).map(Number).sort((a, b) => a - b)
    const maxCount = Math.max(...gens.map((g) => byGen[g].length))
    const totalW = maxCount * (NODE_W + H_GAP)
    const pos: Record<number, { x: number; y: number }> = {}
    gens.forEach((g, gi) => {
      const arr = byGen[g]
      const rowW = arr.length * (NODE_W + H_GAP) - H_GAP
      const startX = (totalW - rowW) / 2
      arr.forEach((n, i) => {
        pos[n.id] = { x: startX + i * (NODE_W + H_GAP), y: gi * V_GAP }
      })
    })
    const ns: Node[] = rawNodes.map((n) => ({
      id: String(n.id), type: 'clan', position: pos[n.id] || { x: 0, y: 0 }, data: { ...n },
    }))
    const es: Edge[] = rawEdges.map((e, i) => ({
      id: `e-${e.id ?? i}`,
      source: String(e.source), target: String(e.target),
      label: e.relationType || '',
      animated: e.relationType === '配偶',
      style: { stroke: e.relationType === '配偶' ? '#A94442' : '#8A9E92', strokeWidth: 1.6 },
      labelStyle: { fill: '#1F4433', fontSize: 11, fontWeight: 600 },
      labelBgStyle: { fill: '#F5F2EB', fillOpacity: 0.9 },
      markerEnd: { type: MarkerType.ArrowClosed, color: e.relationType === '配偶' ? '#A94442' : '#8A9E92' },
    }))
    return { nodes: ns, edges: es }
  }, [data])

  return (
    <div>
      <PageHead
        title="关系图谱"
        subtitle="展示父子/父女/母子/配偶等全部亲属关系网络，按世代分层"
        extra={
          <>
            <Space>
              <span>节点上限</span>
              <Select value={limit} onChange={setLimit} style={{ width: 110 }}
                options={[100, 400, 800].map((v) => ({ label: v, value: v }))} />
            </Space>
            <Button icon={<ReloadOutlined />} onClick={load}>刷新</Button>
          </>
        }
      />
      <Card extra={<Space>{nodes.length} 人 · {edges.length} 条关系</Space>}
        styles={{ body: { padding: 0, height: 'calc(100vh - 240px)', minHeight: 520 } }}>
        {loading ? <div style={{ textAlign: 'center', padding: 100 }}><Spin size="large" /></div> : nodes.length === 0 ? (
          <div style={{ textAlign: 'center', padding: 100, color: '#6B6B6B' }}>暂无关系数据</div>
        ) : (
          <ReactFlow nodes={nodes} edges={edges} nodeTypes={nodeTypes} defaultEdgeOptions={defaultEdgeOptions}
            fitView fitViewOptions={{ padding: 0.2 }} proOptions={{ hideAttribution: true }}>
            <Background color="#D8D2C3" gap={20} size={1} />
            <Controls />
            <MiniMap style={{ background: '#F5F2EB' }} nodeColor={(n) => (n.data as any)?.gender === '女' ? '#A94442' : '#1F4433'} />
          </ReactFlow>
        )}
      </Card>
    </div>
  )
}

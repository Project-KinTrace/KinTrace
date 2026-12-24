import { useCallback, useEffect, useRef, useState } from 'react'
import {
  Alert, Button, Card, Checkbox, Col, Divider, Input, InputNumber, Modal, Radio,
  Row, Select, Space, Tabs, Tag, Tooltip, Upload, message,
} from 'antd'
import {
  ArrowDownOutlined, ArrowUpOutlined, DeleteOutlined, DownloadOutlined, EyeOutlined,
  FileImageOutlined, FileTextOutlined, PlusOutlined, SaveOutlined, UploadOutlined,
} from '@ant-design/icons'
import { clanEntityApi, clanExportApi, downloadBinary } from '../../api/clan'
import { PageHead } from './common'

interface CustomPage {
  id: string
  type: 'text' | 'blank' | 'image'
  title?: string
  text?: string
  layout?: 'horizontal' | 'vertical'
  repeat_title_on_overflow?: boolean
  image_path?: string
  image_token?: string
  fit?: 'contain' | 'cover'
  caption?: string
}

interface ExportCfg {
  family_name: string
  hall_name: string
  scope: string
  branch_id?: number
  include_unmarried_daughters: boolean
  include_married_daughters: boolean
  su_classic_ancestral_links: boolean
  style: string
  style_theme: string
  cover_style: string
  gutter_enabled: boolean
  folio_enabled: boolean
  folio_sheet: string
  cover_mode: string
  cover_image_path: string
  preface_title?: string
  preface_text?: string
  postscript_title?: string
  postscript_text?: string
  custom_pages: { schema_version: number; front_pages: CustomPage[]; back_pages: CustomPage[] }
  paper_size: string
  binding: string
  grid_cols?: number | null
  biography_rich_text: boolean
  print_spec: {
    enabled: boolean
    bleed_mm: number
    binding_gutter_mm: number
    draw_crop_marks: boolean
    cmyk_mode: boolean
  }
}

type Opt = { value: string; label: string }
interface OptionsData {
  defaults: ExportCfg
  style_options: Opt[]
  cover_mode_options: Opt[]
  cover_style_options: Opt[]
  paper_options: Opt[]
  folio_sheet_options: Opt[]
  presets: { id: number; name: string; config: string }[]
  active_preset: string
}

interface Estimate {
  estimate_text: string
  recommended_columns: number
  current_columns: number
  effective_paper: string
  below_floor: boolean
  warning_text: string
  estimated_pages: number
}

const defaultCfg: ExportCfg = {
  family_name: '', hall_name: '', scope: 'all',
  include_unmarried_daughters: true, include_married_daughters: true,
  su_classic_ancestral_links: false, style: 'card_flow', style_theme: 'classic',
  cover_style: 'classic', gutter_enabled: true, folio_enabled: false, folio_sheet: 'A3',
  cover_mode: 'template', cover_image_path: '',
  custom_pages: { schema_version: 2, front_pages: [], back_pages: [] },
  paper_size: 'A4', binding: 'left', biography_rich_text: true,
  print_spec: { enabled: false, bleed_mm: 3, binding_gutter_mm: 0, draw_crop_marks: true, cmyk_mode: true },
}

const STYLE_SUPPORT_ANCESTRAL = ['card_flow', 'european_grid', 'su_vertical', 'su_classic']

function newPage(type: CustomPage['type'], side: string): CustomPage {
  return {
    id: `pg_${side}_${Date.now()}_${Math.floor(Math.random() * 1000)}`,
    type,
    title: type === 'text' ? '' : '',
    text: '',
    layout: 'horizontal',
    repeat_title_on_overflow: true,
    fit: 'contain',
  }
}

export default function ExportConfigPage() {
  const [cfg, setCfg] = useState<ExportCfg>(defaultCfg)
  const [options, setOptions] = useState<OptionsData | null>(null)
  const [presets, setPresets] = useState<{ id: number; name: string }[]>([])
  const [presetName, setPresetName] = useState('')
  const [estimate, setEstimate] = useState<Estimate | null>(null)
  const [estimateLoading, setEstimateLoading] = useState(false)
  const [busy, setBusy] = useState(false)
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  const [previewBusy, setPreviewBusy] = useState(false)
  const [stale, setStale] = useState(false)
  const [projMeta, setProjMeta] = useState<any>(null)
  const [tab, setTab] = useState('basic')
  const estTimer = useRef<number | null>(null)

  const patch = useCallback((updater: (d: ExportCfg) => ExportCfg) => {
    setCfg((prev) => {
      const next = updater({ ...prev, print_spec: { ...prev.print_spec }, custom_pages: { ...prev.custom_pages } })
      // 联动约束（对齐原软件）：印刷或筒子页禁用右开；对开锁定 A4 且装订边距归零
      if (next.print_spec.enabled || next.folio_enabled) next.binding = 'left'
      if (next.folio_enabled) {
        next.paper_size = 'A4'
        next.print_spec.binding_gutter_mm = 0
      }
      if (!STYLE_SUPPORT_ANCESTRAL.includes(next.style)) next.su_classic_ancestral_links = false
      return next
    })
    setStale(true)
  }, [])

  const loadOptions = useCallback(async () => {
    try {
      const o: OptionsData = await clanExportApi.options()
      setOptions(o)
      setCfg(o.defaults)
      setPresets(o.presets || [])
      setPresetName(o.active_preset || '')
      try {
        const pr = await clanEntityApi.list('project_meta', { size: 5 })
        setProjMeta(pr.list?.[0] || null)
      } catch { /* ignore */ }
    } catch (e: any) { message.error(e.message || '加载导出配置失败') }
  }, [])

  useEffect(() => { loadOptions() }, [loadOptions])

  // 版面预估（配置变更 debounce 300ms）
  useEffect(() => {
    if (estTimer.current) window.clearTimeout(estTimer.current)
    estTimer.current = window.setTimeout(async () => {
      setEstimateLoading(true)
      try {
        const r = await clanExportApi.estimate(cfg)
        setEstimate(r)
      } catch { /* ignore */ } finally { setEstimateLoading(false) }
    }, 300)
    return () => { if (estTimer.current) window.clearTimeout(estTimer.current) }
  }, [cfg])

  useEffect(() => () => { if (previewUrl) URL.revokeObjectURL(previewUrl) }, [previewUrl])

  const setField = (k: keyof ExportCfg, v: any) => patch((d) => ({ ...d, [k]: v }))
  const setPrint = (k: keyof ExportCfg['print_spec'], v: any) =>
    patch((d) => ({ ...d, print_spec: { ...d.print_spec, [k]: v } }))

  const listPages = (side: 'front_pages' | 'back_pages') => cfg.custom_pages[side] || []
  const updatePages = (side: 'front_pages' | 'back_pages', fn: (list: CustomPage[]) => CustomPage[]) =>
    patch((d) => ({ ...d, custom_pages: { ...d.custom_pages, [side]: fn([...(d.custom_pages[side] || [])]) } }))

  const addPage = (side: 'front_pages' | 'back_pages', type: CustomPage['type']) =>
    updatePages(side, (list) => [...list, newPage(type, side)])
  const removePage = (side: 'front_pages' | 'back_pages', idx: number) =>
    updatePages(side, (list) => list.filter((_, i) => i !== idx))
  const movePage = (side: 'front_pages' | 'back_pages', idx: number, delta: number) =>
    updatePages(side, (list) => {
      const t = idx + delta
      if (t < 0 || t >= list.length) return list
      const item = list.splice(idx, 1)[0]
      list.splice(t, 0, item)
      return list
    })
  const updatePage = (side: 'front_pages' | 'back_pages', idx: number, k: keyof CustomPage, v: any) =>
    updatePages(side, (list) => list.map((p, i) => (i === idx ? { ...p, [k]: v } : p)))

  const uploadImage = async (file: File, onDone: (path: string) => void) => {
    try {
      const res = await clanExportApi.uploadAsset(file)
      onDone(res.path)
    } catch (e: any) { message.error(e.message || '上传失败') }
  }

  // 方案操作
  const loadPreset = async (name: string) => {
    if (!name) return
    try {
      const list: any[] = await clanExportApi.presets()
      const found = list.find((p) => p.name === name)
      if (!found) { message.warning('方案不存在'); return }
      const parsed = typeof found.config === 'string' ? JSON.parse(found.config) : found.config
      setCfg({ ...defaultCfg, ...parsed, print_spec: { ...defaultCfg.print_spec, ...(parsed.print_spec || {}) },
        custom_pages: { schema_version: 2, front_pages: [], back_pages: [], ...(parsed.custom_pages || {}) } })
      setPresetName(name)
      setStale(true)
      message.success(`已载入方案「${name}」`)
    } catch (e: any) { message.error(e.message || '载入方案失败') }
  }
  const savePreset = () => {
    if (!presetName.trim()) { message.warning('请输入方案名称'); return }
    Modal.confirm({
      title: '保存导出方案',
      content: `保存当前完整配置为方案「${presetName.trim()}」（含封面样式与前后置页面）？`,
      onOk: async () => {
        try {
          await clanExportApi.savePreset({ name: presetName.trim(), config: cfg, overwrite: true })
          const list = await clanExportApi.presets()
          setPresets(list || [])
          message.success('方案已保存')
        } catch (e: any) { message.error(e.message || '保存失败') }
      },
    })
  }
  const renamePreset = () => {
    if (!presetName.trim()) { message.warning('请选择方案'); return }
    Modal.confirm({
      title: '重命名方案',
      content: <Input id="rename-preset-input" placeholder="输入新名称" defaultValue={presetName} />,
      onOk: async () => {
        const val = (document.getElementById('rename-preset-input') as HTMLInputElement)?.value?.trim()
        if (!val) { message.warning('请输入新名称'); return }
        try {
          await clanExportApi.renamePreset(presetName, val)
          setPresetName(val)
          setPresets(await clanExportApi.presets() || [])
          message.success('已重命名')
        } catch (e: any) { message.error(e.message || '重命名失败') }
      },
    })
  }
  const deletePreset = () => {
    if (!presetName.trim()) { message.warning('请选择方案'); return }
    Modal.confirm({
      title: '删除方案', content: `确认删除方案「${presetName}」？`,
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await clanExportApi.deletePreset(presetName)
          setPresets(await clanExportApi.presets() || [])
          setPresetName('')
          message.success('方案已删除')
        } catch (e: any) { message.error(e.message || '删除失败') }
      },
    })
  }

  // 预览 / 导出
  const runPreview = async () => {
    setPreviewBusy(true)
    try {
      await clanExportApi.validate(cfg)
      const blob = await clanExportApi.familyPdfBlob(cfg)
      if (previewUrl) URL.revokeObjectURL(previewUrl)
      setPreviewUrl(URL.createObjectURL(blob))
      setStale(false)
      message.success(`预览已生成（${(blob.size / 1024 / 1024).toFixed(1)} MB）`)
    } catch (e: any) { message.error(e.message || '生成预览失败') } finally { setPreviewBusy(false) }
  }
  const runExport = async () => {
    setBusy(true)
    try {
      await clanExportApi.validate(cfg)
      const fileName = `${cfg.family_name || '族谱'}.pdf`
      await downloadBinary('/api/clan/export/family-pdf', cfg as unknown as Record<string, unknown>, fileName)
      message.success('族谱 PDF 已开始下载')
    } catch (e: any) { message.error(e.message || '导出失败') } finally { setBusy(false) }
  }
  const saveProjectMeta = async () => {
    if (!projMeta) return
    try {
      await clanEntityApi.save('project_meta', {
        id: projMeta.id,
        projectName: projMeta.projectName,
        hallName: projMeta.hallName,
        description: projMeta.description,
        icon: projMeta.icon,
      })
      message.success('项目档案已保存')
    } catch (e: any) { message.error(e.message || '保存失败') }
  }

  const renderCustomPageCard = (side: 'front_pages' | 'back_pages', pg: CustomPage, idx: number, total: number) => {
    const typeLabel = pg.type === 'text' ? '文字页' : pg.type === 'image' ? '图片页' : '空白页'
    return (
      <Card key={pg.id} size="small" style={{ marginBottom: 10, borderColor: '#D8DFD5' }}
        title={<Space><Tag color="green">{typeLabel}</Tag><span style={{ color: '#6B6B6B', fontWeight: 400 }}>第 {idx + 1} 页</span></Space>}
        extra={
          <Space size={4}>
            <Tooltip title="上移"><Button size="small" icon={<ArrowUpOutlined />} disabled={idx === 0} onClick={() => movePage(side, idx, -1)} /></Tooltip>
            <Tooltip title="下移"><Button size="small" icon={<ArrowDownOutlined />} disabled={idx === total - 1} onClick={() => movePage(side, idx, 1)} /></Tooltip>
            <Tooltip title="删除"><Button size="small" danger icon={<DeleteOutlined />} onClick={() => removePage(side, idx)} /></Tooltip>
          </Space>
        }>
        {(pg.type === 'text' || pg.type === 'image') && (
          <Input placeholder="页面标题（可选）" value={pg.title || ''} onChange={(e) => updatePage(side, idx, 'title', e.target.value)} style={{ marginBottom: 10 }} />
        )}
        {pg.type === 'text' && (
          <>
            <Input.TextArea rows={4} placeholder="支持多行正文；超出一页会自动续页" value={pg.text || ''}
              onChange={(e) => updatePage(side, idx, 'text', e.target.value)} style={{ marginBottom: 10 }} />
            <Space wrap>
              <span>排版方向：</span>
              <Select size="small" style={{ width: 160 }} value={pg.layout || 'horizontal'}
                onChange={(v) => updatePage(side, idx, 'layout', v)}
                options={[{ label: '横排（现代）', value: 'horizontal' }, { label: '竖排（古籍）', value: 'vertical' }]} />
              <Checkbox checked={pg.repeat_title_on_overflow !== false}
                onChange={(e) => updatePage(side, idx, 'repeat_title_on_overflow', e.target.checked)}>续页重复标题</Checkbox>
            </Space>
          </>
        )}
        {pg.type === 'image' && (
          <>
            <Space.Compact style={{ width: '100%', marginBottom: 8 }}>
              <Input placeholder="图片路径（或点击右侧上传）" value={pg.image_path || ''}
                onChange={(e) => updatePage(side, idx, 'image_path', e.target.value)} />
              <Upload showUploadList={false} beforeUpload={(f) => { uploadImage(f, (p) => updatePage(side, idx, 'image_path', p)); return false }}>
                <Button icon={<UploadOutlined />}>上传</Button>
              </Upload>
            </Space.Compact>
            <Space wrap>
              <span>填充方式：</span>
              <Select size="small" style={{ width: 160 }} value={pg.fit || 'contain'}
                onChange={(v) => updatePage(side, idx, 'fit', v)}
                options={[{ label: '完整显示（留白）', value: 'contain' }, { label: '填满裁剪', value: 'cover' }]} />
              <Input size="small" style={{ width: 220 }} placeholder="图注（可选）" value={pg.caption || ''}
                onChange={(e) => updatePage(side, idx, 'caption', e.target.value)} />
            </Space>
          </>
        )}
        {pg.type === 'blank' && <div style={{ color: '#8A8A8A' }}>空白页，无内容。</div>}
      </Card>
    )
  }

  const rightDisabled = cfg.print_spec.enabled || cfg.folio_enabled
  const ancestralVisible = STYLE_SUPPORT_ANCESTRAL.includes(cfg.style)

  return (
    <div>
      <PageHead title="成谱设置与导出" subtitle="配置版式、封面样式、前后置页面与高级印刷参数，实时预估版面并生成中文 PDF 族谱" />
      <Tabs activeKey={tab} onChange={setTab} type="line"
        items={[
          {
            key: 'basic', label: '基础设置', children: (
              <Card size="small">
                <div style={{ fontWeight: 600, color: '#1F4433', marginBottom: 12 }}>导出方案</div>
                <Row gutter={[12, 12]}>
                  <Col xs={24} md={8}>
                    <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>已保存方案</div>
                    <Select style={{ width: '100%' }} value={presetName || undefined} placeholder="选择方案"
                      onChange={loadPreset} options={presets.map((p) => ({ label: p.name, value: p.name }))} allowClear />
                  </Col>
                  <Col xs={24} md={8}>
                    <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>方案名称</div>
                    <Input value={presetName} onChange={(e) => setPresetName(e.target.value)} placeholder="如：精装 A3 · 筒子页" />
                  </Col>
                  <Col xs={24} md={8} style={{ display: 'flex', alignItems: 'flex-end' }}>
                    <Space wrap>
                      <Button onClick={() => loadPreset(presetName)}>载入</Button>
                      <Button type="primary" icon={<SaveOutlined />} onClick={savePreset}>保存方案</Button>
                      <Button onClick={renamePreset}>重命名</Button>
                      <Button danger onClick={deletePreset}>删除</Button>
                    </Space>
                  </Col>
                </Row>
                <p style={{ color: '#8A8A8A', fontSize: 12, margin: '8px 0 0' }}>
                  方案保存当前完整配置（含封面样式与自定义页面）；上传的图片保存在项目资源目录，删除原图不影响已保存方案。
                </p>
                <Divider />
                <Row gutter={[16, 16]}>
                  <Col xs={24} md={12}>
                    <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>谱名 <span style={{ color: '#A94442' }}>*</span></div>
                    <Input value={cfg.family_name} onChange={(e) => setField('family_name', e.target.value)} placeholder="如：铺背罗氏四修族谱" />
                  </Col>
                  <Col xs={24} md={12}>
                    <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>堂号</div>
                    <Input value={cfg.hall_name} onChange={(e) => setField('hall_name', e.target.value)} placeholder="如：豫章堂" />
                  </Col>
                  <Col xs={24} md={12}>
                    <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>版式</div>
                    <Select style={{ width: '100%' }} value={cfg.style} onChange={(v) => setField('style', v)}
                      options={options?.style_options || []} />
                  </Col>
                  <Col xs={24} md={12}>
                    <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>封面模式</div>
                    <Select style={{ width: '100%' }} value={cfg.cover_mode} onChange={(v) => setField('cover_mode', v)}
                      options={options?.cover_mode_options || []} />
                  </Col>
                  {cfg.cover_mode === 'template' && (
                    <Col xs={24} md={12}>
                      <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>封面样式</div>
                      <Select style={{ width: '100%' }} value={cfg.cover_style} onChange={(v) => setField('cover_style', v)}
                        options={options?.cover_style_options || []} />
                    </Col>
                  )}
                  {cfg.cover_mode === 'image' && (
                    <Col xs={24} md={12}>
                      <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>封面图片</div>
                      <Space.Compact style={{ width: '100%' }}>
                        <Input value={cfg.cover_image_path} onChange={(e) => setField('cover_image_path', e.target.value)} placeholder="图片路径" />
                        <Upload showUploadList={false} beforeUpload={(f) => { uploadImage(f, (p) => setField('cover_image_path', p)); return false }}>
                          <Button icon={<UploadOutlined />}>浏览</Button>
                        </Upload>
                      </Space.Compact>
                    </Col>
                  )}
                </Row>
                <p style={{ color: '#8A8A8A', fontSize: 12, margin: '10px 0 0' }}>谱名必填；封面选择「自定义图片」时需提供封面图片路径。</p>
                <Divider />
                <div style={{ fontWeight: 600, color: '#1F4433', marginBottom: 10 }}>项目档案（谱序简介与标识）</div>
                <Row gutter={[16, 12]}>
                  <Col xs={24} md={18}>
                    <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>族谱简介（作为谱序正文）</div>
                    <Input.TextArea rows={2} value={projMeta?.description || ''}
                      onChange={(e) => setProjMeta({ ...projMeta, description: e.target.value })} placeholder="介绍宗族源流、修谱缘由等" />
                  </Col>
                  <Col xs={24} md={6} style={{ display: 'flex', alignItems: 'flex-end' }}>
                    <Button onClick={saveProjectMeta} disabled={!projMeta}>保存项目档案</Button>
                  </Col>
                </Row>
              </Card>
            ),
          },
          {
            key: 'content', label: '内容', children: (
              <>
                <Card size="small" style={{ marginBottom: 14 }}>
                  <div style={{ fontWeight: 600, color: '#1F4433', marginBottom: 4 }}>前置页面</div>
                  <p style={{ color: '#8A8A8A', fontSize: 12 }}>封面之后、正文之前；支持文字页、空白页、图片页，可上下调整顺序。</p>
                  {listPages('front_pages').map((pg, i) => renderCustomPageCard('front_pages', pg, i, listPages('front_pages').length))}
                  <Space wrap>
                    <Button icon={<FileTextOutlined />} onClick={() => addPage('front_pages', 'text')}>添加文字页</Button>
                    <Button onClick={() => addPage('front_pages', 'blank')}>添加空白页</Button>
                    <Button icon={<FileImageOutlined />} onClick={() => addPage('front_pages', 'image')}>添加图片页</Button>
                  </Space>
                </Card>
                <Card size="small">
                  <div style={{ fontWeight: 600, color: '#1F4433', marginBottom: 4 }}>后置页面</div>
                  <p style={{ color: '#8A8A8A', fontSize: 12 }}>单页模式下位于正文之后、索引之前；筒子页模式下位于对开索引之后。</p>
                  {listPages('back_pages').map((pg, i) => renderCustomPageCard('back_pages', pg, i, listPages('back_pages').length))}
                  <Space wrap>
                    <Button icon={<FileTextOutlined />} onClick={() => addPage('back_pages', 'text')}>添加文字页</Button>
                    <Button onClick={() => addPage('back_pages', 'blank')}>添加空白页</Button>
                    <Button icon={<FileImageOutlined />} onClick={() => addPage('back_pages', 'image')}>添加图片页</Button>
                  </Space>
                </Card>
              </>
            ),
          },
          {
            key: 'advanced', label: '高级设置', children: (
              <>
                <Card size="small" style={{ marginBottom: 14 }}>
                  <div style={{ fontWeight: 600, color: '#1F4433', marginBottom: 12 }}>页面与装帧</div>
                  <Row gutter={[16, 12]}>
                    <Col xs={24} md={12}>
                      <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>纸张尺寸</div>
                      <Select style={{ width: '100%' }} value={cfg.paper_size} disabled={cfg.folio_enabled}
                        onChange={(v) => setField('paper_size', v)} options={options?.paper_options || []} />
                      {cfg.folio_enabled && <div style={{ color: '#A94442', fontSize: 12 }}>锁定：A4（筒子页由对开规格决定）</div>}
                    </Col>
                    <Col xs={24} md={12}>
                      <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>对开规格</div>
                      <Select style={{ width: '100%' }} value={cfg.folio_sheet} disabled={!cfg.folio_enabled}
                        onChange={(v) => setField('folio_sheet', v)} options={options?.folio_sheet_options || []} />
                    </Col>
                  </Row>
                  <div style={{ marginTop: 12 }}>
                    <Checkbox checked={cfg.gutter_enabled} onChange={(e) => setField('gutter_enabled', e.target.checked)}>显示版心条（古籍形态）</Checkbox>
                  </div>
                  <div style={{ marginTop: 12 }}>
                    <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>翻页方向</div>
                    <Radio.Group value={cfg.binding} onChange={(e) => setField('binding', e.target.value)}>
                      <Radio value="left">左开（默认）</Radio>
                      <Tooltip title={rightDisabled ? '印刷模式或筒子页下暂不支持右开' : ''}>
                        <span><Radio value="right" disabled={rightDisabled}>右开</Radio></span>
                      </Tooltip>
                    </Radio.Group>
                    {rightDisabled && <div style={{ color: '#A94442', fontSize: 12 }}>印刷模式或筒子页下暂不支持右开，已自动切回左开。</div>}
                  </div>
                  <div style={{ marginTop: 12 }}>
                    <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>装帧形态</div>
                    <Radio.Group value={cfg.folio_enabled ? 'sheet' : 'single'}
                      onChange={(e) => setField('folio_enabled', e.target.value === 'sheet')}>
                      <Radio value="single">单页（默认）</Radio>
                      <Radio value="sheet">筒子页对开</Radio>
                    </Radio.Group>
                  </div>
                </Card>

                <Card size="small" style={{ marginBottom: 14 }}>
                  <div style={{ fontWeight: 600, color: '#1F4433', marginBottom: 10 }}>格子资格</div>
                  <Space direction="vertical" size={6}>
                    <Checkbox checked={cfg.include_unmarried_daughters}
                      onChange={(e) => setField('include_unmarried_daughters', e.target.checked)}>未婚女儿独立成格</Checkbox>
                    <Checkbox checked={cfg.include_married_daughters}
                      onChange={(e) => setField('include_married_daughters', e.target.checked)}>出嫁女儿独立成格</Checkbox>
                  </Space>
                  <p style={{ color: '#8A8A8A', fontSize: 12, margin: '6px 0 0' }}>招婿女儿作为承嗣，默认入谱，不受此两项开关控制。</p>
                </Card>

                {ancestralVisible && (
                  <Card size="small" style={{ marginBottom: 14 }}>
                    <div style={{ fontWeight: 600, color: '#1F4433', marginBottom: 8 }}>宗法挂线</div>
                    <Checkbox checked={cfg.su_classic_ancestral_links}
                      onChange={(e) => setField('su_classic_ancestral_links', e.target.checked)}>宗法挂线模式（男丁承轴，女眷附后）</Checkbox>
                    <p style={{ color: '#8A8A8A', fontSize: 12, margin: '6px 0 0' }}>关闭时按现代长幼顺序挂线，长女也可以承接父亲主垂线；该开关对牒记式、欧式、宗法苏式生效。</p>
                  </Card>
                )}

                <Card size="small" style={{ marginBottom: 14 }}>
                  <div style={{ fontWeight: 600, color: '#1F4433', marginBottom: 10 }}>印刷参数</div>
                  <Checkbox checked={cfg.print_spec.enabled} onChange={(e) => setPrint('enabled', e.target.checked)}>启用印刷参数</Checkbox>
                  <Row gutter={[16, 12]} style={{ marginTop: 10 }}>
                    <Col xs={24} md={12}>
                      <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>出血位（mm）</div>
                      <InputNumber min={0} max={10} step={0.5} style={{ width: '100%' }}
                        value={cfg.print_spec.bleed_mm} onChange={(v) => setPrint('bleed_mm', v ?? 0)} />
                    </Col>
                    <Col xs={24} md={12}>
                      <div style={{ fontSize: 12, color: '#6B6B6B', marginBottom: 4 }}>装订边距（mm）</div>
                      <InputNumber min={0} max={20} step={1} style={{ width: '100%' }} disabled={cfg.folio_enabled}
                        value={cfg.print_spec.binding_gutter_mm} onChange={(v) => setPrint('binding_gutter_mm', v ?? 0)} />
                    </Col>
                  </Row>
                  <Space wrap style={{ marginTop: 10 }}>
                    <Checkbox checked={cfg.print_spec.draw_crop_marks}
                      onChange={(e) => setPrint('draw_crop_marks', e.target.checked)}>绘制裁切标记</Checkbox>
                    <Checkbox checked={cfg.print_spec.cmyk_mode}
                      onChange={(e) => setPrint('cmyk_mode', e.target.checked)}>CMYK 模式</Checkbox>
                  </Space>
                  <p style={{ color: '#8A8A8A', fontSize: 12, margin: '6px 0 0' }}>对开模式会忽略装订边距，并由引擎强制置 0。</p>
                </Card>

                <Card size="small" style={{ background: '#EAF0EA', borderColor: '#C6D4C7' }}>
                  <div style={{ fontWeight: 600, color: '#1F4433', marginBottom: 6 }}>版面预估 {estimateLoading && <span style={{ fontWeight: 400, fontSize: 12 }}>（计算中…）</span>}</div>
                  <div style={{ color: '#363636', lineHeight: 1.8 }}>{estimate?.estimate_text || '正在等待引擎预估…'}</div>
                  <div style={{ color: '#6B6B6B', fontSize: 12, lineHeight: 1.8 }}>
                    推荐列数：{estimate?.recommended_columns ?? '—'} ｜ 生效纸张：{estimate?.effective_paper ?? '—'}
                  </div>
                  {estimate?.below_floor && estimate?.warning_text && (
                    <Alert type="warning" showIcon style={{ marginTop: 8 }} message={estimate.warning_text} />
                  )}
                </Card>
              </>
            ),
          },
        ]}
      />

      <Card size="small" style={{ marginTop: 14 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12 }}>
          <div style={{ color: '#6B6B6B', fontSize: 12 }}>
            {stale ? '参数已变，当前预览是旧配置；点击「生成预览」重新计算。' : '预览按配置现算，不写入导出文件；支持封面、正文、前后置与索引页。'}
          </div>
          <Space wrap>
            <Button icon={<EyeOutlined />} loading={previewBusy} onClick={runPreview}>生成预览</Button>
            <Button type="primary" icon={<DownloadOutlined />} loading={busy} onClick={runExport}>开始导出 PDF</Button>
          </Space>
        </div>
      </Card>

      <Modal open={!!previewUrl} onCancel={() => setPreviewUrl(null)} footer={null} width="92%" title="导出预览（PDF）"
        styles={{ body: { height: '78vh', padding: 0 } }}>
        {previewUrl && <iframe src={previewUrl} title="族谱导出预览" style={{ width: '100%', height: '100%', border: 'none' }} />}
      </Modal>
    </div>
  )
}

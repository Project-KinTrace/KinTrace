import type { PersonCardData, PersonCardRef } from '../../api/clan'

const refLabel = (r?: PersonCardRef | null) =>
  r?.name ? (r.shortCode ? `${r.name}（${r.shortCode}）` : r.name) : ''

interface Props {
  card: PersonCardData
  onSelect?: (id: number) => void
}

/** 人物卡片：与 PDF 成谱同源数据、同款版式（宣纸米白 / 墨绿 / 泥金）。 */
export default function PersonCard({ card, onSelect }: Props) {
  const rows: { label: string; value: string; ref?: PersonCardRef }[] = []
  if (refLabel(card.father)) rows.push({ label: '父', value: refLabel(card.father), ref: card.father })
  if (refLabel(card.grandfather)) rows.push({ label: '祖父', value: refLabel(card.grandfather), ref: card.grandfather })
  if (refLabel(card.mother)) rows.push({ label: '母', value: refLabel(card.mother), ref: card.mother })
  if (card.spouses?.length) rows.push({ label: '配偶', value: card.spouses.map(refLabel).join('、') })
  if (card.children?.length) rows.push({ label: '子女', value: card.children.map(refLabel).join('、') })

  const renderValue = (row: { label: string; value: string; ref?: PersonCardRef }) =>
    row.ref?.id && onSelect ? (
      <a
        href="javascript:void(0)"
        onClick={(e) => { e.stopPropagation(); onSelect(row.ref!.id) }}
        style={{ color: '#3A3A3A', textDecoration: 'none' }}
      >
        {row.value}
      </a>
    ) : (
      row.value
    )

  return (
    <div style={{
      background: '#FDFBF6',
      border: '1px solid #D8C18D',
      borderRadius: 4,
      padding: '14px 18px 12px',
      color: '#3A3A3A',
      fontFamily: '"Source Han Serif SC", "Songti SC", "SimSun", serif',
    }}>
      {/* 姓名 + 世代标签 + 唯一ID */}
      <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between', borderBottom: '1px solid #D8C18D', paddingBottom: 10 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <span style={{ fontSize: 25, fontWeight: 700, color: '#1F4433', letterSpacing: 2 }}>{card.name}</span>
          {card.genLabel && (
            <span style={{
              fontSize: 12, color: '#8B6937', background: '#F3E8CE',
              border: '1px solid #E5D3A8', borderRadius: 3, padding: '2px 8px', lineHeight: 1.4,
            }}>{card.genLabel}</span>
          )}
        </div>
        <span style={{ fontSize: 12, color: '#9A7B44', fontFamily: 'monospace', letterSpacing: 0.5 }}>{card.code}</span>
      </div>

      {/* 排行 / 性别 */}
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 20, padding: '10px 0 4px', fontSize: 13, color: '#3A3A3A' }}>
        {card.rankLabel && <span><span style={{ color: '#8B857D', marginRight: 6 }}>排行</span>{card.rankLabel}</span>}
        {card.gender && <span><span style={{ color: '#8B857D', marginRight: 6 }}>性别</span>{card.gender}</span>}
        {card.isAlive && card.isAlive !== '未知' && <span><span style={{ color: '#8B857D', marginRight: 6 }}>在世</span>{card.isAlive}</span>}
      </div>

      {/* 亲属高亮行 */}
      {rows.length > 0 && (
        <div style={{ marginTop: 4 }}>
          {rows.map((row, i) => (
            <div key={i} style={{
              display: 'flex', alignItems: 'center', gap: 14,
              background: '#FAF3E4', borderLeft: '3px solid #CBA55A',
              padding: '5px 12px', marginBottom: 2, fontSize: 13,
            }}>
              <span style={{ color: '#9A7B44', minWidth: 34, fontWeight: 600 }}>{row.label}</span>
              <span style={{ color: '#3A3A3A', wordBreak: 'break-all' }}>{renderValue(row)}</span>
            </div>
          ))}
        </div>
      )}

      {/* 事迹简介 / 生平 */}
      {card.biography && (
        <div style={{ marginTop: 12 }}>
          <div style={{ fontSize: 12, color: '#8B857D', marginBottom: 4 }}>事迹简介 / 生平</div>
          <div style={{ fontSize: 13, lineHeight: 1.75, color: '#3A3A3A', whiteSpace: 'pre-wrap' }}>{card.biography}</div>
        </div>
      )}

      {/* 备注 */}
      {card.remark && (
        <div style={{ marginTop: 10 }}>
          <div style={{ fontSize: 12, color: '#8B857D', marginBottom: 4 }}>备注</div>
          <div style={{ fontSize: 13, lineHeight: 1.75, color: '#3A3A3A', whiteSpace: 'pre-wrap' }}>{card.remark}</div>
        </div>
      )}

      {/* 资料来源 / ID */}
      <div style={{ borderTop: '1px dashed #D9D0BD', marginTop: 12, paddingTop: 8, fontSize: 11, color: '#938D82' }}>
        资料来源：{card.dataSource || '—'}　|　ID：{card.code}
      </div>
    </div>
  )
}

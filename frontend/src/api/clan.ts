// 族谱业务 API 客户端（对应 /api/clan/* 与审批中心）
import { http } from './request'

export interface EntityPage<T = any> {
  list: T[]
  total: number
  page: number
  size: number
}

/** 通用实体接口 */
export const clanEntityApi = {
  list: <T = any>(key: string, params?: Record<string, unknown>) =>
    http.get<EntityPage<T>>(`/api/clan/entity/${key}`, params),
  get: <T = any>(key: string, id: number | string) =>
    http.get<T>(`/api/clan/entity/${key}/${id}`),
  save: <T = any>(key: string, body: Record<string, unknown>) =>
    http.post<T>(`/api/clan/entity/${key}`, body),
  remove: (key: string, id: number | string) =>
    http.del(`/api/clan/entity/${key}/${id}`),
}

export interface PersonCardRef {
  name: string
  shortCode: string
  code: string
  id: number
}

export interface PersonCardData {
  id: number
  name: string
  gender: string
  generation: number
  genLabel: string
  personType: string
  rankLabel: string
  code: string
  isAlive: string
  birthDate: string
  deathDate: string
  zi: string
  hao: string
  genNameRel: string
  father: PersonCardRef
  grandfather: PersonCardRef
  mother: PersonCardRef
  spouses: PersonCardRef[]
  children: PersonCardRef[]
  biography: string
  remark: string
  dataSource: string
  originRecordId: string
  branchName: string
  photoPath: string
  reliability: string
  childrenCount: number
  descendantCount: number
}

export const clanPersonApi = {
  options: (keyword?: string, limit = 50) =>
    http.get<any[]>(`/api/clan/person/options`, { keyword, limit }),
  card: (id: number | string) =>
    http.get<PersonCardData>(`/api/clan/person-card/${id}`),
  archive: (id: number | string) => http.post(`/api/clan/person/${id}/archive`),
  restore: (id: number | string) => http.post(`/api/clan/person/${id}/restore`),
}

export const clanImportApi = {
  fieldOptions: () => http.get<{ label: string; value: string }[]>('/api/clan/import/field-options'),
  preview: (headers: string[], rows: string[][]) =>
    http.post<any>('/api/clan/import/preview', { headers, rows }),
  saveDraft: (body: Record<string, unknown>) => http.post<any>('/api/clan/import/draft', body),
  submit: (id: number | string) => http.post(`/api/clan/import/${id}/submit`),
  withdraw: (id: number | string) => http.post(`/api/clan/import/${id}/withdraw`),
}

export const clanQualityApi = {
  scan: () => http.post<any>('/api/clan/quality/scan'),
  fixSpan: (body: { issueIds?: number[]; all?: boolean }) => http.post<any>('/api/clan/quality/fix-span', body),
  merge: (body: { mainId: number; subId: number; issueIds?: number[] }) => http.post<any>('/api/clan/quality/merge', body),
  deleteOrphan: (body: { personId: number; issueIds?: number[] }) => http.post<any>('/api/clan/quality/delete-orphan', body),
  rollback: () => http.post<any>('/api/clan/quality/rollback'),
  setStatus: (id: number | string, target: string, reason?: string) =>
    http.post(`/api/clan/quality/issue/${id}/status`, { target, reason }),
}

export const clanReportApi = {
  person: (params?: Record<string, unknown>) => http.get<EntityPage>('/api/clan/report/person', params),
  genStats: (params?: Record<string, unknown>) => http.get<any[]>('/api/clan/report/gen-stats', params),
  branchStats: (params?: Record<string, unknown>) => http.get<EntityPage>('/api/clan/report/branch-stats', params),
  issueStats: (params?: Record<string, unknown>) => http.get<any[]>('/api/clan/report/issue-stats', params),
  overview: (params?: Record<string, unknown>) => http.get<any>('/api/clan/report/overview', params),
}

export const clanExportApi = {
  options: () => http.get<any>('/api/clan/export/options'),
  estimate: (body: any) => http.post<any>('/api/clan/export/estimate', body),
  validate: (body: any) => http.post<any>('/api/clan/export/validate', body),
  presets: () => http.get<any[]>('/api/clan/export/presets'),
  savePreset: (body: any) => http.post<any>('/api/clan/export/preset/save', body),
  renamePreset: (oldName: string, newName: string) =>
    http.post<any>('/api/clan/export/preset/rename', { oldName, newName }),
  deletePreset: (name: string) => http.post<any>('/api/clan/export/preset/delete', { name }),
  uploadAsset: async (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    const token = localStorage.getItem('cp_token')
    const resp = await fetch('/api/clan/export/asset', {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: fd,
    })
    const j = await resp.json()
    if (!resp.ok || j?.returnInfo?.returnCode !== 'SUC0000') {
      throw new Error(j?.returnInfo?.errorMsg || '上传图片失败')
    }
    return j.data as { path: string; name: string; size: number }
  },
  familyPdfBlob: async (body: any): Promise<Blob> => {
    const token = localStorage.getItem('cp_token')
    const resp = await fetch('/api/clan/export/family-pdf', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify(body),
    })
    if (!resp.ok) {
      let msg = `导出失败 (${resp.status})`
      try { const j = await resp.json(); msg = j?.returnInfo?.errorMsg || msg } catch { /* ignore */ }
      throw new Error(msg)
    }
    return resp.blob()
  },
}

export const clanToolApi = {
  kinshipCalculate: (basePersonId: number, includeMaternal = true) =>
    http.post<any>('/api/clan/kinship/calculate', { basePersonId, includeMaternal }),
  exportPersonData: (body: Record<string, unknown> = { scope: 'all' }) =>
    http.post<{ columns: string[]; rows: Record<string, string>[] }>('/api/clan/export/person-data', body),
  exportFamilyPDF: (body: Record<string, unknown> = {}) =>
    http.post('/api/clan/export/family-pdf', body),
  backupExport: (password: string) => http.post('/api/clan/backup/export', { password }),
  backupRestore: (password: string, fileBase64: string) =>
    http.post<any>('/api/clan/backup/restore', { password, fileBase64 }),
  dataReset: (confirmText: string) => http.post<any>('/api/clan/data/reset', { confirmText }),
  lineageTree: (rootId?: number) => http.get<any>('/api/clan/visual/lineage-tree', { rootId }),
  relationGraph: (limit = 800) => http.get<any>('/api/clan/visual/relation-graph', { limit }),
}

/** 下载二进制文件（自动带 Bearer token，绕过拦截器解包） */
export async function downloadBinary(path: string, body: Record<string, unknown>, fallbackName: string): Promise<void> {
  const token = localStorage.getItem('cp_token')
  const resp = await fetch(path, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify(body),
  })
  if (!resp.ok) {
    let msg = `下载失败 (${resp.status})`
    try {
      const j = await resp.json()
      msg = j?.returnInfo?.errorMsg || msg
    } catch {
      /* ignore */
    }
    throw new Error(msg)
  }
  const disp = resp.headers.get('Content-Disposition') || ''
  const m = disp.match(/filename\*=UTF-8''([^;]+)/i)
  const fileName = m ? decodeURIComponent(m[1]) : fallbackName
  const blob = await resp.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = fileName
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

export const clanWorkbenchApi = {
  todo: (params?: Record<string, unknown>) => http.get<EntityPage>('/api/workbench/todo', params),
  done: (params?: Record<string, unknown>) => http.get<EntityPage>('/api/workbench/done', params),
  requested: (params?: Record<string, unknown>) => http.get<EntityPage>('/api/workbench/requested', params),
  approve: (id: number, comment = '') => http.post(`/api/workbench/todo/${id}/approve`, { comment }),
  reject: (id: number, comment = '') => http.post(`/api/workbench/todo/${id}/reject`, { comment }),
  returnTask: (id: number, comment = '') => http.post(`/api/workbench/todo/${id}/return`, { comment }),
}

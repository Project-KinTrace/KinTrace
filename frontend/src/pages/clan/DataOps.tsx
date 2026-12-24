import { useState } from 'react'
import { Alert, Button, Card, Input, Modal, Space, Upload, message } from 'antd'
import { DownloadOutlined, UploadOutlined, ExclamationCircleOutlined, InboxOutlined } from '@ant-design/icons'
import { clanToolApi, downloadBinary } from '../../api/clan'
import { PageHead } from './common'

export default function DataOpsPage() {
  const [exportPwd, setExportPwd] = useState('')
  const [restorePwd, setRestorePwd] = useState('')
  const [restoreFile, setRestoreFile] = useState<File | null>(null)
  const [resetText, setResetText] = useState('')
  const [busy, setBusy] = useState(false)

  const doExport = async () => {
    if (!exportPwd || exportPwd.length < 4) { message.warning('请设置至少 4 位备份密码'); return }
    setBusy(true)
    try {
      await downloadBinary('/api/clan/backup/export', { password: exportPwd }, '族谱密码保护备份.clanbak')
      message.success('密码保护备份已导出（.clanbak）')
    } catch (e: any) { message.error(e.message || '备份失败') } finally { setBusy(false) }
  }

  const doRestore = () => Modal.confirm({
    title: '确认从备份恢复？',
    icon: <ExclamationCircleOutlined />,
    content: '恢复会先自动创建当前数据的快照，随后用备份文件覆盖全部业务数据。',
    onOk: async () => {
      if (!restoreFile) { message.warning('请先选择 .clanbak 文件'); return }
      if (!restorePwd) { message.warning('请输入备份密码'); return }
      setBusy(true)
      try {
        const b64 = await new Promise<string>((resolve, reject) => {
          const reader = new FileReader()
          reader.onload = () => resolve(String(reader.result || '').split(',')[1] || '')
          reader.onerror = reject
          reader.readAsDataURL(restoreFile)
        })
        await clanToolApi.backupRestore(restorePwd, b64)
        message.success('数据已恢复')
      } catch { /* 拦截器提示 */ } finally { setBusy(false) }
    },
  })

  const doReset = () => Modal.confirm({
    title: '危险操作：重置全部项目数据',
    icon: <ExclamationCircleOutlined style={{ color: '#A94442' }} />,
    content: '将清空全部人员、关系、导入批次、校验问题等业务数据（保留账号与权限）。重置前自动创建快照。',
    okButtonProps: { danger: true },
    onOk: async () => {
      setBusy(true)
      try { await clanToolApi.dataReset(resetText); message.success('项目数据已重置') }
      catch { /* 拦截器提示 */ } finally { setBusy(false) }
    },
  })

  return (
    <div>
      <PageHead title="备份恢复与重置" subtitle="AES-256-GCM 密码保护备份（.clanbak）；恢复与重置前自动创建快照" />
      <Alert type="warning" showIcon style={{ marginBottom: 16 }}
        message="请妥善保管备份密码：备份文件使用 PBKDF2 派生密钥加密，密码遗失无法恢复。" />
      <Space direction="vertical" style={{ width: '100%' }} size={16}>
        <Card title="导出密码保护备份">
          <Space wrap>
            <Input.Password style={{ width: 260 }} placeholder="设置备份密码（至少 4 位）"
              value={exportPwd} onChange={(e) => setExportPwd(e.target.value)} />
            <Button type="primary" icon={<DownloadOutlined />} loading={busy} onClick={doExport}>导出 .clanbak</Button>
          </Space>
        </Card>
        <Card title="从备份恢复">
          <Space direction="vertical" style={{ width: '100%' }} size={12}>
            <Upload.Dragger accept=".clanbak" maxCount={1} showUploadList={false}
              beforeUpload={(f) => { setRestoreFile(f); return false }}>
              <p className="ant-upload-drag-icon"><InboxOutlined /></p>
              <p className="ant-upload-text">{restoreFile ? `已选择：${restoreFile.name}` : '点击或拖拽 .clanbak 备份文件'}</p>
            </Upload.Dragger>
            <Space wrap>
              <Input.Password style={{ width: 260 }} placeholder="输入备份密码"
                value={restorePwd} onChange={(e) => setRestorePwd(e.target.value)} />
              <Button icon={<UploadOutlined />} loading={busy} onClick={doRestore}>恢复数据</Button>
            </Space>
          </Space>
        </Card>
        <Card title="重置项目数据" styles={{ header: { color: '#A94442' } }}>
          <Space wrap>
            <Input style={{ width: 260 }} placeholder="输入确认文本：确认重置"
              value={resetText} onChange={(e) => setResetText(e.target.value)} />
            <Button danger loading={busy} disabled={resetText !== '确认重置'} onClick={doReset}>重置全部项目数据</Button>
          </Space>
        </Card>
      </Space>
    </div>
  )
}

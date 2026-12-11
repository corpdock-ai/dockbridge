import { useEffect, useState } from 'react'
import {
  Cpu,
  Radio,
  RefreshCw,
  Save,
  Shield,
  Smartphone,
  Trash2,
} from 'lucide-react'
import { DockBridgeAPI, OnlineLog, RobotInfoData } from '../lib/api'

interface RobotsPageProps {
  selectedRobot: string
  knownRobots: string[]
  onSelectRobot: (robotId: string) => void
  refreshKey: number
}

export default function RobotsPage({
  selectedRobot,
  knownRobots,
  onSelectRobot,
  refreshKey,
}: RobotsPageProps) {
  const [info, setInfo] = useState<RobotInfoData | null>(null)
  const [logs, setLogs] = useState<OnlineLog[]>([])
  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)
  const [probeMsg, setProbeMsg] = useState('')
  const [toast, setToast] = useState<{ ok: boolean; text: string } | null>(null)

  const [openCallback, setOpenCallback] = useState(0)
  const [replyAll, setReplyAll] = useState('0')
  const [callbackUrl, setCallbackUrl] = useState('')
  const [encryptType, setEncryptType] = useState(0)
  const [secretKey, setSecretKey] = useState('')

  const load = async (rid: string) => {
    if (!rid) return
    setLoading(true)
    try {
      const [rInfo, rLogs] = await Promise.all([
        DockBridgeAPI.robotInfo(rid),
        DockBridgeAPI.onlineLogs(rid, 30),
      ])
      setInfo(rInfo.data)
      setOpenCallback(rInfo.data.openCallback ?? 0)
      setReplyAll(rInfo.data.replyAll ?? '0')
      setCallbackUrl(rInfo.data.callbackUrl ?? '')
      setEncryptType(rInfo.data.encryptType ?? 0)
      setLogs(rLogs.data ?? [])
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '加载机器人信息失败' })
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void load(selectedRobot)
  }, [selectedRobot, refreshKey])

  const handleSave = async () => {
    setSaving(true)
    setToast(null)
    try {
      await DockBridgeAPI.updateRobotInfo(selectedRobot, {
        openCallback,
        replyAll,
        callbackUrl: callbackUrl.trim(),
        encryptType,
        secretKey: secretKey.trim() || undefined,
      })
      setToast({ ok: true, text: `已保存 [${selectedRobot}] 的机器人配置并持久化至 SQLite` })
      setSecretKey('')
      await load(selectedRobot)
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '保存失败' })
    } finally {
      setSaving(false)
    }
  }

  const handleQuickCommand = async (type: number, label: string) => {
    setProbeMsg(`正在向 ${selectedRobot} 发送 ${label} (type=${type})...`)
    try {
      const res = await DockBridgeAPI.sendRawMessage(selectedRobot, [{ type }])
      const reqId = res.data
      for (let i = 0; i < 15; i++) {
        await new Promise((r) => setTimeout(r, 700))
        const st = await DockBridgeAPI.getCommand(reqId)
        if (st.command.status === 'succeeded' || st.command.status === 'failed') {
          setProbeMsg(
            `${label} [${st.command.status}] (${st.command.timeCost ?? st.command.latency_ms ?? 0}ms): ${
              st.command.resultData || st.command.errorReason || 'OK'
            }`,
          )
          return
        }
      }
      setProbeMsg(`${label} 已入队 (${reqId})，请前往审计日志查看结果`)
    } catch (e) {
      setProbeMsg(`${label} 失败：${e instanceof Error ? e.message : String(e)}`)
    }
  }

  const handleClearQueue = async () => {
    try {
      const res = await DockBridgeAPI.clearQueue(selectedRobot)
      setToast({ ok: true, text: `已下发清空队列指令 (${res.req_id ?? 'OK'})` })
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '清空队列失败' })
    }
  }

  return (
    <div className="space-y-6">
      {/* Robot Selector Bar */}
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#EBECEF] bg-white p-4 shadow-2xs">
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs font-medium text-[#8E95A2]">选择机器人：</span>
          {knownRobots.map((rid) => (
            <button
              key={rid}
              onClick={() => onSelectRobot(rid)}
              className={`rounded-lg px-3 py-1.5 text-xs font-medium transition ${
                rid === selectedRobot
                  ? 'bg-[#0D9468] text-white shadow-2xs'
                  : 'border border-[#EBECEF] bg-[#F8F9FA] text-[#52525B] hover:bg-[#F3F4F6]'
              }`}
            >
              {rid}
            </button>
          ))}
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <button
            onClick={() => void handleQuickCommand(513, '查硬件资源')}
            className="inline-flex items-center gap-1.5 rounded-lg border border-[#EBECEF] bg-white px-3 py-1.5 text-xs font-medium text-[#18181B] hover:bg-[#F8F9FA]"
          >
            <Cpu className="h-3.5 w-3.5 text-[#0D9468]" /> 查电量/企微版本 (513)
          </button>
          <button
            onClick={() => void handleQuickCommand(500, '查在线能力')}
            className="inline-flex items-center gap-1.5 rounded-lg border border-[#EBECEF] bg-white px-3 py-1.5 text-xs font-medium text-[#18181B] hover:bg-[#F8F9FA]"
          >
            <Radio className="h-3.5 w-3.5 text-[#0D9468]" /> 查支持指令 (500)
          </button>
          <button
            onClick={() => void handleClearQueue()}
            className="inline-flex items-center gap-1.5 rounded-lg border border-red-200 bg-red-50 px-3 py-1.5 text-xs font-medium text-red-700 hover:bg-red-100"
          >
            <Trash2 className="h-3.5 w-3.5" /> 清空队列
          </button>
          <button
            onClick={() => void load(selectedRobot)}
            className="inline-flex items-center gap-1.5 rounded-lg border border-[#EBECEF] bg-white px-2.5 py-1.5 text-xs text-[#52525B] hover:bg-[#F8F9FA]"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
          </button>
        </div>
      </div>

      {probeMsg && (
        <div className="rounded-xl border border-[#C5E6D8] bg-[#F6FBF9] px-4 py-3 font-mono text-xs text-[#0B7A56]">
          {probeMsg}
        </div>
      )}

      {toast && (
        <div
          className={`rounded-xl border px-4 py-3 text-xs ${
            toast.ok
              ? 'border-[#C5E6D8] bg-[#EEF7F3] text-[#0B7A56]'
              : 'border-red-200 bg-red-50 text-red-700'
          }`}
        >
          {toast.text}
        </div>
      )}

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        {/* Robot Config Form */}
        <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
          <div className="mb-4 flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Smartphone className="h-4 w-4 text-[#0D9468]" />
              <h3 className="text-sm font-semibold text-[#18181B]">
                机器人基础配置（WorkTool 兼容）
              </h3>
            </div>
            <span
              className={`rounded-full px-2.5 py-0.5 text-[11px] font-medium ${
                info?.online ? 'bg-[#EEF7F3] text-[#0B7A56]' : 'bg-[#F3F4F6] text-[#52525B]'
              }`}
            >
              {info?.online ? `在线 · ${info.remoteAddr ?? ''}` : '离线'}
            </span>
          </div>

          <div className="space-y-4 text-xs">
            <div className="grid grid-cols-2 gap-3">
              <label className="flex items-center justify-between rounded-xl border border-[#EBECEF] bg-[#F8F9FA] px-3.5 py-3">
                <div>
                  <div className="font-medium text-[#18181B]">开启新消息回调</div>
                  <div className="text-[11px] text-[#8E95A2]">openCallback</div>
                </div>
                <input
                  type="checkbox"
                  checked={openCallback === 1}
                  onChange={(e) => setOpenCallback(e.target.checked ? 1 : 0)}
                  className="h-4 w-4 accent-[#0D9468]"
                />
              </label>

              <label className="flex items-center justify-between rounded-xl border border-[#EBECEF] bg-[#F8F9FA] px-3.5 py-3">
                <div>
                  <div className="font-medium text-[#18181B]">自动回复全部消息</div>
                  <div className="text-[11px] text-[#8E95A2]">replyAll (0=仅@我)</div>
                </div>
                <input
                  type="checkbox"
                  checked={replyAll === '1'}
                  onChange={(e) => setReplyAll(e.target.checked ? '1' : '0')}
                  className="h-4 w-4 accent-[#0D9468]"
                />
              </label>
            </div>

            <div>
              <label className="mb-1.5 block font-medium text-[#18181B]">
                第三方 QA / CorpDock Webhook 回调地址（callbackUrl）
              </label>
              <input
                type="text"
                value={callbackUrl}
                onChange={(e) => setCallbackUrl(e.target.value)}
                placeholder="http://127.0.0.1:8787/thirdQa2 或 CorpDock Webhook URL"
                className="w-full rounded-xl border border-[#EBECEF] bg-white px-3 py-2 text-xs text-[#18181B] outline-none focus:border-[#0D9468]"
              />
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="mb-1.5 block font-medium text-[#18181B]">回调加密方式</label>
                <select
                  value={encryptType}
                  onChange={(e) => setEncryptType(Number(e.target.value))}
                  className="w-full rounded-xl border border-[#EBECEF] bg-white px-3 py-2 text-xs text-[#18181B] outline-none focus:border-[#0D9468]"
                >
                  <option value={0}>0 · 明文传输（自托管内网推荐）</option>
                  <option value={1}>1 · AES 加密（需填写 SecretKey）</option>
                </select>
              </div>
              <div>
                <label className="mb-1.5 block font-medium text-[#18181B]">
                  加密密钥 {info?.hasSecretKey ? '(已配置)' : '(可选)'}
                </label>
                <input
                  type="password"
                  value={secretKey}
                  onChange={(e) => setSecretKey(e.target.value)}
                  placeholder="留空则保持原密钥不变"
                  className="w-full rounded-xl border border-[#EBECEF] bg-white px-3 py-2 text-xs text-[#18181B] outline-none focus:border-[#0D9468]"
                />
              </div>
            </div>

            <div className="flex justify-end pt-2">
              <button
                onClick={() => void handleSave()}
                disabled={saving}
                className="inline-flex items-center gap-1.5 rounded-xl bg-[#0D9468] px-4 py-2 text-xs font-medium text-white shadow-2xs hover:bg-[#0A7C57] disabled:opacity-50"
              >
                <Save className="h-3.5 w-3.5" />
                {saving ? '保存中...' : '保存配置'}
              </button>
            </div>
          </div>
        </div>

        {/* Online / Offline History */}
        <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
          <div className="mb-4 flex items-center gap-2">
            <Shield className="h-4 w-4 text-[#0D9468]" />
            <h3 className="text-sm font-semibold text-[#18181B]">设备上下线历史日志</h3>
          </div>

          <div className="max-h-80 overflow-y-auto">
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[#EBECEF] text-[#8E95A2]">
                  <th className="pb-2 font-medium">事件</th>
                  <th className="pb-2 font-medium">来源地址</th>
                  <th className="pb-2 text-right font-medium">时间</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#F3F4F6]">
                {logs.map((l) => (
                  <tr key={l.id} className="hover:bg-[#F8F9FA]">
                    <td className="py-2.5">
                      <span
                        className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${
                          l.event === 'online'
                            ? 'bg-[#EEF7F3] text-[#0B7A56]'
                            : 'bg-zinc-100 text-zinc-600'
                        }`}
                      >
                        {l.event === 'online' ? '上线' : '离线'}
                      </span>
                    </td>
                    <td className="py-2.5 font-mono text-[#52525B]">{l.remoteAddr || '-'}</td>
                    <td className="py-2.5 text-right text-[#8E95A2]">
                      {new Date(l.createTime).toLocaleString('zh-CN')}
                    </td>
                  </tr>
                ))}
                {logs.length === 0 && (
                  <tr>
                    <td colSpan={3} className="py-10 text-center text-[#8E95A2]">
                      暂无上下线记录
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  )
}

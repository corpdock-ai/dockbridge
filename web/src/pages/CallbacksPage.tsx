import { useEffect, useState } from 'react'
import { Check, Copy, Link2, Plus, Send, Sparkles, Trash2 } from 'lucide-react'
import { CallbackBinding, DockBridgeAPI, loadGatewayConfig } from '../lib/api'
import { CALLBACK_TYPES } from '../lib/commands'

interface CallbacksPageProps {
  selectedRobot: string
  refreshKey: number
}

export default function CallbacksPage({ selectedRobot, refreshKey }: CallbacksPageProps) {
  const [bindings, setBindings] = useState<CallbackBinding[]>([])
  const [cbType, setCbType] = useState(1)
  const [cbUrl, setCbUrl] = useState('http://127.0.0.1:8787/thirdQa3')
  const [toast, setToast] = useState<{ ok: boolean; text: string } | null>(null)
  const [qaReply, setQaReply] = useState('')
  const [copiedSnippet, setCopiedSnippet] = useState(false)
  const [bootGroup, setBootGroup] = useState('CorpDock 业务联调组')
  const [bootAgent, setBootAgent] = useState('CorpDock 多模态助手')
  const [bootRooms, setBootRooms] = useState('1群, 2群')
  const [bootWebhook, setBootWebhook] = useState('http://127.0.0.1:8080/api/v1/channels/dockbridge/webhook')
  const [bootResp, setBootResp] = useState('')

  const load = async () => {
    if (!selectedRobot) return
    try {
      const res = await DockBridgeAPI.callbacks(selectedRobot)
      setBindings(res.data ?? [])
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '加载回调失败' })
    }
  }

  useEffect(() => {
    void load()
  }, [selectedRobot, refreshKey])

  const handleBind = async () => {
    if (!cbUrl.trim()) return
    try {
      await DockBridgeAPI.bindCallback(selectedRobot, cbType, cbUrl.trim())
      setToast({ ok: true, text: `已绑定 type=${cbType} 回调地址` })
      await load()
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '绑定失败' })
    }
  }

  const handleDelete = async (type: number) => {
    try {
      await DockBridgeAPI.deleteCallback(selectedRobot, type)
      setToast({ ok: true, text: `已移除 type=${type} 回调绑定` })
      await load()
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '删除失败' })
    }
  }

  const handleTestQa2 = async () => {
    try {
      const res = await DockBridgeAPI.testThirdQa2('你好 DockBridge，测试内置问答回调')
      setQaReply(JSON.stringify(res, null, 2))
    } catch (e) {
      setQaReply(`调用失败：${e instanceof Error ? e.message : String(e)}`)
    }
  }

  const handleCorpDockBootstrap = async () => {
    try {
      const res = await DockBridgeAPI.corpdockBootstrap({
        agentName: bootAgent.trim(),
        webhookUrl: bootWebhook.trim(),
        groupName: bootGroup.trim(),
        robotId: selectedRobot || 'android-11-bot',
        roomNames: bootRooms
          .split(/[,，]/)
          .map((s) => s.trim())
          .filter(Boolean),
        replyMode: 'at_only',
      })
      setBootResp(JSON.stringify(res, null, 2))
      setToast({ ok: true, text: 'CorpDock 一键对接成功！业务分组、群聊绑定与回调已写入 PostgreSQL' })
      await load()
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '一键对接失败' })
    }
  }

  const cfg = loadGatewayConfig()
  const corpdockEnvSnippet = `# CorpDock 一键接入开放接口（自动建业务分组 + 绑群 + 绑回调）
POST ${cfg.baseUrl.trim() || 'http://127.0.0.1:8787'}/api/v1/integration/corpdock/bootstrap
Authorization: Bearer ${cfg.token || 'change-me'}

# 查询所有业务分组、纳管群聊与在线机器人状态
GET  ${cfg.baseUrl.trim() || 'http://127.0.0.1:8787'}/api/v1/integration/overview

# 按业务分组一键群发消息/图片（所有群聊与聊天记录在本平台全程可视）
POST ${cfg.baseUrl.trim() || 'http://127.0.0.1:8787'}/api/v1/groups/{groupId}/broadcast`

  return (
    <div className="space-y-6">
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
        {/* Callback Bindings */}
        <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
          <div className="mb-4 flex items-center gap-2">
            <Link2 className="h-4 w-4 text-[#0D9468]" />
            <h3 className="text-sm font-semibold text-[#18181B]">
              Webhook 回调绑定（{selectedRobot}）
            </h3>
          </div>

          <div className="space-y-3 rounded-xl border border-[#EBECEF] bg-[#F8F9FA] p-3.5 text-xs">
            <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-3">
              <select
                value={cbType}
                onChange={(e) => setCbType(Number(e.target.value))}
                className="h-9 rounded-xl border border-[#EBECEF] bg-white px-2.5 text-xs outline-none focus:border-[#0D9468]"
              >
                {CALLBACK_TYPES.map((t) => (
                  <option key={t.type} value={t.type}>
                    type={t.type} {t.label}
                  </option>
                ))}
              </select>
              <input
                type="text"
                value={cbUrl}
                onChange={(e) => setCbUrl(e.target.value)}
                placeholder="https://your-agent.example.com/webhook"
                className="rounded-xl border border-[#EBECEF] bg-white px-3 py-2 text-xs outline-none focus:border-[#0D9468] sm:col-span-2"
              />
            </div>
            <div className="flex items-center justify-between">
              <span className="text-[11px] text-[#8E95A2]">
                {CALLBACK_TYPES.find((t) => t.type === cbType)?.desc}
              </span>
              <button
                onClick={() => void handleBind()}
                className="inline-flex shrink-0 items-center gap-1 rounded-xl bg-[#0D9468] px-3.5 py-1.5 text-xs font-medium text-white hover:bg-[#0A7C57]"
              >
                <Plus className="h-3.5 w-3.5" /> 绑定 / 更新
              </button>
            </div>
          </div>

          <div className="mt-4 space-y-2">
            {bindings.map((b) => {
              const meta = CALLBACK_TYPES.find((t) => t.type === b.type)
              return (
                <div
                  key={b.type}
                  className="flex items-center justify-between gap-3 rounded-xl border border-[#EBECEF] bg-white px-3.5 py-3 text-xs"
                >
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="rounded-md bg-[#EEF7F3] px-1.5 py-0.5 font-mono text-[11px] font-semibold text-[#0B7A56]">
                        type={b.type}
                      </span>
                      <span className="font-medium text-[#18181B]">{meta?.label ?? '自定义回调'}</span>
                    </div>
                    <div className="mt-1 truncate font-mono text-[11px] text-[#52525B]">
                      {b.callBackUrl}
                    </div>
                  </div>
                  <button
                    onClick={() => void handleDelete(b.type)}
                    className="rounded-lg p-1.5 text-[#8E95A2] hover:bg-red-50 hover:text-red-600"
                    title="移除绑定"
                  >
                    <Trash2 className="h-4 w-4" />
                  </button>
                </div>
              )
            })}
            {bindings.length === 0 && (
              <div className="rounded-xl border border-dashed border-[#EBECEF] py-8 text-center text-xs text-[#8E95A2]">
                暂未绑定任何回调地址，上方可直接新增
              </div>
            )}
          </div>
        </div>

        {/* CorpDock Integration + Built-in QA Demo */}
        <div className="space-y-6">
          <div className="rounded-2xl border border-[#C5E6D8] bg-[#F6FBF9] p-5 shadow-2xs">
            <div className="mb-3 flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Sparkles className="h-4 w-4 text-[#0D9468]" />
                <h3 className="text-sm font-semibold text-[#18181B]">CorpDock 多模态大脑联动配置</h3>
              </div>
              <button
                onClick={() => {
                  void navigator.clipboard.writeText(corpdockEnvSnippet)
                  setCopiedSnippet(true)
                  setTimeout(() => setCopiedSnippet(false), 1800)
                }}
                className="inline-flex items-center gap-1 rounded-lg border border-[#C5E6D8] bg-white px-2.5 py-1 text-[11px] font-medium text-[#0B7A56] hover:bg-[#EEF7F3]"
              >
                {copiedSnippet ? <Check className="h-3 w-3" /> : <Copy className="h-3 w-3" />}
                {copiedSnippet ? '已复制' : '复制配置'}
              </button>
            </div>
            <p className="mb-3 text-xs text-[#52525B]">
              DockBridge 作为独立企微通道层运行，CorpDock Agent 只需通过标准 HTTP / OpenAI 兼容接口双向对接，解耦无侵入。
            </p>
            <pre className="overflow-x-auto rounded-xl border border-[#C5E6D8] bg-white p-3.5 font-mono text-[11px] leading-relaxed text-[#18181B]">
              {corpdockEnvSnippet}
            </pre>

            <div className="mt-4 space-y-2 border-t border-[#C5E6D8] pt-3.5 text-xs">
              <div className="font-medium text-[#18181B]">模拟 CorpDock 一键建组绑定（实测 Bootstrap 接口）</div>
              <div className="grid grid-cols-2 gap-2">
                <input
                  value={bootGroup}
                  onChange={(e) => setBootGroup(e.target.value)}
                  placeholder="业务分组名"
                  className="rounded-xl border border-[#C5E6D8] bg-white px-2.5 py-1.5 text-xs outline-none"
                />
                <input
                  value={bootAgent}
                  onChange={(e) => setBootAgent(e.target.value)}
                  placeholder="Agent 名称"
                  className="rounded-xl border border-[#C5E6D8] bg-white px-2.5 py-1.5 text-xs outline-none"
                />
              </div>
              <input
                value={bootRooms}
                onChange={(e) => setBootRooms(e.target.value)}
                placeholder="绑定群聊名，逗号分隔（如 1群, 2群）"
                className="w-full rounded-xl border border-[#C5E6D8] bg-white px-2.5 py-1.5 text-xs outline-none"
              />
              <div className="flex gap-2">
                <input
                  value={bootWebhook}
                  onChange={(e) => setBootWebhook(e.target.value)}
                  placeholder="CorpDock Webhook URL"
                  className="flex-1 rounded-xl border border-[#C5E6D8] bg-white px-2.5 py-1.5 font-mono text-[11px] outline-none"
                />
                <button
                  onClick={() => void handleCorpDockBootstrap()}
                  className="shrink-0 rounded-xl bg-[#0D9468] px-3.5 py-1.5 text-xs font-medium text-white hover:bg-[#0A7C57]"
                >
                  一键联调
                </button>
              </div>
              {bootResp && (
                <pre className="max-h-40 overflow-auto rounded-xl border border-[#C5E6D8] bg-white p-2.5 font-mono text-[10px] text-[#0B7A56]">
                  {bootResp}
                </pre>
              )}
            </div>
          </div>

          <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
            <div className="mb-3 flex items-center justify-between">
              <div>
                <h3 className="text-sm font-semibold text-[#18181B]">内置问答回调联调（/thirdQa2）</h3>
                <p className="mt-0.5 text-xs text-[#8E95A2]">一键验证 WorkTool 兼容问答回调响应格式</p>
              </div>
              <button
                onClick={() => void handleTestQa2()}
                className="inline-flex items-center gap-1.5 rounded-xl border border-[#EBECEF] bg-white px-3 py-1.5 text-xs font-medium text-[#18181B] hover:bg-[#F8F9FA]"
              >
                <Send className="h-3.5 w-3.5 text-[#0D9468]" /> 发送测试
              </button>
            </div>
            {qaReply && (
              <pre className="max-h-44 overflow-auto rounded-xl bg-[#F8F9FA] p-3 font-mono text-[11px] text-[#18181B]">
                {qaReply}
              </pre>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}

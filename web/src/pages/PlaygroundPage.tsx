import { useMemo, useState } from 'react'
import {
  Check,
  CheckCircle2,
  Copy,
  ImagePlus,
  Play,
  RotateCcw,
  Search,
  XCircle,
} from 'lucide-react'
import { CommandRecord, DockBridgeAPI, loadGatewayConfig } from '../lib/api'
import {
  CATEGORY_LABELS,
  CommandCategory,
  CommandMeta,
  WORKTOOL_COMMANDS,
} from '../lib/commands'

interface PlaygroundPageProps {
  selectedRobot: string
}

export default function PlaygroundPage({ selectedRobot }: PlaygroundPageProps) {
  const [category, setCategory] = useState<'all' | CommandCategory>('all')
  const [query, setQuery] = useState('')
  const [selected, setSelected] = useState<CommandMeta>(WORKTOOL_COMMANDS[0])
  const [payloadText, setPayloadText] = useState(() =>
    JSON.stringify(WORKTOOL_COMMANDS[0].template, null, 2),
  )
  const [priorityHigh, setPriorityHigh] = useState(false)
  const [priorityNum, setPriorityNum] = useState(0)
  const [running, setRunning] = useState(false)
  const [result, setResult] = useState<CommandRecord | null>(null)
  const [errorText, setErrorText] = useState('')
  const [copied, setCopied] = useState(false)

  const filtered = useMemo(() => {
    return WORKTOOL_COMMANDS.filter((c) => {
      if (category !== 'all' && c.category !== category) return false
      if (!query.trim()) return true
      const q = query.trim().toLowerCase()
      return (
        String(c.type).includes(q) ||
        c.name.toLowerCase().includes(q) ||
        c.desc.toLowerCase().includes(q)
      )
    })
  }, [category, query])

  const handleSelectCmd = (cmd: CommandMeta) => {
    setSelected(cmd)
    setPayloadText(JSON.stringify(cmd.template, null, 2))
    setResult(null)
    setErrorText('')
  }

  const buildCommandObj = (): Record<string, unknown> => {
    const obj = JSON.parse(payloadText) as Record<string, unknown>
    if (priorityHigh) obj.up = true
    if (priorityNum > 0) obj.priority = priorityNum
    return obj
  }

  const handleExecute = async () => {
    setErrorText('')
    setResult(null)
    let item: Record<string, unknown>
    try {
      item = buildCommandObj()
    } catch (e) {
      setErrorText(`JSON 语法错误：${e instanceof Error ? e.message : String(e)}`)
      return
    }

    setRunning(true)
    try {
      const res = await DockBridgeAPI.sendRawMessage(selectedRobot, [item])
      const reqId = res.data
      for (let i = 0; i < 35; i++) {
        await new Promise((r) => setTimeout(r, 800))
        const st = await DockBridgeAPI.getCommand(reqId)
        setResult(st.command)
        if (st.command.status === 'succeeded' || st.command.status === 'failed') {
          break
        }
      }
    } catch (e) {
      setErrorText(e instanceof Error ? e.message : '指令下发失败')
    } finally {
      setRunning(false)
    }
  }

  const handleCopyCurl = () => {
    try {
      const item = buildCommandObj()
      const cfg = loadGatewayConfig()
      const base = cfg.baseUrl.trim() || window.location.origin
      const body = JSON.stringify({ socketType: 2, list: [item] })
      const cmd = `curl -s -X POST -H "Authorization: Bearer ${cfg.token || 'change-me'}" -H "Content-Type: application/json" "${base}/wework/sendRawMessage?robotId=${selectedRobot}" -d '${body}'`
      void navigator.clipboard.writeText(cmd)
      setCopied(true)
      setTimeout(() => setCopied(false), 1800)
    } catch {
      setErrorText('当前 JSON 格式无效，无法生成 cURL')
    }
  }

  const handlePickImage = (file: File | undefined) => {
    if (!file) return
    const reader = new FileReader()
    reader.onload = () => {
      const dataUrl = String(reader.result ?? '')
      const pureB64 = dataUrl.includes('base64,') ? dataUrl.split('base64,')[1] : dataUrl
      try {
        const obj = JSON.parse(payloadText) as Record<string, unknown>
        obj.fileType = 'image'
        obj.objectName = file.name
        obj.imageBase64 = pureB64
        delete obj.fileUrl
        setPayloadText(JSON.stringify(obj, null, 2))
      } catch {
        // ignore
      }
    }
    reader.readAsDataURL(file)
  }

  const qrPreview = useMemo(() => {
    const raw = result?.resultData || result?.result_data
    if (!raw) return null
    try {
      const parsed = JSON.parse(raw) as { qrBase64?: string }
      if (parsed.qrBase64) return `data:image/png;base64,${parsed.qrBase64}`
    } catch {
      // not JSON
    }
    return null
  }, [result])

  return (
    <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
      {/* Left: 28 Commands Catalog */}
      <div className="flex flex-col rounded-2xl border border-[#EBECEF] bg-white p-4 shadow-2xs lg:col-span-5">
        <div className="relative mb-3">
          <Search className="pointer-events-none absolute top-2.5 left-3 h-4 w-4 text-[#8E95A2]" />
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="搜索 28 个 WorkTool 推荐指令（如 203 / 发图 / 撤回）..."
            className="w-full rounded-xl border border-[#EBECEF] bg-[#F8F9FA] py-2 pr-3 pl-9 text-xs text-[#18181B] outline-none focus:border-[#0D9468] focus:bg-white"
          />
        </div>

        <div className="mb-3 flex flex-wrap gap-1.5">
          <button
            onClick={() => setCategory('all')}
            className={`rounded-lg px-2.5 py-1 text-[11px] font-medium transition ${
              category === 'all'
                ? 'bg-[#0D9468] text-white'
                : 'bg-[#F3F4F6] text-[#52525B] hover:bg-[#EBECEF]'
            }`}
          >
            全部 ({WORKTOOL_COMMANDS.length})
          </button>
          {(Object.keys(CATEGORY_LABELS) as CommandCategory[]).map((cat) => (
            <button
              key={cat}
              onClick={() => setCategory(cat)}
              className={`rounded-lg px-2.5 py-1 text-[11px] font-medium transition ${
                category === cat
                  ? 'bg-[#0D9468] text-white'
                  : 'bg-[#F3F4F6] text-[#52525B] hover:bg-[#EBECEF]'
              }`}
            >
              {CATEGORY_LABELS[cat]}
            </button>
          ))}
        </div>

        <div className="max-h-[560px] space-y-1.5 overflow-y-auto pr-1">
          {filtered.map((cmd) => {
            const active = cmd.type === selected.type
            return (
              <button
                key={cmd.type}
                onClick={() => handleSelectCmd(cmd)}
                className={`w-full rounded-xl border p-3 text-left transition ${
                  active
                    ? 'border-[#C5E6D8] bg-[#F6FBF9]'
                    : 'border-transparent hover:border-[#EBECEF] hover:bg-[#F8F9FA]'
                }`}
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <span
                      className={`rounded-md px-1.5 py-0.5 font-mono text-[11px] font-semibold ${
                        active ? 'bg-[#0D9468] text-white' : 'bg-[#F3F4F6] text-[#18181B]'
                      }`}
                    >
                      {cmd.type}
                    </span>
                    <span className="text-xs font-medium text-[#18181B]">{cmd.name}</span>
                  </div>
                  <VerifiedBadge status={cmd.verified} />
                </div>
                <p className="mt-1 line-clamp-1 text-[11px] text-[#8E95A2]">{cmd.desc}</p>
              </button>
            )
          })}
        </div>
      </div>

      {/* Right: Interactive Payload Editor & Live Result */}
      <div className="space-y-4 lg:col-span-7">
        <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
          <div className="flex flex-wrap items-start justify-between gap-3 border-b border-[#EBECEF] pb-4">
            <div>
              <div className="flex items-center gap-2">
                <span className="rounded-lg bg-[#EEF7F3] px-2 py-0.5 font-mono text-xs font-semibold text-[#0B7A56]">
                  type={selected.type}
                </span>
                <h3 className="text-sm font-semibold text-[#18181B]">{selected.name}</h3>
                <VerifiedBadge status={selected.verified} />
              </div>
              <p className="mt-1 text-xs text-[#52525B]">{selected.desc}</p>
            </div>
            <div className="text-right text-[11px] text-[#8E95A2]">
              目标设备：<span className="font-mono font-medium text-[#18181B]">{selectedRobot}</span>
            </div>
          </div>

          {/* Priority Controls + Local Image Helper */}
          <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
            <div className="flex flex-wrap items-center gap-4 text-xs">
              <label className="inline-flex items-center gap-1.5 text-[#52525B]">
                <input
                  type="checkbox"
                  checked={priorityHigh}
                  onChange={(e) => setPriorityHigh(e.target.checked)}
                  className="h-3.5 w-3.5 accent-[#0D9468]"
                />
                插队优先 (up)
              </label>
              <label className="inline-flex items-center gap-1.5 text-[#52525B]">
                优先级 (0–10000)：
                <input
                  type="number"
                  min={0}
                  max={10000}
                  value={priorityNum}
                  onChange={(e) => setPriorityNum(Number(e.target.value))}
                  className="w-20 rounded-lg border border-[#EBECEF] px-2 py-1 font-mono text-xs outline-none focus:border-[#0D9468]"
                />
              </label>
            </div>

            {(selected.type === 218 || selected.type === 243) && (
              <label className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border border-[#C5E6D8] bg-[#EEF7F3] px-2.5 py-1 text-xs font-medium text-[#0B7A56] hover:bg-[#dff2ea]">
                <ImagePlus className="h-3.5 w-3.5" />
                选本地图片转 Base64
                <input
                  type="file"
                  accept="image/*"
                  className="hidden"
                  onChange={(e) => handlePickImage(e.target.files?.[0])}
                />
              </label>
            )}
          </div>

          {/* JSON Editor */}
          <div className="mt-3">
            <textarea
              value={payloadText}
              onChange={(e) => setPayloadText(e.target.value)}
              rows={11}
              spellCheck={false}
              className="w-full rounded-xl border border-[#EBECEF] bg-[#F8F9FA] p-3.5 font-mono text-xs leading-relaxed text-[#18181B] outline-none focus:border-[#0D9468] focus:bg-white"
            />
          </div>

          {/* Action Buttons */}
          <div className="mt-4 flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <button
                onClick={() => void handleExecute()}
                disabled={running}
                className="inline-flex items-center gap-1.5 rounded-xl bg-[#0D9468] px-4 py-2 text-xs font-medium text-white shadow-2xs transition hover:bg-[#0A7C57] disabled:opacity-50"
              >
                <Play className="h-3.5 w-3.5" />
                {running ? '真机执行中...' : '立即下发执行'}
              </button>
              <button
                onClick={handleCopyCurl}
                className="inline-flex items-center gap-1.5 rounded-xl border border-[#EBECEF] bg-white px-3 py-2 text-xs font-medium text-[#52525B] hover:bg-[#F8F9FA]"
              >
                {copied ? <Check className="h-3.5 w-3.5 text-[#0D9468]" /> : <Copy className="h-3.5 w-3.5" />}
                {copied ? '已复制 cURL' : '复制 cURL'}
              </button>
            </div>

            <button
              onClick={() => handleSelectCmd(selected)}
              className="inline-flex items-center gap-1 text-xs text-[#8E95A2] hover:text-[#18181B]"
            >
              <RotateCcw className="h-3.5 w-3.5" /> 重置模板
            </button>
          </div>
        </div>

        {/* Execution Output */}
        {(errorText || result) && (
          <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
            <h4 className="mb-3 text-xs font-semibold text-[#18181B]">实时执行回执</h4>
            {errorText && (
              <div className="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs text-red-700">
                {errorText}
              </div>
            )}
            {result && (
              <div className="space-y-3 text-xs">
                <div className="flex flex-wrap items-center gap-3">
                  <span
                    className={`inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 font-medium ${
                      result.status === 'succeeded'
                        ? 'bg-[#EEF7F3] text-[#0B7A56]'
                        : result.status === 'failed'
                          ? 'bg-red-50 text-red-600'
                          : 'bg-amber-50 text-amber-700'
                    }`}
                  >
                    {result.status === 'succeeded' ? (
                      <CheckCircle2 className="h-3.5 w-3.5" />
                    ) : (
                      <XCircle className="h-3.5 w-3.5" />
                    )}
                    {result.status}
                  </span>
                  <span className="font-mono text-[#52525B]">
                    ID: {result.messageId ?? result.req_id}
                  </span>
                  <span className="font-mono text-[#8E95A2]">
                    耗时: {result.timeCost ?? result.latency_ms ?? 0} ms
                  </span>
                </div>

                {(result.errorReason || result.error_msg) && (
                  <div className="rounded-xl bg-red-50 p-3 text-red-700">
                    失败原因：{result.errorReason || result.error_msg}
                  </div>
                )}

                {(result.resultData || result.result_data) && (
                  <div>
                    <div className="mb-1 text-[11px] font-medium text-[#8E95A2]">
                      回传数据（resultData）：
                    </div>
                    <pre className="max-h-56 overflow-auto rounded-xl bg-[#F8F9FA] p-3 font-mono text-[11px] text-[#18181B]">
                      {prettyJsonOrRaw(result.resultData || result.result_data || '')}
                    </pre>
                  </div>
                )}

                {qrPreview && (
                  <div className="pt-2">
                    <div className="mb-1.5 text-[11px] font-medium text-[#8E95A2]">群二维码预览：</div>
                    <img
                      src={qrPreview}
                      alt="Group QR"
                      className="max-h-64 rounded-xl border border-[#EBECEF]"
                    />
                  </div>
                )}
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  )
}

function VerifiedBadge({ status }: { status: CommandMeta['verified'] }) {
  if (status === 'verified') {
    return (
      <span className="rounded-full bg-[#EEF7F3] px-2 py-0.5 text-[10px] font-medium text-[#0B7A56]">
        真机已验真
      </span>
    )
  }
  if (status === 'partial') {
    return (
      <span className="rounded-full bg-amber-50 px-2 py-0.5 text-[10px] font-medium text-amber-700">
        部分已校准
      </span>
    )
  }
  return (
    <span className="rounded-full bg-[#F3F4F6] px-2 py-0.5 text-[10px] font-medium text-[#52525B]">
      已注册
    </span>
  )
}

function prettyJsonOrRaw(raw: string): string {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}

import { useEffect, useState } from 'react'
import { CheckCircle2, Code2, RefreshCw, Save, Wand2 } from 'lucide-react'
import { DockBridgeAPI } from '../lib/api'

interface RulesPageProps {
  refreshKey: number
}

export default function RulesPage({ refreshKey }: RulesPageProps) {
  const [rawJson, setRawJson] = useState('')
  const [ruleVersion, setRuleVersion] = useState('')
  const [targetPkg, setTargetPkg] = useState('')
  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)
  const [toast, setToast] = useState<{ ok: boolean; text: string } | null>(null)

  const load = async () => {
    setLoading(true)
    setToast(null)
    try {
      const obj = await DockBridgeAPI.getRules()
      setRawJson(JSON.stringify(obj, null, 2))
      setRuleVersion(String(obj.rule_version ?? ''))
      setTargetPkg(String(obj.target_package ?? ''))
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '读取规则文件失败' })
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void load()
  }, [refreshKey])

  const handleFormat = () => {
    try {
      const parsed = JSON.parse(rawJson)
      setRawJson(JSON.stringify(parsed, null, 2))
      setToast({ ok: true, text: 'JSON 格式校验通过并已美化' })
    } catch (e) {
      setToast({ ok: false, text: `JSON 语法错误：${e instanceof Error ? e.message : String(e)}` })
    }
  }

  const handleSaveAndBroadcast = async () => {
    try {
      JSON.parse(rawJson)
    } catch (e) {
      setToast({ ok: false, text: `无法保存，JSON 语法错误：${e instanceof Error ? e.message : String(e)}` })
      return
    }
    setSaving(true)
    try {
      const res = await DockBridgeAPI.updateRules(rawJson)
      setToast({
        ok: true,
        text: `规则已保存至磁盘并实时热推给 ${res.pushed_devices} 台在线手机（无需重编 APK）`,
      })
      await load()
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '保存规则失败' })
    } finally {
      setSaving(false)
    }
  }

  const handleReloadOnly = async () => {
    try {
      const res = await DockBridgeAPI.reloadRules()
      setToast({ ok: true, text: `已从磁盘重载规则并广播至 ${res.pushed_devices} 台在线设备` })
      await load()
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '重载失败' })
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#EBECEF] bg-white p-4 shadow-2xs">
        <div className="flex flex-wrap items-center gap-2.5">
          <Code2 className="h-4 w-4 text-[#0D9468]" />
          <span className="text-sm font-semibold text-[#18181B]">外置企微控件规则热更新</span>
          {ruleVersion && (
            <span className="rounded-full bg-[#EEF7F3] px-2.5 py-0.5 font-mono text-[11px] font-medium text-[#0B7A56]">
              {ruleVersion}
            </span>
          )}
          {targetPkg && (
            <span className="rounded-full bg-[#F3F4F6] px-2.5 py-0.5 font-mono text-[11px] text-[#52525B]">
              {targetPkg}
            </span>
          )}
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            onClick={handleFormat}
            className="inline-flex items-center gap-1.5 rounded-xl border border-[#EBECEF] bg-white px-3 py-1.5 text-xs font-medium text-[#52525B] hover:bg-[#F8F9FA]"
          >
            <Wand2 className="h-3.5 w-3.5" /> 格式化校验
          </button>
          <button
            onClick={() => void handleReloadOnly()}
            disabled={loading}
            className="inline-flex items-center gap-1.5 rounded-xl border border-[#EBECEF] bg-white px-3 py-1.5 text-xs font-medium text-[#52525B] hover:bg-[#F8F9FA]"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} /> 从磁盘重载
          </button>
          <button
            onClick={() => void handleSaveAndBroadcast()}
            disabled={saving}
            className="inline-flex items-center gap-1.5 rounded-xl bg-[#0D9468] px-4 py-1.5 text-xs font-medium text-white shadow-2xs hover:bg-[#0A7C57] disabled:opacity-50"
          >
            <Save className="h-3.5 w-3.5" />
            {saving ? '热推中...' : '保存并热推到手机'}
          </button>
        </div>
      </div>

      {toast && (
        <div
          className={`flex items-center gap-2 rounded-xl border px-4 py-3 text-xs ${
            toast.ok
              ? 'border-[#C5E6D8] bg-[#EEF7F3] text-[#0B7A56]'
              : 'border-red-200 bg-red-50 text-red-700'
          }`}
        >
          {toast.ok && <CheckCircle2 className="h-4 w-4 shrink-0" />}
          <span>{toast.text}</span>
        </div>
      )}

      <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
        <p className="mb-3 text-xs text-[#52525B]">
          当企业微信版本升级导致输入框 ID、弹窗关闭文案（如「稍后」）或搜索框选择器变化时，直接在此修改 JSON 并点击「保存并热推到手机」，所有在线 Android 设备将通过 WebSocket 即时生效。
        </p>
        <textarea
          value={rawJson}
          onChange={(e) => setRawJson(e.target.value)}
          rows={24}
          spellCheck={false}
          className="w-full rounded-xl border border-[#EBECEF] bg-[#F8F9FA] p-4 font-mono text-xs leading-relaxed text-[#18181B] outline-none focus:border-[#0D9468] focus:bg-white"
        />
      </div>
    </div>
  )
}

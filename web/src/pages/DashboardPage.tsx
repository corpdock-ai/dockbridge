import { useEffect, useState } from 'react'
import {
  Activity,
  ArrowRight,
  CheckCircle2,
  Clock,
  MessageSquare,
  RefreshCw,
  Smartphone,
  Terminal,
  XCircle,
} from 'lucide-react'
import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import {
  CommandRecord,
  DashboardStatsResponse,
  DockBridgeAPI,
} from '../lib/api'
import { COMMAND_NAME_MAP } from '../lib/commands'

interface DashboardPageProps {
  selectedRobot: string
  onNavigate: (tab: string) => void
  onSelectRobot: (robotId: string) => void
  refreshKey: number
}

export default function DashboardPage({
  selectedRobot,
  onNavigate,
  onSelectRobot,
  refreshKey,
}: DashboardPageProps) {
  const [stats, setStats] = useState<DashboardStatsResponse | null>(null)
  const [recentCmds, setRecentCmds] = useState<CommandRecord[]>([])
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState('')

  const load = async () => {
    setLoading(true)
    setErr('')
    try {
      const [st, cmds] = await Promise.all([
        DockBridgeAPI.stats(),
        DockBridgeAPI.rawMsgList({ robotId: selectedRobot || undefined, page: 1, size: 8 }),
      ])
      setStats(st)
      setRecentCmds(cmds.data?.list ?? [])
    } catch (e) {
      setErr(e instanceof Error ? e.message : '加载仪表盘失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void load()
  }, [refreshKey, selectedRobot])

  const total = stats?.data.totalCommands ?? 0
  const succeeded = stats?.data.succeededCommands ?? 0
  const failed = stats?.data.failedCommands ?? 0
  const successRate = total > 0 ? Math.round((succeeded / total) * 100) : 0

  const chartData = (stats?.data.typeBreakdown ?? []).map((item) => ({
    name: `${item.type}`,
    label: COMMAND_NAME_MAP[item.type] ?? `type=${item.type}`,
    成功: item.succeeded,
    失败: item.failed,
  }))

  const onlineSet = new Set(stats?.onlineIds ?? [])
  const allRobots = Array.from(
    new Set([...(stats?.onlineIds ?? []), ...(stats?.data.knownRobots ?? [])]),
  )

  return (
    <div className="space-y-6">
      {err && (
        <div className="flex items-center justify-between rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
          <span>连接网关失败：{err}（请确认 Go 网关已运行且 Bearer Token 正确）</span>
          <button
            onClick={() => void load()}
            className="rounded-lg bg-white px-3 py-1 text-xs font-medium text-red-700 shadow-2xs hover:bg-red-100"
          >
            重试
          </button>
        </div>
      )}

      {/* KPI Row */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <KpiCard
          title="在线企微设备"
          value={String(stats?.onlineDevices ?? 0)}
          sub={`历史已注册 ${allRobots.length} 台 · DB: ${(stats?.data.dbDriver ?? 'sqlite').toUpperCase()}`}
          icon={<Smartphone className="h-5 w-5 text-[#0D9468]" />}
          accent="emerald"
        />
        <KpiCard
          title="业务分组 / 纳管群聊"
          value={`${stats?.data.totalGroups ?? 0} / ${stats?.data.totalRooms ?? 0}`}
          sub={`联系人档案 ${stats?.data.totalContacts ?? 0} 位`}
          icon={<MessageSquare className="h-5 w-5 text-[#0D9468]" />}
          accent="emerald"
        />
        <KpiCard
          title="双向聊天记录"
          value={String(stats?.data.totalChatMessages ?? 0)}
          sub={`累计指令 ${total}（成功率 ${successRate}%）`}
          icon={<Terminal className="h-5 w-5 text-[#0D9468]" />}
          accent="emerald"
        />
        <KpiCard
          title="指令平均耗时"
          value={`${stats?.data.avgLatencyMs ?? 0} ms`}
          sub={`成功 ${succeeded} · 失败 ${failed}`}
          icon={<Activity className="h-5 w-5 text-[#0D9468]" />}
          accent="emerald"
        />
      </div>

      {/* Main Content Split */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        {/* Command Type Distribution Chart */}
        <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs lg:col-span-2">
          <div className="mb-4 flex items-center justify-between">
            <div>
              <h3 className="text-sm font-semibold text-[#18181B]">指令类型执行分布</h3>
              <p className="mt-0.5 text-xs text-[#8E95A2]">
                按 WorkTool 指令编号统计成功与失败次数（实时读取自 {stats?.data.dbDriver === 'postgres' ? 'PostgreSQL' : 'SQLite'}）
              </p>
            </div>
            <button
              onClick={() => void load()}
              disabled={loading}
              className="inline-flex items-center gap-1.5 rounded-lg border border-[#EBECEF] bg-white px-2.5 py-1.5 text-xs font-medium text-[#52525B] hover:bg-[#F8F9FA]"
            >
              <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
              刷新
            </button>
          </div>

          {chartData.length === 0 ? (
            <div className="flex h-60 items-center justify-center rounded-xl bg-[#F8F9FA] text-xs text-[#8E95A2]">
              暂无指令执行记录，可前往「指令调试台」发起首次测试
            </div>
          ) : (
            <div className="h-64 w-full">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={chartData} margin={{ top: 8, right: 8, left: -20, bottom: 0 }}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#F1F3F5" vertical={false} />
                  <XAxis dataKey="name" tick={{ fontSize: 12, fill: '#52525B' }} axisLine={false} tickLine={false} />
                  <YAxis allowDecimals={false} tick={{ fontSize: 11, fill: '#8E95A2' }} axisLine={false} tickLine={false} />
                  <Tooltip
                    contentStyle={{
                      borderRadius: 12,
                      border: '1px solid #EBECEF',
                      boxShadow: '0 4px 16px rgba(0,0,0,0.06)',
                      fontSize: 12,
                    }}
                    labelFormatter={(v) => `type=${v} · ${COMMAND_NAME_MAP[Number(v)] ?? ''}`}
                  />
                  <Bar dataKey="成功" stackId="a" fill="#0D9468" radius={[0, 0, 4, 4]} maxBarSize={32} />
                  <Bar dataKey="失败" stackId="a" fill="#F87171" radius={[4, 4, 0, 0]} maxBarSize={32} />
                </BarChart>
              </ResponsiveContainer>
            </div>
          )}
        </div>

        {/* Known Robots & Quick Actions */}
        <div className="flex flex-col justify-between rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
          <div>
            <div className="mb-4 flex items-center justify-between">
              <h3 className="text-sm font-semibold text-[#18181B]">接入机器人列表</h3>
              <button
                onClick={() => onNavigate('robots')}
                className="inline-flex items-center gap-1 text-xs font-medium text-[#0D9468] hover:text-[#0A7C57]"
              >
                管理 <ArrowRight className="h-3.5 w-3.5" />
              </button>
            </div>

            {allRobots.length === 0 ? (
              <div className="rounded-xl border border-dashed border-[#EBECEF] bg-[#F8F9FA] p-6 text-center text-xs text-[#8E95A2]">
                尚未检测到已连接的 Android 设备
              </div>
            ) : (
              <div className="space-y-2.5">
                {allRobots.map((rid) => {
                  const isOnline = onlineSet.has(rid)
                  const isSelected = rid === selectedRobot
                  return (
                    <div
                      key={rid}
                      onClick={() => onSelectRobot(rid)}
                      className={`flex cursor-pointer items-center justify-between rounded-xl border p-3 transition ${
                        isSelected
                          ? 'border-[#C5E6D8] bg-[#F6FBF9]'
                          : 'border-[#EBECEF] bg-white hover:bg-[#F8F9FA]'
                      }`}
                    >
                      <div className="flex items-center gap-3">
                        <span
                          className={`h-2.5 w-2.5 rounded-full ${
                            isOnline ? 'bg-[#0D9468] ring-4 ring-[#EEF7F3]' : 'bg-zinc-300'
                          }`}
                        />
                        <div>
                          <div className="text-sm font-medium text-[#18181B]">{rid}</div>
                          <div className="text-[11px] text-[#8E95A2]">
                            {isOnline ? 'WebSocket 在线 · 规则已同步' : '当前离线 · 可查历史审计'}
                          </div>
                        </div>
                      </div>
                      <span
                        className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${
                          isOnline
                            ? 'bg-[#EEF7F3] text-[#0B7A56]'
                            : 'bg-[#F3F4F6] text-[#52525B]'
                        }`}
                      >
                        {isOnline ? '在线' : '离线'}
                      </span>
                    </div>
                  )
                })}
              </div>
            )}
          </div>

          <div className="mt-5 grid grid-cols-2 gap-2.5 border-t border-[#EBECEF] pt-4">
            <button
              onClick={() => onNavigate('chat')}
              className="rounded-xl bg-[#0D9468] px-3 py-2 text-xs font-medium text-white shadow-2xs transition hover:bg-[#0A7C57]"
            >
              进入群聊工作台
            </button>
            <button
              onClick={() => onNavigate('groups')}
              className="rounded-xl border border-[#EBECEF] bg-white px-3 py-2 text-xs font-medium text-[#18181B] transition hover:bg-[#F8F9FA]"
            >
              管理分组与群资产
            </button>
          </div>
        </div>
      </div>

      {/* Recent Command Executions */}
      <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
        <div className="mb-4 flex items-center justify-between">
          <div>
            <h3 className="text-sm font-semibold text-[#18181B]">最近指令执行记录</h3>
            <p className="mt-0.5 text-xs text-[#8E95A2]">最新 8 条实机执行流水与返回结果摘要</p>
          </div>
          <button
            onClick={() => onNavigate('audit')}
            className="inline-flex items-center gap-1 text-xs font-medium text-[#0D9468] hover:text-[#0A7C57]"
          >
            查看全部审计 <ArrowRight className="h-3.5 w-3.5" />
          </button>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr className="border-b border-[#EBECEF] text-[#8E95A2]">
                <th className="pb-2.5 font-medium">指令编号</th>
                <th className="pb-2.5 font-medium">机器人</th>
                <th className="pb-2.5 font-medium">状态</th>
                <th className="pb-2.5 font-medium">耗时</th>
                <th className="pb-2.5 font-medium">结果 / 原因</th>
                <th className="pb-2.5 text-right font-medium">时间</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#F3F4F6]">
              {recentCmds.map((cmd, idx) => {
                const id = cmd.messageId ?? cmd.req_id ?? String(idx)
                const isOk = cmd.status === 'succeeded'
                const isFail = cmd.status === 'failed'
                const summary = cmd.errorReason || cmd.resultData || '-'
                return (
                  <tr key={id} className="hover:bg-[#F8F9FA]">
                    <td className="py-2.5 pr-3">
                      <span className="rounded-md bg-[#F3F4F6] px-1.5 py-0.5 font-mono text-[11px] font-medium text-[#18181B]">
                        {cmd.type ?? '-'}
                      </span>
                      <span className="ml-2 text-[#52525B]">
                        {cmd.type ? COMMAND_NAME_MAP[cmd.type] ?? '' : ''}
                      </span>
                    </td>
                    <td className="py-2.5 pr-3 text-[#52525B]">{cmd.robotId ?? cmd.robot_id}</td>
                    <td className="py-2.5 pr-3">
                      <span
                        className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-medium ${
                          isOk
                            ? 'bg-[#EEF7F3] text-[#0B7A56]'
                            : isFail
                              ? 'bg-red-50 text-red-600'
                              : 'bg-amber-50 text-amber-700'
                        }`}
                      >
                        {isOk ? (
                          <CheckCircle2 className="h-3 w-3" />
                        ) : isFail ? (
                          <XCircle className="h-3 w-3" />
                        ) : (
                          <Clock className="h-3 w-3" />
                        )}
                        {isOk ? '成功' : isFail ? '失败' : '排队中'}
                      </span>
                    </td>
                    <td className="py-2.5 pr-3 font-mono text-[#52525B]">
                      {cmd.timeCost ?? cmd.latency_ms ?? 0} ms
                    </td>
                    <td className="max-w-xs truncate py-2.5 pr-3 text-[#52525B]" title={summary}>
                      {summary}
                    </td>
                    <td className="py-2.5 text-right text-[#8E95A2]">
                      {formatShortTime(cmd.updateTime ?? cmd.createTime)}
                    </td>
                  </tr>
                )
              })}
              {recentCmds.length === 0 && (
                <tr>
                  <td colSpan={6} className="py-8 text-center text-[#8E95A2]">
                    暂无记录
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

function KpiCard({
  title,
  value,
  sub,
  icon,
}: {
  title: string
  value: string
  sub: string
  icon: React.ReactNode
  accent: string
}) {
  return (
    <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
      <div className="flex items-center justify-between">
        <span className="text-xs font-medium text-[#52525B]">{title}</span>
        <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#EEF7F3]">
          {icon}
        </div>
      </div>
      <div className="mt-3 text-2xl font-semibold tracking-tight text-[#18181B]">{value}</div>
      <div className="mt-1 text-xs text-[#8E95A2]">{sub}</div>
    </div>
  )
}

function formatShortTime(iso?: string): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
}

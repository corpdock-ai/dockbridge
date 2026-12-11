import { useEffect, useState } from 'react'
import {
  CheckCircle2,
  Clock,
  Eye,
  MessageSquare,
  RefreshCw,
  Terminal,
  X,
  XCircle,
} from 'lucide-react'
import { CommandRecord, DockBridgeAPI, InboundRecord } from '../lib/api'
import { COMMAND_NAME_MAP, WORKTOOL_COMMANDS } from '../lib/commands'

interface AuditLogsPageProps {
  selectedRobot: string
  refreshKey: number
}

export default function AuditLogsPage({ selectedRobot, refreshKey }: AuditLogsPageProps) {
  const [subTab, setSubTab] = useState<'commands' | 'messages'>('commands')
  const [typeFilter, setTypeFilter] = useState<number>(0)
  const [roomFilter, setRoomFilter] = useState('')
  const [msgIdFilter, setMsgIdFilter] = useState('')
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)

  const [commands, setCommands] = useState<CommandRecord[]>([])
  const [inbounds, setInbounds] = useState<InboundRecord[]>([])
  const [detailCmd, setDetailCmd] = useState<CommandRecord | null>(null)

  const load = async () => {
    setLoading(true)
    try {
      if (subTab === 'commands') {
        const res = await DockBridgeAPI.rawMsgList({
          robotId: selectedRobot || undefined,
          type: typeFilter || undefined,
          messageId: msgIdFilter.trim() || undefined,
          page,
          size: 20,
        })
        setCommands(res.data?.list ?? [])
      } else {
        const res = await DockBridgeAPI.qaLogList({
          robotId: selectedRobot || undefined,
          room: roomFilter.trim() || undefined,
          page,
          size: 20,
        })
        setInbounds(res.data?.list ?? [])
      }
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void load()
  }, [subTab, typeFilter, page, selectedRobot, refreshKey])

  return (
    <div className="space-y-4">
      {/* Tabs + Filters */}
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#EBECEF] bg-white p-4 shadow-2xs">
        <div className="flex items-center gap-1.5 rounded-xl bg-[#F3F4F6] p-1">
          <button
            onClick={() => {
              setSubTab('commands')
              setPage(1)
            }}
            className={`inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition ${
              subTab === 'commands'
                ? 'bg-white text-[#18181B] shadow-2xs'
                : 'text-[#52525B] hover:text-[#18181B]'
            }`}
          >
            <Terminal className="h-3.5 w-3.5 text-[#0D9468]" /> 指令执行审计
          </button>
          <button
            onClick={() => {
              setSubTab('messages')
              setPage(1)
            }}
            className={`inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition ${
              subTab === 'messages'
                ? 'bg-white text-[#18181B] shadow-2xs'
                : 'text-[#52525B] hover:text-[#18181B]'
            }`}
          >
            <MessageSquare className="h-3.5 w-3.5 text-[#0D9468]" /> 群聊收消息 / 问答日志
          </button>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {subTab === 'commands' ? (
            <>
              <select
                value={typeFilter}
                onChange={(e) => {
                  setTypeFilter(Number(e.target.value))
                  setPage(1)
                }}
                className="rounded-xl border border-[#EBECEF] bg-white px-2.5 py-1.5 text-xs text-[#18181B] outline-none focus:border-[#0D9468]"
              >
                <option value={0}>全部指令类型</option>
                {WORKTOOL_COMMANDS.map((c) => (
                  <option key={c.type} value={c.type}>
                    {c.type} · {c.name}
                  </option>
                ))}
              </select>
              <input
                type="text"
                value={msgIdFilter}
                onChange={(e) => setMsgIdFilter(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && void load()}
                placeholder="按 messageId 精确检索..."
                className="w-44 rounded-xl border border-[#EBECEF] bg-[#F8F9FA] px-3 py-1.5 text-xs outline-none focus:border-[#0D9468] focus:bg-white"
              />
            </>
          ) : (
            <input
              type="text"
              value={roomFilter}
              onChange={(e) => setRoomFilter(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && void load()}
              placeholder="按群名关键词筛选（如 1群）..."
              className="w-52 rounded-xl border border-[#EBECEF] bg-[#F8F9FA] px-3 py-1.5 text-xs outline-none focus:border-[#0D9468] focus:bg-white"
            />
          )}
          <button
            onClick={() => void load()}
            className="inline-flex items-center gap-1 rounded-xl border border-[#EBECEF] bg-white px-3 py-1.5 text-xs font-medium text-[#52525B] hover:bg-[#F8F9FA]"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} /> 刷新
          </button>
        </div>
      </div>

      {/* Table Card */}
      <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
        {subTab === 'commands' ? (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[#EBECEF] text-[#8E95A2]">
                  <th className="pb-2.5 font-medium">messageId</th>
                  <th className="pb-2.5 font-medium">指令</th>
                  <th className="pb-2.5 font-medium">状态</th>
                  <th className="pb-2.5 font-medium">耗时</th>
                  <th className="pb-2.5 font-medium">回传数据 / 错误原因</th>
                  <th className="pb-2.5 font-medium">时间</th>
                  <th className="pb-2.5 text-right font-medium">操作</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#F3F4F6]">
                {commands.map((cmd, idx) => {
                  const id = cmd.messageId ?? cmd.req_id ?? String(idx)
                  const isOk = cmd.status === 'succeeded'
                  const isFail = cmd.status === 'failed'
                  const preview = cmd.errorReason || cmd.resultData || '-'
                  return (
                    <tr key={id} className="hover:bg-[#F8F9FA]">
                      <td className="py-2.5 pr-3 font-mono text-[11px] text-[#52525B]">{id}</td>
                      <td className="py-2.5 pr-3">
                        <span className="rounded-md bg-[#F3F4F6] px-1.5 py-0.5 font-mono text-[11px] font-medium">
                          {cmd.type ?? '-'}
                        </span>
                        <span className="ml-1.5 text-[#52525B]">
                          {cmd.type ? COMMAND_NAME_MAP[cmd.type] ?? '' : ''}
                        </span>
                      </td>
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
                      <td className="max-w-xs truncate py-2.5 pr-3 text-[#52525B]" title={preview}>
                        {preview}
                      </td>
                      <td className="py-2.5 pr-3 text-[#8E95A2]">
                        {cmd.updateTime ? new Date(cmd.updateTime).toLocaleString('zh-CN') : '-'}
                      </td>
                      <td className="py-2.5 text-right">
                        <button
                          onClick={() => setDetailCmd(cmd)}
                          className="inline-flex items-center gap-1 rounded-lg border border-[#EBECEF] bg-white px-2 py-1 text-[11px] font-medium text-[#18181B] hover:bg-[#F8F9FA]"
                        >
                          <Eye className="h-3 w-3 text-[#0D9468]" /> 详情
                        </button>
                      </td>
                    </tr>
                  )
                })}
                {commands.length === 0 && (
                  <tr>
                    <td colSpan={7} className="py-10 text-center text-[#8E95A2]">
                      当前筛选条件下无执行记录
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead>
                <tr className="border-b border-[#EBECEF] text-[#8E95A2]">
                  <th className="pb-2.5 font-medium">群聊名称</th>
                  <th className="pb-2.5 font-medium">触发 @</th>
                  <th className="pb-2.5 font-medium">最新发言内容</th>
                  <th className="pb-2.5 font-medium">附带图片</th>
                  <th className="pb-2.5 text-right font-medium">捕获时间</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#F3F4F6]">
                {inbounds.map((m, idx) => (
                  <tr key={m.messageId ?? idx} className="hover:bg-[#F8F9FA]">
                    <td className="py-2.5 pr-3 font-medium text-[#18181B]">
                      {m.groupName ?? m.room_name}
                    </td>
                    <td className="py-2.5 pr-3">
                      <span
                        className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${
                          m.atMe || m.at_me
                            ? 'bg-[#EEF7F3] text-[#0B7A56]'
                            : 'bg-[#F3F4F6] text-[#52525B]'
                        }`}
                      >
                        {m.atMe || m.at_me ? '@我' : '普通'}
                      </span>
                    </td>
                    <td className="max-w-md truncate py-2.5 pr-3 text-[#18181B]">{m.spoken}</td>
                    <td className="py-2.5 pr-3 font-mono text-[#52525B]">
                      {m.imageCount ?? m.image_count ?? 0} 张
                    </td>
                    <td className="py-2.5 text-right text-[#8E95A2]">
                      {m.createTime ? new Date(m.createTime).toLocaleString('zh-CN') : '-'}
                    </td>
                  </tr>
                ))}
                {inbounds.length === 0 && (
                  <tr>
                    <td colSpan={5} className="py-10 text-center text-[#8E95A2]">
                      暂无群聊收消息记录（在企微外部群 @ 机器人后将自动入库展示）
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        )}

        {/* Pagination */}
        <div className="mt-4 flex items-center justify-between border-t border-[#EBECEF] pt-3 text-xs text-[#52525B]">
          <span>第 {page} 页</span>
          <div className="flex gap-2">
            <button
              disabled={page <= 1}
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              className="rounded-lg border border-[#EBECEF] px-3 py-1 hover:bg-[#F8F9FA] disabled:opacity-40"
            >
              上一页
            </button>
            <button
              disabled={(subTab === 'commands' ? commands.length : inbounds.length) < 20}
              onClick={() => setPage((p) => p + 1)}
              className="rounded-lg border border-[#EBECEF] px-3 py-1 hover:bg-[#F8F9FA] disabled:opacity-40"
            >
              下一页
            </button>
          </div>
        </div>
      </div>

      {/* Slide-Over Detail Drawer */}
      {detailCmd && (
        <div className="fixed inset-0 z-50 flex justify-end bg-black/25 backdrop-blur-[1px]">
          <div className="flex h-full w-full max-w-lg flex-col bg-white shadow-2xl">
            <div className="flex items-center justify-between border-b border-[#EBECEF] px-5 py-4">
              <div>
                <h4 className="text-sm font-semibold text-[#18181B]">指令执行详情</h4>
                <p className="font-mono text-[11px] text-[#8E95A2]">
                  {detailCmd.messageId ?? detailCmd.req_id}
                </p>
              </div>
              <button
                onClick={() => setDetailCmd(null)}
                className="rounded-lg p-1.5 text-[#8E95A2] hover:bg-[#F3F4F6] hover:text-[#18181B]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="flex-1 space-y-4 overflow-y-auto p-5 text-xs">
              <div className="grid grid-cols-2 gap-3 rounded-xl bg-[#F8F9FA] p-3.5">
                <div>
                  <span className="text-[#8E95A2]">指令类型：</span>
                  <span className="font-mono font-medium text-[#18181B]">
                    {detailCmd.type} ({detailCmd.type ? COMMAND_NAME_MAP[detailCmd.type] ?? '' : ''})
                  </span>
                </div>
                <div>
                  <span className="text-[#8E95A2]">状态：</span>
                  <span className="font-medium text-[#18181B]">{detailCmd.status}</span>
                </div>
                <div>
                  <span className="text-[#8E95A2]">耗时：</span>
                  <span className="font-mono">{detailCmd.timeCost ?? detailCmd.latency_ms ?? 0} ms</span>
                </div>
                <div>
                  <span className="text-[#8E95A2]">设备：</span>
                  <span className="font-mono">{detailCmd.robotId ?? detailCmd.robot_id}</span>
                </div>
              </div>

              {detailCmd.errorReason && (
                <div>
                  <div className="mb-1 font-medium text-red-600">错误原因</div>
                  <div className="rounded-xl bg-red-50 p-3 text-red-700">{detailCmd.errorReason}</div>
                </div>
              )}

              <div>
                <div className="mb-1 font-medium text-[#18181B]">回传数据 (resultData)</div>
                <pre className="max-h-56 overflow-auto rounded-xl bg-[#F8F9FA] p-3 font-mono text-[11px] text-[#18181B]">
                  {formatJSON(detailCmd.resultData || '(空)')}
                </pre>
              </div>

              <div>
                <div className="mb-1 font-medium text-[#18181B]">下发原始指令 (rawMsg)</div>
                <pre className="max-h-64 overflow-auto rounded-xl bg-[#F8F9FA] p-3 font-mono text-[11px] text-[#52525B]">
                  {formatJSON(detailCmd.rawMsg || '(空)')}
                </pre>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

function formatJSON(raw: string): string {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}

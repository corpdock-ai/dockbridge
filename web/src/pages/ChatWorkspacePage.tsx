import { useEffect, useMemo, useState } from 'react'
import {
  AtSign,
  Bot,
  ImagePlus,
  MessageSquare,
  RefreshCw,
  Search,
  Send,
  Users,
  VolumeX,
} from 'lucide-react'
import {
  ChatMessageItem,
  DockBridgeAPI,
  RoomAsset,
  RoomGroup,
} from '../lib/api'

interface ChatWorkspacePageProps {
  initialRoomId?: string
  refreshKey: number
}

export default function ChatWorkspacePage({ initialRoomId, refreshKey }: ChatWorkspacePageProps) {
  const [groups, setGroups] = useState<RoomGroup[]>([])
  const [rooms, setRooms] = useState<RoomAsset[]>([])
  const [groupFilter, setGroupFilter] = useState('')
  const [search, setSearch] = useState('')
  const [activeRoomId, setActiveRoomId] = useState(initialRoomId ?? '')
  const [messages, setMessages] = useState<ChatMessageItem[]>([])
  const [loadingMsgs, setLoadingMsgs] = useState(false)

  const [draftText, setDraftText] = useState('')
  const [selectedAts, setSelectedAts] = useState<string[]>([])
  const [pendingImg, setPendingImg] = useState<{ name: string; base64: string } | null>(null)
  const [sending, setSending] = useState(false)
  const [notice, setNotice] = useState<{ ok: boolean; text: string } | null>(null)

  const loadRooms = async () => {
    const [gRes, rRes] = await Promise.all([DockBridgeAPI.listGroups(), DockBridgeAPI.listRooms()])
    setGroups(gRes.data ?? [])
    const list = rRes.data ?? []
    setRooms(list)
    if (initialRoomId && list.some((r) => r.id === initialRoomId)) {
      setActiveRoomId(initialRoomId)
    } else if (!activeRoomId && list.length > 0) {
      setActiveRoomId(list[0].id)
    }
  }

  const loadMessages = async (rid: string) => {
    if (!rid) return
    setLoadingMsgs(true)
    try {
      const res = await DockBridgeAPI.roomMessages(rid, 120)
      setMessages(res.data ?? [])
    } finally {
      setLoadingMsgs(false)
    }
  }

  useEffect(() => {
    void loadRooms()
  }, [refreshKey])

  useEffect(() => {
    if (activeRoomId) {
      void loadMessages(activeRoomId)
      setSelectedAts([])
      setPendingImg(null)
    }
  }, [activeRoomId, refreshKey])

  const filteredRooms = useMemo(() => {
    return rooms.filter((r) => {
      if (groupFilter === 'ungrouped' && r.groupId) return false
      if (groupFilter && groupFilter !== 'ungrouped' && r.groupId !== groupFilter) return false
      if (search.trim()) {
        const q = search.trim().toLowerCase()
        return (
          r.roomName.toLowerCase().includes(q) ||
          (r.remark ?? '').toLowerCase().includes(q) ||
          (r.groupName ?? '').toLowerCase().includes(q)
        )
      }
      return true
    })
  }, [rooms, groupFilter, search])

  const activeRoom = rooms.find((r) => r.id === activeRoomId) ?? null

  const handleSend = async () => {
    if (!activeRoom || (!draftText.trim() && !pendingImg)) return
    setSending(true)
    setNotice(null)
    try {
      await DockBridgeAPI.roomSend(activeRoom.id, {
        content: draftText.trim(),
        atList: selectedAts,
        imageBase64: pendingImg?.base64,
        objectName: pendingImg?.name,
        fileType: pendingImg ? 'image' : undefined,
        source: 'console',
      })
      setDraftText('')
      setSelectedAts([])
      setPendingImg(null)
      setNotice({ ok: true, text: '消息已下发至企微手机队列并写入双向聊天流' })
    } catch (e) {
      setNotice({
        ok: false,
        text: `下发失败（已记入聊天审计）：${e instanceof Error ? e.message : String(e)}`,
      })
    } finally {
      setSending(false)
      await loadMessages(activeRoom.id)
      await loadRooms()
    }
  }

  const handleRoomPatch = async (patch: { groupId?: string; aiEnabled?: boolean; muted?: boolean }) => {
    if (!activeRoom) return
    try {
      await DockBridgeAPI.updateRoom(activeRoom.id, patch)
      await loadRooms()
      setNotice({ ok: true, text: '群聊管控策略已更新并落库 PostgreSQL' })
    } catch (e) {
      setNotice({ ok: false, text: e instanceof Error ? e.message : '更新失败' })
    }
  }

  const handleSyncMembers = async () => {
    if (!activeRoom) return
    try {
      const res = await DockBridgeAPI.syncRoom(activeRoom.id)
      setNotice({ ok: true, text: `已触发同步（${res.message}），完成后群成员与联系人自动入库` })
    } catch (e) {
      setNotice({ ok: false, text: e instanceof Error ? e.message : '同步失败（设备离线）' })
    }
  }

  const handlePickImage = (file: File | undefined) => {
    if (!file) return
    const reader = new FileReader()
    reader.onload = () => {
      const dataUrl = String(reader.result ?? '')
      const pure = dataUrl.includes('base64,') ? dataUrl.split('base64,')[1] : dataUrl
      setPendingImg({ name: file.name, base64: pure })
    }
    reader.readAsDataURL(file)
  }

  const toggleAt = (name: string) => {
    setSelectedAts((prev) => (prev.includes(name) ? prev.filter((x) => x !== name) : [...prev, name]))
  }

  return (
    <div className="grid h-[calc(100vh-116px)] min-h-[600px] grid-cols-1 overflow-hidden rounded-2xl border border-[#EBECEF] bg-white shadow-2xs lg:grid-cols-12">
      {/* Left: Room List */}
      <div className="flex flex-col border-r border-[#EBECEF] lg:col-span-3">
        <div className="border-b border-[#EBECEF] p-3">
          <div className="relative">
            <Search className="pointer-events-none absolute top-2.5 left-3 h-3.5 w-3.5 text-[#8E95A2]" />
            <input
              type="text"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="搜索群聊名称 / 备注..."
              className="w-full rounded-xl border border-[#EBECEF] bg-[#F8F9FA] py-2 pr-3 pl-8 text-xs outline-none focus:border-[#0D9468] focus:bg-white"
            />
          </div>
          <div className="mt-2.5 flex flex-wrap gap-1">
            <button
              onClick={() => setGroupFilter('')}
              className={`rounded-lg px-2 py-1 text-[11px] font-medium ${
                groupFilter === '' ? 'bg-[#0D9468] text-white' : 'bg-[#F3F4F6] text-[#52525B]'
              }`}
            >
              全部 ({rooms.length})
            </button>
            {groups.map((g) => (
              <button
                key={g.id}
                onClick={() => setGroupFilter(g.id)}
                className={`rounded-lg px-2 py-1 text-[11px] font-medium ${
                  groupFilter === g.id ? 'bg-[#0D9468] text-white' : 'bg-[#F3F4F6] text-[#52525B]'
                }`}
              >
                {g.name} ({g.roomCount})
              </button>
            ))}
          </div>
        </div>

        <div className="flex-1 divide-y divide-[#F3F4F6] overflow-y-auto">
          {filteredRooms.map((rm) => {
            const active = rm.id === activeRoomId
            return (
              <button
                key={rm.id}
                onClick={() => setActiveRoomId(rm.id)}
                className={`flex w-full items-start gap-3 p-3.5 text-left transition ${
                  active ? 'bg-[#F6FBF9]' : 'hover:bg-[#F8F9FA]'
                }`}
              >
                <div
                  className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-xl text-xs font-semibold ${
                    active ? 'bg-[#0D9468] text-white' : 'bg-[#EEF7F3] text-[#0B7A56]'
                  }`}
                >
                  {rm.roomName.slice(0, 2)}
                </div>
                <div className="min-w-0 flex-1">
                  <div className="flex items-center justify-between gap-1">
                    <span className="truncate text-xs font-semibold text-[#18181B]">
                      {rm.roomName}
                      {rm.memberCount > 0 && (
                        <span className="ml-1 font-normal text-[#8E95A2]">({rm.memberCount})</span>
                      )}
                    </span>
                    <span className="shrink-0 rounded bg-[#EEF7F3] px-1.5 py-0.5 text-[10px] text-[#0B7A56]">
                      {rm.roomType === 'direct' ? '单聊' : '外部群'}
                    </span>
                  </div>
                  <div className="mt-1 truncate text-[11px] text-[#52525B]">
                    {rm.lastMessage || rm.remark || '暂无聊天记录'}
                  </div>
                  <div className="mt-1.5 flex items-center gap-1.5">
                    {rm.groupName && (
                      <span className="rounded-md bg-[#F3F4F6] px-1.5 py-0.5 text-[10px] text-[#52525B]">
                        {rm.groupName}
                      </span>
                    )}
                    {rm.muted && <VolumeX className="h-3 w-3 text-[#8E95A2]" />}
                  </div>
                </div>
              </button>
            )
          })}
          {filteredRooms.length === 0 && (
            <div className="p-8 text-center text-xs text-[#8E95A2]">暂无匹配群聊</div>
          )}
        </div>
      </div>

      {/* Center: Bidirectional Chat Timeline */}
      <div className="flex min-h-0 flex-col border-r border-[#EBECEF] bg-[#F8F9FA] lg:col-span-6">
        {activeRoom ? (
          <>
            <div className="flex items-center justify-between border-b border-[#EBECEF] bg-white px-5 py-3.5">
              <div>
                <div className="flex items-center gap-2">
                  <h3 className="text-sm font-semibold text-[#18181B]">{activeRoom.roomName}</h3>
                  <span className="rounded-full bg-[#EEF7F3] px-2 py-0.5 text-[10px] font-medium text-[#0B7A56]">
                    {activeRoom.aiEnabled ? 'AI 已启用' : 'AI 已暂停'}
                  </span>
                </div>
                <p className="mt-0.5 text-[11px] text-[#8E95A2]">
                  {activeRoom.remark || `机器人：${activeRoom.robotId}`}
                </p>
              </div>
              <button
                onClick={() => void loadMessages(activeRoom.id)}
                className="inline-flex items-center gap-1 rounded-lg border border-[#EBECEF] bg-white px-2.5 py-1.5 text-xs text-[#52525B] hover:bg-[#F8F9FA]"
              >
                <RefreshCw className={`h-3.5 w-3.5 ${loadingMsgs ? 'animate-spin' : ''}`} /> 刷新
              </button>
            </div>

            {notice && (
              <div
                className={`mx-4 mt-3 rounded-xl border px-3.5 py-2 text-xs ${
                  notice.ok
                    ? 'border-[#C5E6D8] bg-[#EEF7F3] text-[#0B7A56]'
                    : 'border-red-200 bg-red-50 text-red-700'
                }`}
              >
                {notice.text}
              </div>
            )}

            <div className="flex-1 space-y-4 overflow-y-auto p-5">
              {messages.map((m) => {
                const isOut = m.direction === 'outbound'
                return (
                  <div
                    key={m.id}
                    className={`flex flex-col ${isOut ? 'items-end' : 'items-start'}`}
                  >
                    <div className="mb-1 flex items-center gap-1.5 text-[10px] text-[#8E95A2]">
                      <span className="font-medium text-[#52525B]">
                        {m.senderName || (isOut ? '企微机器人' : '群成员')}
                      </span>
                      <span className="rounded bg-white px-1.5 py-0.5 text-[9px] uppercase ring-1 ring-black/[0.06]">
                        {m.source}
                      </span>
                      <span>{new Date(m.createTime).toLocaleTimeString('zh-CN')}</span>
                    </div>
                    <div
                      className={`max-w-[82%] rounded-2xl px-4 py-2.5 text-xs leading-relaxed shadow-2xs ${
                        m.msgType === 'recalled'
                          ? 'border border-dashed border-zinc-300 bg-zinc-100 text-zinc-500 italic'
                          : isOut
                            ? 'bg-[#0D9468] text-white'
                            : 'border border-[#EBECEF] bg-white text-[#18181B]'
                      }`}
                    >
                      {m.msgType === 'image' && (
                        <div className="mb-1 inline-flex items-center gap-1 rounded-md bg-black/10 px-2 py-0.5 text-[10px]">
                          图片消息
                        </div>
                      )}
                      <div className="whitespace-pre-wrap break-words">{m.content}</div>
                    </div>
                    {isOut && (
                      <div className="mt-1 text-[10px] text-[#8E95A2]">
                        状态：
                        <span
                          className={
                            m.status === 'sent'
                              ? 'text-[#0D9468]'
                              : m.status === 'failed'
                                ? 'text-red-500'
                                : 'text-[#8E95A2]'
                          }
                        >
                          {m.status === 'sent'
                            ? '已送达'
                            : m.status === 'failed'
                              ? '发送失败'
                              : m.status === 'recalled'
                                ? '已撤回'
                                : '排队中'}
                        </span>
                      </div>
                    )}
                  </div>
                )
              })}
              {messages.length === 0 && (
                <div className="flex h-full flex-col items-center justify-center text-xs text-[#8E95A2]">
                  <MessageSquare className="mb-2 h-8 w-8 text-zinc-300" />
                  该群聊暂无聊天记录，可在下方直接发送首条消息
                </div>
              )}
            </div>

            {/* Bottom Composer */}
            <div className="border-t border-[#EBECEF] bg-white p-3.5">
              {(activeRoom.members ?? []).length > 0 && (
                <div className="mb-2 flex flex-wrap items-center gap-1.5">
                  <span className="inline-flex items-center gap-0.5 text-[11px] text-[#8E95A2]">
                    <AtSign className="h-3 w-3" /> 快捷艾特：
                  </span>
                  {(activeRoom.members ?? []).map((name) => {
                    const picked = selectedAts.includes(name)
                    return (
                      <button
                        key={name}
                        onClick={() => toggleAt(name)}
                        className={`rounded-full px-2 py-0.5 text-[11px] transition ${
                          picked
                            ? 'bg-[#0D9468] text-white'
                            : 'bg-[#F3F4F6] text-[#52525B] hover:bg-[#EBECEF]'
                        }`}
                      >
                        @{name}
                      </button>
                    )
                  })}
                </div>
              )}

              {pendingImg && (
                <div className="mb-2 flex items-center justify-between rounded-lg bg-[#EEF7F3] px-3 py-1.5 text-[11px] text-[#0B7A56]">
                  <span>待发图片：{pendingImg.name}</span>
                  <button onClick={() => setPendingImg(null)} className="underline">
                    移除
                  </button>
                </div>
              )}

              <div className="flex items-end gap-2">
                <label
                  className="flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-xl border border-[#EBECEF] bg-[#F8F9FA] text-[#52525B] hover:bg-[#F3F4F6]"
                  title="选择本地图片发送"
                >
                  <ImagePlus className="h-4 w-4" />
                  <input
                    type="file"
                    accept="image/*"
                    className="hidden"
                    onChange={(e) => handlePickImage(e.target.files?.[0])}
                  />
                </label>
                <textarea
                  value={draftText}
                  onChange={(e) => setDraftText(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && !e.shiftKey) {
                      e.preventDefault()
                      void handleSend()
                    }
                  }}
                  rows={2}
                  placeholder={`以机器人身份向 [${activeRoom.roomName}] 发消息（Enter 发送，Shift+Enter 换行）...`}
                  className="flex-1 resize-none rounded-xl border border-[#EBECEF] bg-[#F8F9FA] px-3 py-2 text-xs outline-none focus:border-[#0D9468] focus:bg-white"
                />
                <button
                  onClick={() => void handleSend()}
                  disabled={sending || (!draftText.trim() && !pendingImg)}
                  className="inline-flex h-9 shrink-0 items-center gap-1.5 rounded-xl bg-[#0D9468] px-4 text-xs font-medium text-white shadow-2xs hover:bg-[#0A7C57] disabled:opacity-50"
                >
                  <Send className="h-3.5 w-3.5" />
                  {sending ? '发送中' : '发送'}
                </button>
              </div>
            </div>
          </>
        ) : (
          <div className="flex h-full items-center justify-center text-xs text-[#8E95A2]">
            请在左侧选择一个群聊
          </div>
        )}
      </div>

      {/* Right: Room Governance Inspector */}
      <div className="flex flex-col overflow-y-auto bg-white p-4 lg:col-span-3">
        {activeRoom ? (
          <div className="space-y-5 text-xs">
            <div>
              <h4 className="mb-2.5 flex items-center gap-1.5 font-semibold text-[#18181B]">
                <Bot className="h-4 w-4 text-[#0D9468]" /> 群聊管控策略
              </h4>
              <div className="space-y-3">
                <div>
                  <label className="mb-1 block text-[11px] text-[#8E95A2]">所属业务分组</label>
                  <select
                    value={activeRoom.groupId ?? ''}
                    onChange={(e) => void handleRoomPatch({ groupId: e.target.value })}
                    className="w-full rounded-xl border border-[#EBECEF] bg-[#F8F9FA] px-2.5 py-2 text-xs outline-none focus:border-[#0D9468]"
                  >
                    <option value="">未分组</option>
                    {groups.map((g) => (
                      <option key={g.id} value={g.id}>
                        {g.name}
                      </option>
                    ))}
                  </select>
                </div>

                <label className="flex items-center justify-between rounded-xl border border-[#EBECEF] px-3 py-2.5">
                  <span className="text-[#18181B]">启用 AI / CorpDock 回复</span>
                  <input
                    type="checkbox"
                    checked={activeRoom.aiEnabled}
                    onChange={(e) => void handleRoomPatch({ aiEnabled: e.target.checked })}
                    className="h-4 w-4 accent-[#0D9468]"
                  />
                </label>

                <label className="flex items-center justify-between rounded-xl border border-[#EBECEF] px-3 py-2.5">
                  <span className="text-[#18181B]">静默免打扰（跳过群发）</span>
                  <input
                    type="checkbox"
                    checked={activeRoom.muted}
                    onChange={(e) => void handleRoomPatch({ muted: e.target.checked })}
                    className="h-4 w-4 accent-[#0D9468]"
                  />
                </label>
              </div>
            </div>

            <div className="border-t border-[#EBECEF] pt-4">
              <div className="mb-2.5 flex items-center justify-between">
                <h4 className="flex items-center gap-1.5 font-semibold text-[#18181B]">
                  <Users className="h-4 w-4 text-[#0D9468]" /> 群成员 ({activeRoom.memberCount})
                </h4>
                <button
                  onClick={() => void handleSyncMembers()}
                  className="text-[11px] font-medium text-[#0D9468] hover:underline"
                >
                  同步 (512)
                </button>
              </div>
              <div className="space-y-1.5">
                {(activeRoom.members ?? []).map((m) => (
                  <div
                    key={m}
                    className="flex items-center gap-2 rounded-lg bg-[#F8F9FA] px-2.5 py-1.5 text-xs text-[#18181B]"
                  >
                    <span className="flex h-6 w-6 items-center justify-center rounded-full bg-[#EEF7F3] text-[10px] font-semibold text-[#0B7A56]">
                      {m.slice(0, 1)}
                    </span>
                    <span className="truncate">{m}</span>
                  </div>
                ))}
                {(activeRoom.members ?? []).length === 0 && (
                  <div className="rounded-lg bg-[#F8F9FA] p-3 text-center text-[11px] text-[#8E95A2]">
                    暂未同步成员，点上方「同步 (512)」抓取
                  </div>
                )}
              </div>
            </div>
          </div>
        ) : (
          <div className="text-xs text-[#8E95A2]">选择群聊查看管控属性</div>
        )}
      </div>
    </div>
  )
}

import { useEffect, useState } from 'react'
import {
  FolderKanban,
  Megaphone,
  MessageSquare,
  Plus,
  RefreshCw,
  Trash2,
  X,
} from 'lucide-react'
import { DockBridgeAPI, RoomAsset, RoomGroup } from '../lib/api'

interface GroupsRoomsPageProps {
  selectedRobot: string
  onOpenChat: (roomId: string) => void
  refreshKey: number
}

const REPLY_MODE_LABELS: Record<string, string> = {
  at_only: '仅 @ 我回复',
  auto_all: '全量自动回复',
  archive_only: '仅存档不回复',
  disabled: '已禁用',
}

export default function GroupsRoomsPage({
  selectedRobot,
  onOpenChat,
  refreshKey,
}: GroupsRoomsPageProps) {
  const [groups, setGroups] = useState<RoomGroup[]>([])
  const [rooms, setRooms] = useState<RoomAsset[]>([])
  const [toast, setToast] = useState<{ ok: boolean; text: string } | null>(null)

  const [groupModal, setGroupModal] = useState(false)
  const [gName, setGName] = useState('')
  const [gDesc, setGDesc] = useState('')
  const [gAgent, setGAgent] = useState('CorpDock 多模态助手')
  const [gWebhook, setGWebhook] = useState('')
  const [gMode, setGMode] = useState('at_only')

  const [roomModal, setRoomModal] = useState(false)
  const [rName, setRName] = useState('')
  const [rGroupId, setRGroupId] = useState('')
  const [rRemark, setRRemark] = useState('')

  const [broadcastTarget, setBroadcastTarget] = useState<RoomGroup | null>(null)
  const [broadcastContent, setBroadcastContent] = useState('')
  const [broadcasting, setBroadcasting] = useState(false)

  const load = async () => {
    const [gRes, rRes] = await Promise.all([DockBridgeAPI.listGroups(), DockBridgeAPI.listRooms()])
    setGroups(gRes.data ?? [])
    setRooms(rRes.data ?? [])
  }

  useEffect(() => {
    void load()
  }, [refreshKey])

  const handleCreateGroup = async () => {
    if (!gName.trim()) return
    try {
      await DockBridgeAPI.upsertGroup({
        name: gName.trim(),
        description: gDesc.trim(),
        agentName: gAgent.trim(),
        agentWebhookUrl: gWebhook.trim(),
        replyMode: gMode,
      })
      setGroupModal(false)
      setGName('')
      setGDesc('')
      setToast({ ok: true, text: '业务分组已保存至 PostgreSQL' })
      await load()
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '保存失败' })
    }
  }

  const handleCreateRoom = async () => {
    if (!rName.trim()) return
    try {
      await DockBridgeAPI.upsertRoom({
        robotId: selectedRobot || 'android-11-bot',
        roomName: rName.trim(),
        groupId: rGroupId,
        remark: rRemark.trim(),
        aiEnabled: true,
      })
      setRoomModal(false)
      setRName('')
      setRRemark('')
      setToast({ ok: true, text: '群聊资产已纳管并关联分组' })
      await load()
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '新增失败' })
    }
  }

  const handleBroadcast = async () => {
    if (!broadcastTarget || !broadcastContent.trim()) return
    setBroadcasting(true)
    try {
      const res = await DockBridgeAPI.broadcastGroup(broadcastTarget.id, {
        content: broadcastContent.trim(),
        source: 'console',
      })
      setToast({
        ok: true,
        text: `已向分组 [${broadcastTarget.name}] 下发群发通知（覆盖 ${(res.data ?? []).length} 个群）`,
      })
      setBroadcastTarget(null)
      setBroadcastContent('')
    } catch (e) {
      setToast({ ok: false, text: e instanceof Error ? e.message : '群发失败' })
    } finally {
      setBroadcasting(false)
    }
  }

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

      {/* Business Groups Section */}
      <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
        <div className="mb-4 flex items-center justify-between">
          <div>
            <h3 className="flex items-center gap-2 text-sm font-semibold text-[#18181B]">
              <FolderKanban className="h-4 w-4 text-[#0D9468]" /> 业务分组（按组管 AI 路由与一键群发）
            </h3>
            <p className="mt-0.5 text-xs text-[#8E95A2]">
              把多个企微群归属到同一业务域（如工地项目组、客户售后组），CorpDock 可按组统一路由或一键群发
            </p>
          </div>
          <button
            onClick={() => setGroupModal(true)}
            className="inline-flex items-center gap-1.5 rounded-xl bg-[#0D9468] px-3.5 py-2 text-xs font-medium text-white shadow-2xs hover:bg-[#0A7C57]"
          >
            <Plus className="h-3.5 w-3.5" /> 新建业务分组
          </button>
        </div>

        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
          {groups.map((g) => (
            <div
              key={g.id}
              className="flex flex-col justify-between rounded-2xl border border-[#EBECEF] bg-[#F8F9FA] p-4 transition hover:border-[#C5E6D8] hover:bg-white"
            >
              <div>
                <div className="flex items-start justify-between gap-2">
                  <div>
                    <div className="text-sm font-semibold text-[#18181B]">{g.name}</div>
                    <div className="mt-0.5 font-mono text-[10px] text-[#8E95A2]">{g.id}</div>
                  </div>
                  <span className="rounded-full bg-[#EEF7F3] px-2 py-0.5 text-[11px] font-medium text-[#0B7A56]">
                    {REPLY_MODE_LABELS[g.replyMode] ?? g.replyMode}
                  </span>
                </div>
                <p className="mt-2 line-clamp-2 text-xs text-[#52525B]">
                  {g.description || '未填写分组说明'}
                </p>
                <div className="mt-3 space-y-1 text-[11px] text-[#8E95A2]">
                  <div>绑定大脑：{g.agentName || '未绑定'}</div>
                  <div>纳管群聊：{g.roomCount} 个</div>
                </div>
              </div>

              <div className="mt-4 flex items-center justify-between border-t border-[#EBECEF] pt-3">
                <button
                  onClick={() => setBroadcastTarget(g)}
                  className="inline-flex items-center gap-1 rounded-lg bg-[#EEF7F3] px-2.5 py-1.5 text-[11px] font-medium text-[#0B7A56] hover:bg-[#dff2ea]"
                >
                  <Megaphone className="h-3.5 w-3.5" /> 按组一键群发
                </button>
                <button
                  onClick={async () => {
                    await DockBridgeAPI.deleteGroup(g.id)
                    await load()
                  }}
                  className="rounded-lg p-1.5 text-[#8E95A2] hover:bg-red-50 hover:text-red-600"
                  title="删除分组"
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
          ))}
          {groups.length === 0 && (
            <div className="col-span-full rounded-xl border border-dashed border-[#EBECEF] py-8 text-center text-xs text-[#8E95A2]">
              暂无业务分组，点击右上角「新建业务分组」或通过 CorpDock Bootstrap 接口自动创建
            </div>
          )}
        </div>
      </div>

      {/* Rooms Asset Table */}
      <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
        <div className="mb-4 flex items-center justify-between">
          <div>
            <h3 className="text-sm font-semibold text-[#18181B]">纳管群聊资产 ({rooms.length})</h3>
            <p className="mt-0.5 text-xs text-[#8E95A2]">
              自动从企微收发消息与 512/515 指令回执沉淀，也支持手动纳管
            </p>
          </div>
          <button
            onClick={() => setRoomModal(true)}
            className="inline-flex items-center gap-1.5 rounded-xl border border-[#EBECEF] bg-white px-3.5 py-2 text-xs font-medium text-[#18181B] hover:bg-[#F8F9FA]"
          >
            <Plus className="h-3.5 w-3.5 text-[#0D9468]" /> 手动纳管群聊
          </button>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr className="border-b border-[#EBECEF] text-[#8E95A2]">
                <th className="pb-2.5 font-medium">群聊名称</th>
                <th className="pb-2.5 font-medium">所属业务分组</th>
                <th className="pb-2.5 font-medium">成员数</th>
                <th className="pb-2.5 font-medium">机器人</th>
                <th className="pb-2.5 font-medium">AI 路由</th>
                <th className="pb-2.5 text-right font-medium">操作</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#F3F4F6]">
              {rooms.map((rm) => (
                <tr key={rm.id} className="hover:bg-[#F8F9FA]">
                  <td className="py-3 pr-3">
                    <div className="font-medium text-[#18181B]">{rm.roomName}</div>
                    <div className="text-[11px] text-[#8E95A2]">{rm.remark || rm.id}</div>
                  </td>
                  <td className="py-3 pr-3">
                    <select
                      value={rm.groupId ?? ''}
                      onChange={async (e) => {
                        await DockBridgeAPI.updateRoom(rm.id, { groupId: e.target.value })
                        await load()
                      }}
                      className="rounded-lg border border-[#EBECEF] bg-white px-2 py-1 text-xs outline-none focus:border-[#0D9468]"
                    >
                      <option value="">未分组</option>
                      {groups.map((g) => (
                        <option key={g.id} value={g.id}>
                          {g.name}
                        </option>
                      ))}
                    </select>
                  </td>
                  <td className="py-3 pr-3 font-mono text-[#52525B]">{rm.memberCount} 人</td>
                  <td className="py-3 pr-3 font-mono text-[#52525B]">{rm.robotId}</td>
                  <td className="py-3 pr-3">
                    <span
                      className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${
                        rm.aiEnabled ? 'bg-[#EEF7F3] text-[#0B7A56]' : 'bg-[#F3F4F6] text-[#52525B]'
                      }`}
                    >
                      {rm.aiEnabled ? '已启用' : '已暂停'}
                    </span>
                  </td>
                  <td className="py-3 text-right">
                    <div className="inline-flex items-center gap-1.5">
                      <button
                        onClick={() => onOpenChat(rm.id)}
                        className="inline-flex items-center gap-1 rounded-lg bg-[#EEF7F3] px-2.5 py-1 text-[11px] font-medium text-[#0B7A56] hover:bg-[#dff2ea]"
                      >
                        <MessageSquare className="h-3 w-3" /> 进入对话
                      </button>
                      <button
                        onClick={async () => {
                          try {
                            await DockBridgeAPI.syncRoom(rm.id)
                            setToast({ ok: true, text: `已下发 [${rm.roomName}] 成员同步指令 (512/515)` })
                          } catch (e) {
                            setToast({ ok: false, text: e instanceof Error ? e.message : '同步失败' })
                          }
                        }}
                        className="inline-flex items-center gap-1 rounded-lg border border-[#EBECEF] bg-white px-2 py-1 text-[11px] text-[#52525B] hover:bg-[#F8F9FA]"
                      >
                        <RefreshCw className="h-3 w-3" /> 同步
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {/* Create Group Modal */}
      {groupModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/30 p-4">
          <div className="w-full max-w-md rounded-2xl border border-[#EBECEF] bg-white p-6 shadow-2xl">
            <div className="mb-4 flex items-center justify-between">
              <h4 className="text-sm font-semibold text-[#18181B]">新建业务分组</h4>
              <button onClick={() => setGroupModal(false)} className="text-[#8E95A2]">
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="space-y-3 text-xs">
              <input
                value={gName}
                onChange={(e) => setGName(e.target.value)}
                placeholder="分组名称（如：金华工地项目组）"
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              />
              <input
                value={gDesc}
                onChange={(e) => setGDesc(e.target.value)}
                placeholder="分组用途说明"
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              />
              <input
                value={gAgent}
                onChange={(e) => setGAgent(e.target.value)}
                placeholder="绑定 CorpDock Agent 名称"
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              />
              <input
                value={gWebhook}
                onChange={(e) => setGWebhook(e.target.value)}
                placeholder="专属 Webhook 回调地址（可选）"
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              />
              <select
                value={gMode}
                onChange={(e) => setGMode(e.target.value)}
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              >
                <option value="at_only">仅 @ 我回复（推荐）</option>
                <option value="auto_all">全量自动回复</option>
                <option value="archive_only">仅存档不回复</option>
                <option value="disabled">禁用</option>
              </select>
              <div className="flex justify-end gap-2 pt-2">
                <button
                  onClick={() => setGroupModal(false)}
                  className="rounded-xl border border-[#EBECEF] px-4 py-2 text-[#52525B]"
                >
                  取消
                </button>
                <button
                  onClick={() => void handleCreateGroup()}
                  className="rounded-xl bg-[#0D9468] px-4 py-2 font-medium text-white hover:bg-[#0A7C57]"
                >
                  创建分组
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Add Room Modal */}
      {roomModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/30 p-4">
          <div className="w-full max-w-md rounded-2xl border border-[#EBECEF] bg-white p-6 shadow-2xl">
            <div className="mb-4 flex items-center justify-between">
              <h4 className="text-sm font-semibold text-[#18181B]">手动纳管企微群聊</h4>
              <button onClick={() => setRoomModal(false)} className="text-[#8E95A2]">
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="space-y-3 text-xs">
              <input
                value={rName}
                onChange={(e) => setRName(e.target.value)}
                placeholder="群聊名称（需与企微会话名一致，如 1群）"
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              />
              <select
                value={rGroupId}
                onChange={(e) => setRGroupId(e.target.value)}
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              >
                <option value="">暂不分组</option>
                {groups.map((g) => (
                  <option key={g.id} value={g.id}>
                    {g.name}
                  </option>
                ))}
              </select>
              <input
                value={rRemark}
                onChange={(e) => setRRemark(e.target.value)}
                placeholder="群备注（可选）"
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              />
              <div className="flex justify-end gap-2 pt-2">
                <button
                  onClick={() => setRoomModal(false)}
                  className="rounded-xl border border-[#EBECEF] px-4 py-2 text-[#52525B]"
                >
                  取消
                </button>
                <button
                  onClick={() => void handleCreateRoom()}
                  className="rounded-xl bg-[#0D9468] px-4 py-2 font-medium text-white hover:bg-[#0A7C57]"
                >
                  保存纳管
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Broadcast Modal */}
      {broadcastTarget && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/30 p-4">
          <div className="w-full max-w-md rounded-2xl border border-[#EBECEF] bg-white p-6 shadow-2xl">
            <div className="mb-3 flex items-center justify-between">
              <h4 className="text-sm font-semibold text-[#18181B]">
                按组一键群发 · {broadcastTarget.name}
              </h4>
              <button onClick={() => setBroadcastTarget(null)} className="text-[#8E95A2]">
                <X className="h-4 w-4" />
              </button>
            </div>
            <p className="mb-3 text-xs text-[#8E95A2]">
              将向该分组下所有未开启免打扰的群聊（共 {broadcastTarget.roomCount} 个群）依次下发通知，并同步记入各群双向聊天记录。
            </p>
            <textarea
              value={broadcastContent}
              onChange={(e) => setBroadcastContent(e.target.value)}
              rows={4}
              placeholder="输入要群发的通知正文..."
              className="w-full rounded-xl border border-[#EBECEF] bg-[#F8F9FA] p-3 text-xs outline-none focus:border-[#0D9468] focus:bg-white"
            />
            <div className="mt-4 flex justify-end gap-2">
              <button
                onClick={() => setBroadcastTarget(null)}
                className="rounded-xl border border-[#EBECEF] px-4 py-2 text-xs text-[#52525B]"
              >
                取消
              </button>
              <button
                onClick={() => void handleBroadcast()}
                disabled={broadcasting || !broadcastContent.trim()}
                className="rounded-xl bg-[#0D9468] px-4 py-2 text-xs font-medium text-white hover:bg-[#0A7C57] disabled:opacity-50"
              >
                {broadcasting ? '群发中...' : '确认群发'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

import { useEffect, useState } from 'react'
import { Plus, Search, Trash2, Users, X } from 'lucide-react'
import { ContactItem, DockBridgeAPI } from '../lib/api'

interface ContactsPageProps {
  selectedRobot: string
  refreshKey: number
}

export default function ContactsPage({ selectedRobot, refreshKey }: ContactsPageProps) {
  const [contacts, setContacts] = useState<ContactItem[]>([])
  const [search, setSearch] = useState('')
  const [modalOpen, setModalOpen] = useState(false)
  const [name, setName] = useState('')
  const [remark, setRemark] = useState('')
  const [phone, setPhone] = useState('')
  const [tagsText, setTagsText] = useState('')

  const load = async () => {
    const res = await DockBridgeAPI.listContacts({ search: search.trim() || undefined })
    setContacts(res.data ?? [])
  }

  useEffect(() => {
    void load()
  }, [refreshKey])

  const handleSave = async () => {
    if (!name.trim()) return
    await DockBridgeAPI.upsertContact({
      robotId: selectedRobot || 'android-11-bot',
      name: name.trim(),
      remark: remark.trim(),
      phone: phone.trim(),
      tags: tagsText
        .split(/[,，]/)
        .map((s) => s.trim())
        .filter(Boolean),
      source: 'manual',
    })
    setModalOpen(false)
    setName('')
    setRemark('')
    setPhone('')
    setTagsText('')
    await load()
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#EBECEF] bg-white p-4 shadow-2xs">
        <div className="relative w-72">
          <Search className="pointer-events-none absolute top-2.5 left-3 h-3.5 w-3.5 text-[#8E95A2]" />
          <input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && void load()}
            placeholder="搜索联系人昵称 / 备注 / 手机号..."
            className="w-full rounded-xl border border-[#EBECEF] bg-[#F8F9FA] py-2 pr-3 pl-8 text-xs outline-none focus:border-[#0D9468] focus:bg-white"
          />
        </div>
        <button
          onClick={() => setModalOpen(true)}
          className="inline-flex items-center gap-1.5 rounded-xl bg-[#0D9468] px-3.5 py-2 text-xs font-medium text-white shadow-2xs hover:bg-[#0A7C57]"
        >
          <Plus className="h-3.5 w-3.5" /> 新增联系人
        </button>
      </div>

      <div className="rounded-2xl border border-[#EBECEF] bg-white p-5 shadow-2xs">
        <div className="mb-4 flex items-center gap-2">
          <Users className="h-4 w-4 text-[#0D9468]" />
          <h3 className="text-sm font-semibold text-[#18181B]">
            联系人与客户档案 ({contacts.length})
          </h3>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr className="border-b border-[#EBECEF] text-[#8E95A2]">
                <th className="pb-2.5 font-medium">联系人</th>
                <th className="pb-2.5 font-medium">备注 / 手机号</th>
                <th className="pb-2.5 font-medium">标签</th>
                <th className="pb-2.5 font-medium">所在群聊</th>
                <th className="pb-2.5 font-medium">来源</th>
                <th className="pb-2.5 text-right font-medium">操作</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#F3F4F6]">
              {contacts.map((c) => (
                <tr key={c.id} className="hover:bg-[#F8F9FA]">
                  <td className="py-3 pr-3 font-medium text-[#18181B]">{c.name}</td>
                  <td className="py-3 pr-3 text-[#52525B]">
                    {c.remark || '-'} {c.phone ? `· ${c.phone}` : ''}
                  </td>
                  <td className="py-3 pr-3">
                    <div className="flex flex-wrap gap-1">
                      {(c.tags ?? []).map((t) => (
                        <span
                          key={t}
                          className="rounded-full bg-[#EEF7F3] px-2 py-0.5 text-[10px] font-medium text-[#0B7A56]"
                        >
                          {t}
                        </span>
                      ))}
                    </div>
                  </td>
                  <td className="py-3 pr-3">
                    <div className="flex flex-wrap gap-1">
                      {(c.rooms ?? []).map((rm) => (
                        <span
                          key={rm}
                          className="rounded-md bg-[#F3F4F6] px-1.5 py-0.5 text-[10px] text-[#52525B]"
                        >
                          {rm}
                        </span>
                      ))}
                    </div>
                  </td>
                  <td className="py-3 pr-3 text-[#8E95A2]">{c.source || 'group_sync'}</td>
                  <td className="py-3 text-right">
                    <button
                      onClick={async () => {
                        await DockBridgeAPI.deleteContact(c.id)
                        await load()
                      }}
                      className="rounded-lg p-1.5 text-[#8E95A2] hover:bg-red-50 hover:text-red-600"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </td>
                </tr>
              ))}
              {contacts.length === 0 && (
                <tr>
                  <td colSpan={6} className="py-10 text-center text-[#8E95A2]">
                    暂无联系人（在群聊中点击「同步 512」将自动提取全部群成员入库）
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      {modalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/30 p-4">
          <div className="w-full max-w-md rounded-2xl border border-[#EBECEF] bg-white p-6 shadow-2xl">
            <div className="mb-4 flex items-center justify-between">
              <h4 className="text-sm font-semibold text-[#18181B]">新增联系人</h4>
              <button onClick={() => setModalOpen(false)} className="text-[#8E95A2]">
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="space-y-3 text-xs">
              <input
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="微信/企微昵称"
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              />
              <input
                value={remark}
                onChange={(e) => setRemark(e.target.value)}
                placeholder="备注名（可选）"
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              />
              <input
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
                placeholder="手机号（可选）"
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              />
              <input
                value={tagsText}
                onChange={(e) => setTagsText(e.target.value)}
                placeholder="标签，逗号分隔（如：VIP, 金华项目）"
                className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 outline-none focus:border-[#0D9468]"
              />
              <div className="flex justify-end gap-2 pt-2">
                <button
                  onClick={() => setModalOpen(false)}
                  className="rounded-xl border border-[#EBECEF] px-4 py-2 text-[#52525B]"
                >
                  取消
                </button>
                <button
                  onClick={() => void handleSave()}
                  className="rounded-xl bg-[#0D9468] px-4 py-2 font-medium text-white hover:bg-[#0A7C57]"
                >
                  保存
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

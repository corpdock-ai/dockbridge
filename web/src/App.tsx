import { useEffect, useState } from 'react'
import {
  Activity,
  Code2,
  Database,
  FileSearch,
  FolderKanban,
  LayoutDashboard,
  Link2,
  MessageSquare,
  PanelLeftClose,
  PanelLeftOpen,
  RefreshCw,
  Settings,
  Smartphone,
  Terminal,
  Users,
  X,
} from 'lucide-react'
import {
  DockBridgeAPI,
  GatewayConfig,
  loadGatewayConfig,
  saveGatewayConfig,
} from './lib/api'
import DashboardPage from './pages/DashboardPage'
import ChatWorkspacePage from './pages/ChatWorkspacePage'
import GroupsRoomsPage from './pages/GroupsRoomsPage'
import ContactsPage from './pages/ContactsPage'
import RobotsPage from './pages/RobotsPage'
import PlaygroundPage from './pages/PlaygroundPage'
import AuditLogsPage from './pages/AuditLogsPage'
import CallbacksPage from './pages/CallbacksPage'
import RulesPage from './pages/RulesPage'

type NavId =
  | 'dashboard'
  | 'chat'
  | 'groups'
  | 'contacts'
  | 'robots'
  | 'playground'
  | 'audit'
  | 'callbacks'
  | 'rules'

interface NavItem {
  id: NavId
  label: string
  section: 'business' | 'ops'
  icon: React.ComponentType<{ className?: string }>
}

const NAV_ITEMS: NavItem[] = [
  { id: 'dashboard', label: '概览仪表盘', section: 'business', icon: LayoutDashboard },
  { id: 'chat', label: '群聊对话工作台', section: 'business', icon: MessageSquare },
  { id: 'groups', label: '业务分组与群资产', section: 'business', icon: FolderKanban },
  { id: 'contacts', label: '联系人档案', section: 'business', icon: Users },
  { id: 'robots', label: '设备与机器人', section: 'ops', icon: Smartphone },
  { id: 'playground', label: '指令调试台 (28)', section: 'ops', icon: Terminal },
  { id: 'audit', label: '消息与指令审计', section: 'ops', icon: FileSearch },
  { id: 'callbacks', label: 'CorpDock 联动', section: 'ops', icon: Link2 },
  { id: 'rules', label: '控件规则热更', section: 'ops', icon: Code2 },
]

export default function App() {
  const [activeNav, setActiveNav] = useState<NavId>('dashboard')
  const [activeChatRoomId, setActiveChatRoomId] = useState<string | undefined>(undefined)
  const [collapsed, setCollapsed] = useState(false)
  const [settingsOpen, setSettingsOpen] = useState(false)
  const [cfg, setCfg] = useState<GatewayConfig>(() => loadGatewayConfig())
  const [draftCfg, setDraftCfg] = useState<GatewayConfig>(() => loadGatewayConfig())

  const [gatewayOk, setGatewayOk] = useState<boolean | null>(null)
  const [dbDriver, setDbDriver] = useState<string>('')
  const [onlineCount, setOnlineCount] = useState(0)
  const [knownRobots, setKnownRobots] = useState<string[]>(['android-11-bot'])
  const [selectedRobot, setSelectedRobot] = useState('android-11-bot')
  const [refreshKey, setRefreshKey] = useState(0)

  const syncMeta = async () => {
    try {
      const [h, st] = await Promise.all([DockBridgeAPI.health(), DockBridgeAPI.stats()])
      setGatewayOk(h.status === 'ok')
      setOnlineCount(st.onlineDevices)
      setDbDriver(st.data.dbDriver ?? '')
      const robots = Array.from(
        new Set([...(st.onlineIds ?? []), ...(st.data.knownRobots ?? [])]),
      )
      if (robots.length > 0) {
        setKnownRobots(robots)
        if (!robots.includes(selectedRobot)) {
          setSelectedRobot(robots[0])
        }
      }
    } catch {
      setGatewayOk(false)
    }
  }

  useEffect(() => {
    void syncMeta()
    const timer = setInterval(() => void syncMeta(), 15000)
    return () => clearInterval(timer)
  }, [refreshKey, cfg])

  const handleSaveSettings = () => {
    saveGatewayConfig(draftCfg)
    setCfg(draftCfg)
    setSettingsOpen(false)
    setRefreshKey((k) => k + 1)
  }

  const currentNav = NAV_ITEMS.find((n) => n.id === activeNav) ?? NAV_ITEMS[0]
  const businessNavs = NAV_ITEMS.filter((n) => n.section === 'business')
  const opsNavs = NAV_ITEMS.filter((n) => n.section === 'ops')

  return (
    <div className="flex min-h-screen bg-[#F8F9FA] text-[#18181B]">
      {/* Left Sidebar (CorpDock visual style) */}
      <aside
        className={`sticky top-0 flex h-screen shrink-0 flex-col border-r border-[#EBECEF] bg-white transition-all duration-200 ${
          collapsed ? 'w-[68px]' : 'w-[240px]'
        }`}
      >
        <div className="flex h-15 items-center justify-between border-b border-[#EBECEF] px-4">
          {!collapsed && (
            <div className="flex items-center gap-2.5">
              <div className="flex h-8 w-8 items-center justify-center rounded-xl bg-[#0D9468] text-white shadow-2xs">
                <Activity className="h-4 w-4" />
              </div>
              <div>
                <div className="text-sm font-semibold leading-none text-[#18181B]">DockBridge</div>
                <div className="mt-1 text-[10px] text-[#8E95A2]">企微通道管控平台 · v0.2</div>
              </div>
            </div>
          )}
          <button
            type="button"
            onClick={() => setCollapsed((c) => !c)}
            className="rounded-lg p-1.5 text-[#8E95A2] hover:bg-[#F3F4F6] hover:text-[#18181B]"
          >
            {collapsed ? <PanelLeftOpen className="h-4 w-4" /> : <PanelLeftClose className="h-4 w-4" />}
          </button>
        </div>

        <nav className="flex-1 space-y-4 overflow-y-auto p-2.5">
          <div>
            {!collapsed && (
              <div className="mb-1.5 px-3 text-[10px] font-semibold tracking-wider text-[#8E95A2]">
                业务管控
              </div>
            )}
            <div className="space-y-0.5">
              {businessNavs.map((item) => (
                <NavButton
                  key={item.id}
                  item={item}
                  active={item.id === activeNav}
                  collapsed={collapsed}
                  onClick={() => setActiveNav(item.id)}
                />
              ))}
            </div>
          </div>

          <div>
            {!collapsed && (
              <div className="mb-1.5 px-3 text-[10px] font-semibold tracking-wider text-[#8E95A2]">
                通道运维与对接
              </div>
            )}
            <div className="space-y-0.5">
              {opsNavs.map((item) => (
                <NavButton
                  key={item.id}
                  item={item}
                  active={item.id === activeNav}
                  collapsed={collapsed}
                  onClick={() => setActiveNav(item.id)}
                />
              ))}
            </div>
          </div>
        </nav>

        <div className="border-t border-[#EBECEF] p-2.5">
          <button
            type="button"
            onClick={() => {
              setDraftCfg(cfg)
              setSettingsOpen(true)
            }}
            className="flex w-full items-center gap-2.5 rounded-xl border border-[#EBECEF] bg-[#F8F9FA] px-3 py-2 text-left text-xs transition hover:bg-[#F3F4F6]"
          >
            <Settings className="h-4 w-4 shrink-0 text-[#52525B]" />
            {!collapsed && (
              <div className="min-w-0 flex-1">
                <div className="truncate font-medium text-[#18181B]">网关连接设置</div>
                <div className="truncate font-mono text-[10px] text-[#8E95A2]">
                  {cfg.baseUrl || '同源代理 (:8787)'}
                </div>
              </div>
            )}
          </button>
        </div>
      </aside>

      {/* Main Column */}
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-20 flex h-15 items-center justify-between border-b border-[#EBECEF] bg-white/90 px-6 backdrop-blur-xs">
          <div className="flex items-center gap-2.5">
            <h1 className="text-base font-semibold text-[#18181B]">{currentNav.label}</h1>
            <span
              className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-[11px] font-medium ${
                gatewayOk
                  ? 'bg-[#EEF7F3] text-[#0B7A56]'
                  : gatewayOk === false
                    ? 'bg-red-50 text-red-600'
                    : 'bg-[#F3F4F6] text-[#8E95A2]'
              }`}
            >
              <span
                className={`h-1.5 w-1.5 rounded-full ${
                  gatewayOk ? 'bg-[#0D9468]' : gatewayOk === false ? 'bg-red-500' : 'bg-zinc-400'
                }`}
              />
              {gatewayOk ? `网关正常 · 在线 ${onlineCount}` : gatewayOk === false ? '网关未连接' : '检测中'}
            </span>
            {dbDriver && (
              <span className="hidden items-center gap-1 rounded-full border border-[#EBECEF] bg-[#F8F9FA] px-2.5 py-0.5 font-mono text-[10px] font-medium text-[#52525B] md:inline-flex">
                <Database className="h-3 w-3 text-[#0D9468]" />
                {dbDriver === 'postgres' ? 'PostgreSQL' : 'SQLite'}
              </span>
            )}
          </div>

          <div className="flex items-center gap-2.5">
            <div className="hidden items-center gap-1.5 rounded-xl border border-[#EBECEF] bg-[#F8F9FA] px-2.5 py-1 text-xs sm:flex">
              <span className="text-[#8E95A2]">当前设备</span>
              <select
                value={selectedRobot}
                onChange={(e) => setSelectedRobot(e.target.value)}
                className="bg-transparent font-mono text-xs font-medium text-[#18181B] outline-none"
              >
                {knownRobots.map((r) => (
                  <option key={r} value={r}>
                    {r}
                  </option>
                ))}
              </select>
            </div>
            <button
              type="button"
              onClick={() => setRefreshKey((k) => k + 1)}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[#EBECEF] bg-white px-3 py-1.5 text-xs font-medium text-[#52525B] hover:bg-[#F8F9FA]"
            >
              <RefreshCw className="h-3.5 w-3.5" /> 刷新
            </button>
          </div>
        </header>

        <main className="mx-auto w-full max-w-7xl flex-1 p-5">
          {activeNav === 'dashboard' && (
            <DashboardPage
              selectedRobot={selectedRobot}
              onNavigate={(t) => setActiveNav(t as NavId)}
              onSelectRobot={setSelectedRobot}
              refreshKey={refreshKey}
            />
          )}
          {activeNav === 'chat' && (
            <ChatWorkspacePage initialRoomId={activeChatRoomId} refreshKey={refreshKey} />
          )}
          {activeNav === 'groups' && (
            <GroupsRoomsPage
              selectedRobot={selectedRobot}
              onOpenChat={(roomId) => {
                setActiveChatRoomId(roomId)
                setActiveNav('chat')
              }}
              refreshKey={refreshKey}
            />
          )}
          {activeNav === 'contacts' && (
            <ContactsPage selectedRobot={selectedRobot} refreshKey={refreshKey} />
          )}
          {activeNav === 'robots' && (
            <RobotsPage
              selectedRobot={selectedRobot}
              knownRobots={knownRobots}
              onSelectRobot={setSelectedRobot}
              refreshKey={refreshKey}
            />
          )}
          {activeNav === 'playground' && <PlaygroundPage selectedRobot={selectedRobot} />}
          {activeNav === 'audit' && (
            <AuditLogsPage selectedRobot={selectedRobot} refreshKey={refreshKey} />
          )}
          {activeNav === 'callbacks' && (
            <CallbacksPage selectedRobot={selectedRobot} refreshKey={refreshKey} />
          )}
          {activeNav === 'rules' && <RulesPage refreshKey={refreshKey} />}
        </main>
      </div>

      {/* Gateway Settings Modal */}
      {settingsOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/30 p-4 backdrop-blur-[1px]">
          <div className="w-full max-w-md rounded-2xl border border-[#EBECEF] bg-white p-6 shadow-2xl">
            <div className="mb-4 flex items-center justify-between">
              <h3 className="text-sm font-semibold text-[#18181B]">网关连接与鉴权设置</h3>
              <button
                type="button"
                onClick={() => setSettingsOpen(false)}
                className="rounded-lg p-1 text-[#8E95A2] hover:bg-[#F3F4F6]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="space-y-4 text-xs">
              <div>
                <label className="mb-1.5 block font-medium text-[#18181B]">
                  Go 网关地址（留空则走同源 / Vite 代理）
                </label>
                <input
                  type="text"
                  value={draftCfg.baseUrl}
                  onChange={(e) => setDraftCfg({ ...draftCfg, baseUrl: e.target.value })}
                  placeholder="例如 http://127.0.0.1:8787"
                  className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 font-mono text-xs outline-none focus:border-[#0D9468]"
                />
              </div>
              <div>
                <label className="mb-1.5 block font-medium text-[#18181B]">
                  Bearer Token（对应 DOCKBRIDGE_AUTH_TOKEN）
                </label>
                <input
                  type="password"
                  value={draftCfg.token}
                  onChange={(e) => setDraftCfg({ ...draftCfg, token: e.target.value })}
                  placeholder="change-me"
                  className="w-full rounded-xl border border-[#EBECEF] px-3 py-2 font-mono text-xs outline-none focus:border-[#0D9468]"
                />
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={() => setSettingsOpen(false)}
                  className="rounded-xl border border-[#EBECEF] px-4 py-2 text-xs text-[#52525B] hover:bg-[#F8F9FA]"
                >
                  取消
                </button>
                <button
                  type="button"
                  onClick={handleSaveSettings}
                  className="rounded-xl bg-[#0D9468] px-4 py-2 text-xs font-medium text-white hover:bg-[#0A7C57]"
                >
                  保存并重连
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

function NavButton({
  item,
  active,
  collapsed,
  onClick,
}: {
  item: NavItem
  active: boolean
  collapsed: boolean
  onClick: () => void
}) {
  const Icon = item.icon
  return (
    <button
      type="button"
      onClick={onClick}
      title={collapsed ? item.label : undefined}
      className={`flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-xs font-medium transition ${
        active
          ? 'bg-[#EEF7F3] text-[#0B7A56]'
          : 'text-[#52525B] hover:bg-[#F8F9FA] hover:text-[#18181B]'
      }`}
    >
      <Icon className={`h-4 w-4 shrink-0 ${active ? 'text-[#0D9468]' : 'text-[#8E95A2]'}`} />
      {!collapsed && <span className="truncate">{item.label}</span>}
    </button>
  )
}

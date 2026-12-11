import { useEffect, useState } from 'react'
import {
  Activity,
  Code2,
  FileSearch,
  LayoutDashboard,
  Link2,
  PanelLeftClose,
  PanelLeftOpen,
  RefreshCw,
  Settings,
  Smartphone,
  Terminal,
  X,
} from 'lucide-react'
import {
  DockBridgeAPI,
  GatewayConfig,
  loadGatewayConfig,
  saveGatewayConfig,
} from './lib/api'
import DashboardPage from './pages/DashboardPage'
import RobotsPage from './pages/RobotsPage'
import PlaygroundPage from './pages/PlaygroundPage'
import AuditLogsPage from './pages/AuditLogsPage'
import CallbacksPage from './pages/CallbacksPage'
import RulesPage from './pages/RulesPage'

type NavId = 'dashboard' | 'robots' | 'playground' | 'audit' | 'callbacks' | 'rules'

const NAV_ITEMS: { id: NavId; label: string; icon: React.ComponentType<{ className?: string }> }[] = [
  { id: 'dashboard', label: '概览仪表盘', icon: LayoutDashboard },
  { id: 'robots', label: '设备与机器人', icon: Smartphone },
  { id: 'playground', label: '指令调试台 (28)', icon: Terminal },
  { id: 'audit', label: '消息与指令审计', icon: FileSearch },
  { id: 'callbacks', label: '回调与 CorpDock', icon: Link2 },
  { id: 'rules', label: '控件规则热更', icon: Code2 },
]

export default function App() {
  const [activeNav, setActiveNav] = useState<NavId>('dashboard')
  const [collapsed, setCollapsed] = useState(false)
  const [settingsOpen, setSettingsOpen] = useState(false)
  const [cfg, setCfg] = useState<GatewayConfig>(() => loadGatewayConfig())
  const [draftCfg, setDraftCfg] = useState<GatewayConfig>(() => loadGatewayConfig())

  const [gatewayOk, setGatewayOk] = useState<boolean | null>(null)
  const [onlineCount, setOnlineCount] = useState(0)
  const [knownRobots, setKnownRobots] = useState<string[]>(['android-11-bot'])
  const [selectedRobot, setSelectedRobot] = useState('android-11-bot')
  const [refreshKey, setRefreshKey] = useState(0)

  const syncMeta = async () => {
    try {
      const [h, st] = await Promise.all([DockBridgeAPI.health(), DockBridgeAPI.stats()])
      setGatewayOk(h.status === 'ok')
      setOnlineCount(st.onlineDevices)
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

  return (
    <div className="flex min-h-screen bg-[#F8F9FA] text-[#18181B]">
      {/* Left Sidebar (CorpDock visual style) */}
      <aside
        className={`sticky top-0 flex h-screen shrink-0 flex-col border-r border-[#EBECEF] bg-white transition-all duration-200 ${
          collapsed ? 'w-[68px]' : 'w-[240px]'
        }`}
      >
        {/* Brand */}
        <div className="flex h-15 items-center justify-between border-b border-[#EBECEF] px-4">
          {!collapsed && (
            <div className="flex items-center gap-2.5">
              <div className="flex h-8 w-8 items-center justify-center rounded-xl bg-[#0D9468] text-white shadow-2xs">
                <Activity className="h-4 w-4" />
              </div>
              <div>
                <div className="text-sm font-semibold leading-none text-[#18181B]">DockBridge</div>
                <div className="mt-1 text-[10px] text-[#8E95A2]">开源企微通道 · Apache-2.0</div>
              </div>
            </div>
          )}
          <button
            onClick={() => setCollapsed((c) => !c)}
            className="rounded-lg p-1.5 text-[#8E95A2] hover:bg-[#F3F4F6] hover:text-[#18181B]"
            title={collapsed ? '展开侧边栏' : '收起侧边栏'}
          >
            {collapsed ? <PanelLeftOpen className="h-4 w-4" /> : <PanelLeftClose className="h-4 w-4" />}
          </button>
        </div>

        {/* Navigation */}
        <nav className="flex-1 space-y-1 p-2.5">
          {NAV_ITEMS.map((item) => {
            const Icon = item.icon
            const active = item.id === activeNav
            return (
              <button
                key={item.id}
                onClick={() => setActiveNav(item.id)}
                title={collapsed ? item.label : undefined}
                className={`flex w-full items-center gap-2.5 rounded-xl px-3 py-2.5 text-xs font-medium transition ${
                  active
                    ? 'bg-[#EEF7F3] text-[#0B7A56]'
                    : 'text-[#52525B] hover:bg-[#F8F9FA] hover:text-[#18181B]'
                }`}
              >
                <Icon className={`h-4 w-4 shrink-0 ${active ? 'text-[#0D9468]' : 'text-[#8E95A2]'}`} />
                {!collapsed && <span className="truncate">{item.label}</span>}
              </button>
            )
          })}
        </nav>

        {/* Bottom Gateway Connection Button */}
        <div className="border-t border-[#EBECEF] p-2.5">
          <button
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
        {/* Top Bar */}
        <header className="sticky top-0 z-20 flex h-15 items-center justify-between border-b border-[#EBECEF] bg-white/90 px-6 backdrop-blur-xs">
          <div className="flex items-center gap-3">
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
              {gatewayOk ? `网关正常 · 在线设备 ${onlineCount}` : gatewayOk === false ? '网关未连接' : '检测中...'}
            </span>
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
              onClick={() => setRefreshKey((k) => k + 1)}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[#EBECEF] bg-white px-3 py-1.5 text-xs font-medium text-[#52525B] hover:bg-[#F8F9FA]"
            >
              <RefreshCw className="h-3.5 w-3.5" /> 刷新
            </button>
          </div>
        </header>

        {/* Page Canvas */}
        <main className="mx-auto w-full max-w-7xl flex-1 p-6">
          {activeNav === 'dashboard' && (
            <DashboardPage
              selectedRobot={selectedRobot}
              onNavigate={(t) => setActiveNav(t as NavId)}
              onSelectRobot={setSelectedRobot}
              refreshKey={refreshKey}
            />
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
                  onClick={() => setSettingsOpen(false)}
                  className="rounded-xl border border-[#EBECEF] px-4 py-2 text-xs text-[#52525B] hover:bg-[#F8F9FA]"
                >
                  取消
                </button>
                <button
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

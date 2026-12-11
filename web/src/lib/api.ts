export interface GatewayConfig {
  baseUrl: string
  token: string
}

const STORAGE_KEY = 'dockbridge_console_cfg_v1'

export function loadGatewayConfig(): GatewayConfig {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<GatewayConfig>
      return {
        baseUrl: typeof parsed.baseUrl === 'string' ? parsed.baseUrl : '',
        token: typeof parsed.token === 'string' ? parsed.token : 'change-me',
      }
    }
  } catch {
    // ignore storage errors
  }
  return { baseUrl: '', token: 'change-me' }
}

export function saveGatewayConfig(cfg: GatewayConfig): void {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(cfg))
}

export class ApiError extends Error {
  status: number
  body: unknown
  constructor(status: number, message: string, body?: unknown) {
    super(message)
    this.status = status
    this.body = body
  }
}

export async function apiRequest<T>(
  path: string,
  options: {
    method?: string
    body?: unknown
    rawBody?: string
    cfg?: GatewayConfig
  } = {},
): Promise<T> {
  const cfg = options.cfg ?? loadGatewayConfig()
  const base = cfg.baseUrl.trim().replace(/\/+$/, '')
  const url = `${base}${path}`

  const headers: Record<string, string> = {}
  if (cfg.token.trim()) {
    headers['Authorization'] = `Bearer ${cfg.token.trim()}`
  }
  if (options.body !== undefined || options.rawBody !== undefined) {
    headers['Content-Type'] = 'application/json'
  }

  const res = await fetch(url, {
    method: options.method ?? 'GET',
    headers,
    body: options.rawBody !== undefined ? options.rawBody : options.body !== undefined ? JSON.stringify(options.body) : undefined,
  })

  const text = await res.text()
  let parsed: unknown = text
  try {
    parsed = text ? JSON.parse(text) : {}
  } catch {
    // keep raw text
  }

  if (!res.ok) {
    const msg =
      typeof parsed === 'object' && parsed !== null && 'message' in parsed
        ? String((parsed as { message: unknown }).message)
        : `HTTP ${res.status}`
    throw new ApiError(res.status, msg, parsed)
  }
  return parsed as T
}

export interface DeviceInfo {
  robot_id: string
  remote_addr: string
  connected_at: string
  last_seen_at: string
}

export interface TypeStat {
  type: number
  total: number
  succeeded: number
  failed: number
}

export interface DashboardStatsResponse {
  code: number
  message: string
  onlineDevices: number
  onlineIds: string[]
  data: {
    totalCommands: number
    succeededCommands: number
    failedCommands: number
    queuedCommands: number
    totalInbounds: number
    avgLatencyMs: number
    typeBreakdown: TypeStat[]
    knownRobots: string[]
  }
}

export interface CommandRecord {
  messageId?: string
  req_id?: string
  robotId?: string
  robot_id?: string
  type?: number
  status: string
  errorReason?: string
  error_msg?: string
  resultData?: string
  result_data?: string
  timeCost?: number
  latency_ms?: number
  rawMsg?: string
  createTime?: string
  created_at?: string
  updateTime?: string
  updated_at?: string
}

export interface InboundRecord {
  messageId?: string
  message_id?: string
  robotId?: string
  robot_id?: string
  groupName?: string
  room_name?: string
  receivedName?: string
  sender_name?: string
  atMe?: boolean
  at_me?: boolean
  spoken: string
  contextMessages?: string[]
  context_messages?: string[]
  imageCount?: number
  image_count?: number
  createTime?: string
  received_at?: string
}

export interface RobotInfoData {
  robotId: string
  online: boolean
  openCallback: number
  replyAll: string
  callbackUrl?: string
  encryptType: number
  hasSecretKey: boolean
  remoteAddr?: string
  connectedAt?: string
  lastSeenAt?: string
}

export interface CallbackBinding {
  robotId: string
  type: number
  callBackUrl: string
  updateTime: string
}

export interface OnlineLog {
  id: number
  robotId: string
  event: 'online' | 'offline'
  remoteAddr?: string
  createTime: string
}

export const DockBridgeAPI = {
  health: () => apiRequest<{ status: string; service: string; online_devices: number }>('/healthz'),
  stats: () => apiRequest<DashboardStatsResponse>('/api/v1/stats'),
  devices: () => apiRequest<{ code: number; devices: DeviceInfo[] }>('/api/v1/devices'),
  robotInfo: (robotId: string) =>
    apiRequest<{ code: number; data: RobotInfoData }>(`/robot/robotInfo/get?robotId=${encodeURIComponent(robotId)}`),
  updateRobotInfo: (
    robotId: string,
    payload: {
      openCallback: number
      replyAll: string
      callbackUrl: string
      encryptType: number
      secretKey?: string
    },
  ) =>
    apiRequest<{ code: number; message: string }>(`/robot/robotInfo/update?robotId=${encodeURIComponent(robotId)}`, {
      method: 'POST',
      body: payload,
    }),
  onlineLogs: (robotId: string, limit = 30) =>
    apiRequest<{ code: number; data: OnlineLog[] }>(
      `/robot/robotInfo/onlineInfos?robotId=${encodeURIComponent(robotId)}&limit=${limit}`,
    ),
  callbacks: (robotId: string) =>
    apiRequest<{ code: number; data: CallbackBinding[] }>(
      `/robot/robotInfo/callBack/get?robotId=${encodeURIComponent(robotId)}`,
    ),
  bindCallback: (robotId: string, type: number, callBackUrl: string) =>
    apiRequest<{ code: number; message: string }>(
      `/robot/robotInfo/callBack/bind?robotId=${encodeURIComponent(robotId)}`,
      { method: 'POST', body: { type, callBackUrl } },
    ),
  deleteCallback: (robotId: string, type: number) =>
    apiRequest<{ code: number; message: string }>(
      `/robot/robotInfo/callBack/deleteByType?robotId=${encodeURIComponent(robotId)}`,
      { method: 'POST', body: { type } },
    ),
  sendRawMessage: (robotId: string, list: Record<string, unknown>[]) =>
    apiRequest<{ code: number; data: string; message: string; req_id?: string }>(
      `/wework/sendRawMessage?robotId=${encodeURIComponent(robotId)}`,
      { method: 'POST', body: { socketType: 2, list } },
    ),
  clearQueue: (robotId: string) =>
    apiRequest<{ code: number; message: string; req_id?: string }>(
      `/wework/clearQueue?robotId=${encodeURIComponent(robotId)}`,
      { method: 'POST', body: {} },
    ),
  getCommand: (reqId: string) =>
    apiRequest<{ code: number; command: CommandRecord }>(`/api/v1/commands/${encodeURIComponent(reqId)}`),
  rawMsgList: (params: { robotId?: string; type?: number; messageId?: string; page?: number; size?: number }) => {
    const q = new URLSearchParams()
    if (params.robotId) q.set('robotId', params.robotId)
    if (params.type) q.set('type', String(params.type))
    if (params.messageId) q.set('messageId', params.messageId)
    q.set('page', String(params.page ?? 1))
    q.set('size', String(params.size ?? 20))
    return apiRequest<{ code: number; data: { list: CommandRecord[]; page: number; size: number } }>(
      `/robot/rawMsg/list?${q.toString()}`,
    )
  },
  qaLogList: (params: { robotId?: string; room?: string; page?: number; size?: number }) => {
    const q = new URLSearchParams()
    if (params.robotId) q.set('robotId', params.robotId)
    if (params.room) q.set('room', params.room)
    q.set('page', String(params.page ?? 1))
    q.set('size', String(params.size ?? 20))
    return apiRequest<{ code: number; data: { list: InboundRecord[]; page: number; size: number } }>(
      `/robot/qaLog/list?${q.toString()}`,
    )
  },
  getRules: () => apiRequest<Record<string, unknown>>('/api/v1/rules'),
  updateRules: (rawJson: string) =>
    apiRequest<{ code: number; message: string; pushed_devices: number }>('/api/v1/rules', {
      method: 'PUT',
      rawBody: rawJson,
    }),
  reloadRules: () =>
    apiRequest<{ code: number; message: string; pushed_devices: number }>('/api/v1/rules/reload', {
      method: 'POST',
    }),
  testThirdQa2: (spoken: string) =>
    apiRequest<{ code: number; message: string; data: unknown }>('/thirdQa2', {
      method: 'POST',
      body: { spoken },
    }),
}

export type CommandCategory =
  | 'messaging'
  | 'media'
  | 'group'
  | 'contact'
  | 'utility'
  | 'query'

export interface CommandMeta {
  type: number
  name: string
  category: CommandCategory
  desc: string
  verified: 'verified' | 'partial' | 'ready'
  template: Record<string, unknown>
}

export const CATEGORY_LABELS: Record<CommandCategory, string> = {
  messaging: '消息收发',
  media: '媒体与微盘',
  group: '群聊管理',
  contact: '客户与联系人',
  utility: '办公与系统',
  query: '队列与查询',
}

export const WORKTOOL_COMMANDS: CommandMeta[] = [
  // Messaging
  {
    type: 203,
    name: '发送文本 / @消息',
    category: 'messaging',
    desc: '向外部群/内部群/单聊发送文本，支持真实 @ 选人弹窗提醒（atList）',
    verified: 'verified',
    template: {
      type: 203,
      titleList: ['1群'],
      atList: ['开心就好'],
      receivedContent: '你好，这是一条来自 DockBridge 控制台的测试消息',
    },
  },
  {
    type: 238,
    name: '批量连续文本发送',
    category: 'messaging',
    desc: '按顺序连续向目标群发送多条文本消息（receivedContent 为 JSON 数组字符串）',
    verified: 'verified',
    template: {
      type: 238,
      titleList: ['1群'],
      receivedContent: '["第一条批量消息", "第二条批量消息"]',
    },
  },
  {
    type: 226,
    name: '消息撤回',
    category: 'messaging',
    desc: '在目标会话中长按定位最近 2 分钟内发出的文本气泡并执行撤回',
    verified: 'verified',
    template: {
      type: 226,
      titleList: ['1群'],
      originalContent: '需要撤回的消息原文',
    },
  },

  // Media & WeDrive
  {
    type: 218,
    name: '推送图片 / 音视频 / 文件',
    category: 'media',
    desc: '下载网络 URL 或解码 imageBase64 写入系统相册/下载目录并发送，支持附言 extraText',
    verified: 'verified',
    template: {
      type: 218,
      titleList: ['1群'],
      fileType: 'image',
      fileUrl: 'https://picsum.photos/300/300',
      objectName: 'demo.jpg',
      extraText: '图片附言说明',
    },
  },
  {
    type: 208,
    name: '推送微盘图片',
    category: 'media',
    desc: '从企微微盘中选择指定图片并发送到目标会话',
    verified: 'ready',
    template: { type: 208, titleList: ['1群'], objectName: '产品海报.png' },
  },
  {
    type: 209,
    name: '推送微盘文件',
    category: 'media',
    desc: '从企微微盘中选择指定文档/PDF并发送到目标会话',
    verified: 'ready',
    template: { type: 209, titleList: ['1群'], objectName: '项目方案.pdf' },
  },

  // Group Management
  {
    type: 206,
    name: '创建外部群',
    category: 'group',
    desc: '通过「发起群聊」按精确昵称勾选成员建群，可选同时设置群名与群公告',
    verified: 'partial',
    template: {
      type: 206,
      selectList: ['葡萄农户-陈晨', '开心就好'],
      groupName: 'DockBridge测试群',
      groupAnnouncement: '欢迎加入测试群',
    },
  },
  {
    type: 207,
    name: '修改群信息',
    category: 'group',
    desc: '修改群聊名称、群备注、群公告，或拉人（selectList）/踢人（removeList）',
    verified: 'ready',
    template: {
      type: 207,
      groupName: 'DockBridge测试群',
      newGroupName: 'DockBridge测试群-已改名',
      newGroupAnnouncement: '最新群公告通知',
    },
  },
  {
    type: 239,
    name: '生成客户群永久群活码',
    category: 'group',
    desc: '进入企微客户群二维码页并截屏回传 Base64 PNG（需企微侧建群权限）',
    verified: 'partial',
    template: { type: 239, groupName: 'DockBridge测试群' },
  },
  {
    type: 243,
    name: '通过二维码 URL 加入群聊',
    category: 'group',
    desc: '下载群二维码图片至相册，调起企微「扫一扫 → 相册」自动加入群聊',
    verified: 'ready',
    template: { type: 243, fileUrl: 'https://example.com/group-qr.png' },
  },
  {
    type: 245,
    name: '修改我在外部群中的昵称',
    category: 'group',
    desc: '进入群设置修改机器人在该外部群中显示的专属昵称',
    verified: 'verified',
    template: { type: 245, groupName: '1群', objectName: '陈晨助手' },
  },
  {
    type: 219,
    name: '解散群聊',
    category: 'group',
    desc: '进入群设置页执行解散/退出群聊（高危操作，请仅用于测试群）',
    verified: 'ready',
    template: { type: 219, groupName: 'DockBridge测试群' },
  },

  // Contacts & CRM
  {
    type: 213,
    name: '添加 / 修改好友',
    category: 'contact',
    desc: '按手机号或昵称搜索添加客户，支持验证留言与备注（已剔除不推荐的 markExtra）',
    verified: 'ready',
    template: {
      type: 213,
      friend: { phone: '13800138000', markName: 'VIP客户', leavingMsg: '您好，我是企微助手' },
    },
  },
  {
    type: 220,
    name: '从外部群添加好友',
    category: 'contact',
    desc: '打开指定外部群成员列表，向目标群成员发送添加联系人邀请',
    verified: 'ready',
    template: { type: 220, groupName: '1群', friend: { name: '开心就好' } },
  },
  {
    type: 225,
    name: '修改群成员备注',
    category: 'contact',
    desc: '进入指定外部群成员资料页，更新其备注名称',
    verified: 'ready',
    template: { type: 225, groupName: '1群', friend: { name: '开心就好', markName: '测试备注' } },
  },
  {
    type: 234,
    name: '删除联系人',
    category: 'contact',
    desc: '搜索并删除指定联系人（高危操作，请谨慎执行）',
    verified: 'ready',
    template: { type: 234, friend: { name: '待删除测试号' } },
  },
  {
    type: 236,
    name: '删除单向微信客户',
    category: 'contact',
    desc: '检测聊天页是否存在被对方删除提示，仅在确认单向好友时执行删除',
    verified: 'ready',
    template: { type: 236, friend: { name: '待检测好友' } },
  },

  // Utilities
  {
    type: 221,
    name: '添加企微待办',
    category: 'utility',
    desc: '通过首页「待办」快捷入口创建一条新的企微待办事项',
    verified: 'verified',
    template: { type: 221, receivedContent: '今日下午 4 点跟进客户报价' },
  },
  {
    type: 223,
    name: '切换企业主体',
    category: 'utility',
    desc: '打开左上角企业侧边栏，切换到目标企业账号主体',
    verified: 'ready',
    template: { type: 223, objectName: '目标企业简称' },
  },
  {
    type: 235,
    name: '点击聊天推荐条',
    category: 'utility',
    desc: '在指定会话内查找并点击包含关键词的推荐条卡片',
    verified: 'ready',
    template: { type: 235, titleList: ['1群'], objectName: '快捷回复关键词' },
  },
  {
    type: 237,
    name: '清理企微存储空间',
    category: 'utility',
    desc: '进入企微「设置 → 通用 → 存储空间」清理本地缓存释放手机磁盘',
    verified: 'partial',
    template: { type: 237 },
  },

  // Queue & Async Queries
  {
    type: 500,
    name: '查询设备在线与能力列表',
    category: 'query',
    desc: '返回当前生效规则版本及设备端已注册的全部 28 个指令编号',
    verified: 'verified',
    template: { type: 500 },
  },
  {
    type: 513,
    name: '查询设备硬件资源',
    category: 'query',
    desc: '实时查询手机型号、Android 版本、电量百分比、JVM 内存与企微版本号',
    verified: 'verified',
    template: { type: 513 },
  },
  {
    type: 515,
    name: '获取群名与群备注',
    category: 'query',
    desc: '打开目标群聊并读取完整群标题（含人数）与外部群副标题备注',
    verified: 'verified',
    template: { type: 515, groupName: '1群' },
  },
  {
    type: 512,
    name: '查询群成员信息',
    category: 'query',
    desc: '进入群设置页提取纯净的群成员名单与人数并 JSON 回传落库',
    verified: 'verified',
    template: { type: 512, groupName: '1群' },
  },
  {
    type: 511,
    name: '查询会议信息',
    category: 'query',
    desc: '通过首页「会议」入口抓取近期会议列表并返回 JSON',
    verified: 'verified',
    template: { type: 511 },
  },
  {
    type: 304,
    name: '清空客户端指令队列',
    category: 'query',
    desc: '立即清空手机端所有尚未执行的排队指令',
    verified: 'verified',
    template: { type: 304 },
  },
  {
    type: 305,
    name: '取消指定排队指令',
    category: 'query',
    desc: '按 messageId 精确撤回手机队列中某一条待执行指令',
    verified: 'verified',
    template: { type: 305, originalContent: 'db_xxxxxxxx' },
  },
]

export const COMMAND_NAME_MAP: Record<number, string> = Object.fromEntries(
  WORKTOOL_COMMANDS.map((c) => [c.type, c.name]),
)

export const CALLBACK_TYPES: { type: number; label: string; desc: string }[] = [
  { type: 1, label: '指令执行结果回调', desc: '每次手机执行完下发指令（成功/失败/耗时/resultData）自动推送' },
  { type: 5, label: '机器人上线回调', desc: 'Android 设备 WebSocket 建连成功时触发通知' },
  { type: 6, label: '机器人离线回调', desc: 'Android 设备断线或网络中断时触发告警通知' },
  { type: 0, label: '群二维码结果回调', desc: 'type=239 生成客户群永久活码后异步推送 Base64' },
  { type: 7, label: '通用事件回调', desc: '其他企微客户端事件与扩展通知' },
]

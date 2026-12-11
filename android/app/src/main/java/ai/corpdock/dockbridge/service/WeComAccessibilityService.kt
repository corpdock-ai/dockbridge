package ai.corpdock.dockbridge.service

import android.accessibilityservice.AccessibilityService
import android.view.accessibility.AccessibilityEvent
import ai.corpdock.dockbridge.config.LogBus
import ai.corpdock.dockbridge.config.PrefsStore
import ai.corpdock.dockbridge.engine.TaskQueueEngine
import ai.corpdock.dockbridge.engine.WeComExecutor
import ai.corpdock.dockbridge.model.CommandAck
import ai.corpdock.dockbridge.model.RuleConfig
import ai.corpdock.dockbridge.net.GatewayClient
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

class WeComAccessibilityService : AccessibilityService() {

    companion object {
        @Volatile
        var instance: WeComAccessibilityService? = null
            private set
    }

    private lateinit var prefs: PrefsStore
    private lateinit var executor: WeComExecutor
    private lateinit var queueEngine: TaskQueueEngine
    private lateinit var gatewayClient: GatewayClient

    @Volatile
    private var ruleConfig: RuleConfig = RuleConfig()

    private val serviceScope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private var scanJob: Job? = null

    override fun onServiceConnected() {
        super.onServiceConnected()
        instance = this
        prefs = PrefsStore(applicationContext)
        ruleConfig = prefs.loadRuleConfig()
        LogBus.ruleVersion = ruleConfig.ruleVersion

        executor = WeComExecutor(
            service = this,
            ruleProvider = { ruleConfig },
            robotIdProvider = { prefs.robotId }
        )

        gatewayClient = GatewayClient(
            onRulesSynced = { cfg, raw ->
                ruleConfig = cfg
                prefs.saveRuleJson(raw)
            },
            onCommandsReceived = { reqId, items ->
                queueEngine.enqueue(reqId, items)
            },
            onClearQueueRequested = {
                queueEngine.clear()
            }
        )

        queueEngine = TaskQueueEngine(
            onExecute = { queued ->
                when (queued.item.type) {
                    304 -> true to "cleared=${queueEngine.clear()}"
                    305 -> true to "cancelled=${queueEngine.cancelByReqId(queued.item.originalContent)}"
                    else -> executor.executeCommand(queued.item)
                }
            },
            onAck = { reqId, ok, err, latency ->
                val raw = if (ok) err else ""
                val errMsg = if (ok) "" else err
                gatewayClient.sendAck(CommandAck(reqId, ok, errMsg, latency, raw))
            }
        )
        queueEngine.start()
        reconnectGateway()
        startHomeScanner()

        LogBus.append("DockBridge 无障碍服务已启动 (规则: ${ruleConfig.ruleVersion})")
    }

    fun reconnectGateway() {
        if (!::gatewayClient.isInitialized) return
        gatewayClient.connect(prefs.gatewayUrl, prefs.robotId, prefs.authToken)
    }

    fun clearQueue(): Int = if (::queueEngine.isInitialized) queueEngine.clear() else 0

    fun queueSize(): Int = if (::queueEngine.isInitialized) queueEngine.size() else 0

    private fun startHomeScanner() {
        scanJob?.cancel()
        scanJob = serviceScope.launch {
            var awayTicks = 0
            while (true) {
                delay(ruleConfig.polling.scanIntervalMs.coerceAtLeast(1000))
                if (queueEngine.isBusy) {
                    awayTicks = 0
                    continue
                }
                try {
                    val pkg = rootInActiveWindow?.packageName?.toString()
                    if (pkg != null && pkg != ruleConfig.targetPackage && pkg != applicationContext.packageName) {
                        awayTicks++
                        // Auto-recover WeCom to foreground if it accidentally backed out to launcher for ~6s
                        if (awayTicks >= 3) {
                            awayTicks = 0
                            LogBus.append("检测到掉出企微 ($pkg)，自动拉回企微消息首页")
                            executor.navigateBackToHome(ruleConfig)
                        }
                        continue
                    }
                    awayTicks = 0
                    if (executor.runGuards()) continue
                    val inbound = executor.scanHomeForAtMeAndRead()
                    if (inbound != null) {
                        LogBus.append("捕获新消息 [${inbound.roomName}] 图=${inbound.imagesBase64.size} 字=${inbound.spoken.take(24)}")
                        gatewayClient.sendInbound(inbound)
                    }
                } catch (e: Exception) {
                    LogBus.append("巡检异常: ${e.message}")
                }
            }
        }
    }

    override fun onAccessibilityEvent(event: AccessibilityEvent?) {
        // Primary loop is driven by deterministic single-threaded scanner + mutex task queue.
    }

    override fun onInterrupt() {
        LogBus.append("无障碍服务被系统中断")
    }

    override fun onDestroy() {
        super.onDestroy()
        scanJob?.cancel()
        serviceScope.cancel()
        if (::queueEngine.isInitialized) queueEngine.stop()
        if (::gatewayClient.isInitialized) gatewayClient.disconnect()
        instance = null
        LogBus.append("DockBridge 无障碍服务已停止")
    }
}

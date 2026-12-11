package ai.corpdock.dockbridge.net

import ai.corpdock.dockbridge.config.LogBus
import ai.corpdock.dockbridge.model.CommandAck
import ai.corpdock.dockbridge.model.Envelope
import ai.corpdock.dockbridge.model.InboundMessage
import ai.corpdock.dockbridge.model.RawCommandItem
import ai.corpdock.dockbridge.model.RuleConfig
import com.google.gson.Gson
import com.google.gson.reflect.TypeToken
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import java.net.URLEncoder
import java.util.concurrent.TimeUnit

class GatewayClient(
    private val onRulesSynced: (RuleConfig, String) -> Unit,
    private val onCommandsReceived: (reqId: String, items: List<RawCommandItem>) -> Unit,
    private val onClearQueueRequested: () -> Unit = {}
) {
    private val gson = Gson()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val client = OkHttpClient.Builder()
        .pingInterval(25, TimeUnit.SECONDS)
        .readTimeout(0, TimeUnit.MILLISECONDS)
        .build()

    private var webSocket: WebSocket? = null
    private var reconnectJob: Job? = null
    private var heartbeatJob: Job? = null
    private var currentBaseUrl: String = ""
    private var currentRobotId: String = ""
    private var currentToken: String = ""
    private var stopped = false

    fun connect(baseUrl: String, robotId: String, token: String) {
        stopped = false
        currentBaseUrl = baseUrl.trim()
        currentRobotId = robotId.trim()
        currentToken = token.trim()
        reconnectJob?.cancel()
        openSocket(attempt = 0)
    }

    private fun openSocket(attempt: Int) {
        if (stopped || currentBaseUrl.isBlank() || currentRobotId.isBlank()) return
        webSocket?.close(1000, "reconnect")

        val sep = if (currentBaseUrl.contains("?")) "&" else "?"
        val encId = URLEncoder.encode(currentRobotId, "UTF-8")
        val encTok = URLEncoder.encode(currentToken, "UTF-8")
        val fullUrl = "$currentBaseUrl${sep}robotId=$encId&token=$encTok"

        LogBus.connectionState = "连接中..."
        LogBus.append("正在连接网关: $currentBaseUrl (robotId=$currentRobotId)")

        val req = Request.Builder().url(fullUrl).build()
        webSocket = client.newWebSocket(req, object : WebSocketListener() {
            override fun onOpen(ws: WebSocket, response: Response) {
                LogBus.connectionState = "已在线 ($currentRobotId)"
                LogBus.append("WebSocket 长连接建立成功")
                startHeartbeat()
            }

            override fun onMessage(ws: WebSocket, text: String) {
                handleIncoming(text)
            }

            override fun onFailure(ws: WebSocket, t: Throwable, response: Response?) {
                LogBus.connectionState = "断线重连中"
                LogBus.append("WebSocket 异常: ${t.message}")
                scheduleReconnect(attempt + 1)
            }

            override fun onClosed(ws: WebSocket, code: Int, reason: String) {
                LogBus.connectionState = "已断开 ($code)"
                if (!stopped) {
                    scheduleReconnect(attempt + 1)
                }
            }
        })
    }

    private fun handleIncoming(text: String) {
        val env = runCatching { gson.fromJson(text, Envelope::class.java) }.getOrNull() ?: return
        when (env.cmd) {
            "sync_rules" -> {
                val raw = env.payload?.toString() ?: return
                val cfg = runCatching { gson.fromJson(raw, RuleConfig::class.java) }.getOrNull() ?: return
                LogBus.ruleVersion = cfg.ruleVersion
                LogBus.append("已热更新企微规则: ${cfg.ruleVersion}")
                onRulesSynced(cfg, raw)
            }
            "exec_command" -> {
                val type = object : TypeToken<List<RawCommandItem>>() {}.type
                val items: List<RawCommandItem> =
                    runCatching { gson.fromJson<List<RawCommandItem>>(env.payload, type) }.getOrNull()
                        ?: emptyList()
                if (items.isNotEmpty()) {
                    onCommandsReceived(env.reqId, items)
                }
            }
            "clear_queue" -> {
                LogBus.append("收到网关远程清空队列指令 (req=${env.reqId})")
                onClearQueueRequested()
            }
        }
    }

    fun sendInbound(msg: InboundMessage) {
        val env = Envelope(
            cmd = "inbound_message",
            reqId = msg.messageId,
            robotId = currentRobotId,
            payload = gson.toJsonTree(msg)
        )
        webSocket?.send(gson.toJson(env))
    }

    fun sendAck(ack: CommandAck) {
        val env = Envelope(
            cmd = "command_ack",
            reqId = ack.reqId,
            robotId = currentRobotId,
            payload = gson.toJsonTree(ack)
        )
        webSocket?.send(gson.toJson(env))
    }

    private fun startHeartbeat() {
        heartbeatJob?.cancel()
        heartbeatJob = scope.launch {
            while (!stopped) {
                delay(30_000)
                val ping = Envelope(cmd = "ping", reqId = "hb_${System.currentTimeMillis()}", robotId = currentRobotId)
                webSocket?.send(gson.toJson(ping))
            }
        }
    }

    private fun scheduleReconnect(nextAttempt: Int) {
        if (stopped) return
        heartbeatJob?.cancel()
        reconnectJob?.cancel()
        val backoffMs = (2000L * nextAttempt.coerceAtMost(15))
        reconnectJob = scope.launch {
            delay(backoffMs)
            openSocket(nextAttempt)
        }
    }

    fun disconnect() {
        stopped = true
        heartbeatJob?.cancel()
        reconnectJob?.cancel()
        webSocket?.close(1000, "shutdown")
        scope.cancel()
    }
}

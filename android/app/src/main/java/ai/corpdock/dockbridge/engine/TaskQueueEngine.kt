package ai.corpdock.dockbridge.engine

import ai.corpdock.dockbridge.config.LogBus
import ai.corpdock.dockbridge.model.RawCommandItem
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import java.util.concurrent.PriorityBlockingQueue
import java.util.concurrent.atomic.AtomicLong

data class QueuedCommand(
    val reqId: String,
    val item: RawCommandItem,
    val priority: Int,
    val seq: Long
) : Comparable<QueuedCommand> {
    override fun compareTo(other: QueuedCommand): Int {
        val p = this.priority.compareTo(other.priority)
        return if (p != 0) p else this.seq.compareTo(other.seq)
    }
}

/**
 * Single-consumer mutex task queue guaranteeing UI send commands and inbound scans never collide.
 */
class TaskQueueEngine(
    private val onExecute: suspend (QueuedCommand) -> Pair<Boolean, String>,
    private val onAck: (reqId: String, ok: Boolean, err: String, latencyMs: Long) -> Unit
) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val queue = PriorityBlockingQueue<QueuedCommand>()
    private val seqGen = AtomicLong(0)

    @Volatile
    var isBusy: Boolean = false
        private set

    fun start() {
        scope.launch {
            while (true) {
                val cmd = queue.poll()
                if (cmd == null) {
                    delay(150)
                    continue
                }
                isBusy = true
                val startMs = System.currentTimeMillis()
                try {
                    val (ok, err) = onExecute(cmd)
                    val latency = System.currentTimeMillis() - startMs
                    onAck(cmd.reqId, ok, err, latency)
                } catch (e: Exception) {
                    val latency = System.currentTimeMillis() - startMs
                    LogBus.append("指令执行异常 req=${cmd.reqId}: ${e.message}")
                    onAck(cmd.reqId, false, e.message ?: "unknown error", latency)
                } finally {
                    isBusy = false
                }
            }
        }
    }

    fun enqueue(reqId: String, items: List<RawCommandItem>) {
        items.forEach { item ->
            // WorkTool priority: up=true jumps to top, otherwise higher priority (0..10000) runs earlier
            val prio = if (item.priorityHigh) -1 else (10000 - item.priority.coerceIn(0, 10000))
            queue.offer(QueuedCommand(reqId, item, prio, seqGen.incrementAndGet()))
        }
        LogBus.append("入队 ${items.size} 条指令，当前队列待执行: ${queue.size}")
    }

    fun cancelByReqId(targetReqId: String): Int {
        var removed = 0
        val iter = queue.iterator()
        while (iter.hasNext()) {
            if (iter.next().reqId == targetReqId) {
                iter.remove()
                removed++
            }
        }
        LogBus.append("按 messageId 取消指令 [$targetReqId]: 移除 $removed 条")
        return removed
    }

    fun clear(): Int {
        val count = queue.size
        queue.clear()
        LogBus.append("已清空待执行指令队列 ($count 条)")
        return count
    }

    fun size(): Int = queue.size

    fun stop() {
        scope.cancel()
    }
}

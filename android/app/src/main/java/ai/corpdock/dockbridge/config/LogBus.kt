package ai.corpdock.dockbridge.config

import java.text.SimpleDateFormat
import java.util.ArrayDeque
import java.util.Date
import java.util.Locale

object LogBus {
    private val lines = ArrayDeque<String>(120)
    private val fmt = SimpleDateFormat("HH:mm:ss", Locale.US)

    @Volatile
    var connectionState: String = "未连接"

    @Volatile
    var ruleVersion: String = "builtin-default"

    @Volatile
    var onUpdate: (() -> Unit)? = null

    @Synchronized
    fun append(msg: String) {
        val entry = "[${fmt.format(Date())}] $msg"
        if (lines.size >= 100) {
            lines.removeFirst()
        }
        lines.addLast(entry)
        onUpdate?.invoke()
    }

    @Synchronized
    fun snapshot(): String = lines.joinToString("\n")
}

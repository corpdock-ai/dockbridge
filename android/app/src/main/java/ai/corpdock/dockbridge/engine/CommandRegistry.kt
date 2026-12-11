package ai.corpdock.dockbridge.engine

import ai.corpdock.dockbridge.model.RawCommandItem

typealias CommandHandler = suspend (RawCommandItem) -> Pair<Boolean, String>

/**
 * Extensible plugin registry for WorkTool-compatible command types (203 send_text, 204 send_image, etc.).
 */
class CommandRegistry {
    private val handlers = mutableMapOf<Int, CommandHandler>()

    fun register(type: Int, handler: CommandHandler) {
        handlers[type] = handler
    }

    suspend fun dispatch(item: RawCommandItem): Pair<Boolean, String> {
        val handler = handlers[item.type]
            ?: return false to "暂未注册指令 type=${item.type}（当前已启用: ${handlers.keys.sorted()}）"
        return handler(item)
    }

    fun supportedTypes(): List<Int> = handlers.keys.sorted()
}

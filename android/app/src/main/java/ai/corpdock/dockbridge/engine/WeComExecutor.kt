package ai.corpdock.dockbridge.engine

import android.accessibilityservice.AccessibilityService
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.os.Bundle
import android.view.accessibility.AccessibilityNodeInfo
import ai.corpdock.dockbridge.config.LogBus
import ai.corpdock.dockbridge.model.InboundMessage
import ai.corpdock.dockbridge.model.RawCommandItem
import ai.corpdock.dockbridge.model.RuleConfig
import kotlinx.coroutines.delay
import java.util.UUID
import kotlin.random.Random

/**
 * Rule-driven WeCom UI Accessibility executor (v0.0.2).
 * Integrates HumanGesture fallback, PopupGuard, MessageTracker anti-loop,
 * dual-strategy text input (SET_TEXT + Clipboard PASTE), and CommandRegistry.
 */
class WeComExecutor(
    private val service: AccessibilityService,
    private val ruleProvider: () -> RuleConfig,
    private val robotIdProvider: () -> String
) {
    private val tracker = MessageTracker()
    val registry = CommandRegistry()

    init {
        registry.register(203) { item -> sendTextCommand(item) }
        registry.register(500) { _ ->
            val rule = ruleProvider()
            true to "online; rule=${rule.ruleVersion}; supported=${registry.supportedTypes()}"
        }
    }

    suspend fun runGuards(): Boolean = PopupGuard.handleBlockingScreens(service, ruleProvider())

    suspend fun scanHomeForAtMeAndRead(): InboundMessage? {
        val rule = ruleProvider()
        val root = service.rootInActiveWindow ?: return null
        if (root.packageName?.toString() != rule.targetPackage) return null

        var hitNode: AccessibilityNodeInfo? = null
        for (kw in rule.guards.atMeKeywords) {
            val found = root.findAccessibilityNodeInfosByText(kw)
            if (!found.isNullOrEmpty()) {
                hitNode = found.first()
                break
            }
        }
        if (hitNode == null) return null

        val rowTexts = collectTexts(hitNode.parent ?: hitNode)
        val guessedRoom = rowTexts.firstOrNull { t ->
            rule.guards.atMeKeywords.none { kw -> t.contains(kw) } && t.length in 1..40
        } ?: "未知群聊"

        if (!HumanGesture.tapNodeOrBounds(service, hitNode)) return null
        delay(rule.polling.postClickDelayMs)

        val chatRoot = service.rootInActiveWindow ?: return null
        val allTexts = collectTexts(chatRoot)
            .filter { it.isNotBlank() && it != rule.selectors.homeTabMessageText }
        val roomTitle = readRoomTitle(chatRoot, rule) ?: guessedRoom
        val spoken = allTexts.lastOrNull() ?: ""

        if (!tracker.shouldReportInbound(roomTitle, spoken)) {
            navigateBackToHome(rule)
            return null
        }

        val imageNodes = findNodesByClass(chatRoot, rule.selectors.imageNodeClasses)
            .filter { node ->
                val rect = android.graphics.Rect()
                node.getBoundsInScreen(rect)
                rect.width() >= 140 && rect.height() >= 140
            }

        val imagesBase64 = mutableListOf<String>()
        if (imageNodes.isNotEmpty() && rule.polling.maxImagesPerTurn > 0) {
            val shot = ScreenCaptureHelper.captureBase64Png(service)
            if (shot != null) {
                imagesBase64.add(shot)
            }
        }

        val contextLines = allTexts.takeLast(12)
        navigateBackToHome(rule)

        return InboundMessage(
            messageId = "dbm_" + UUID.randomUUID().toString().replace("-", "").take(16),
            robotId = robotIdProvider(),
            roomName = roomTitle,
            roomType = 1,
            senderName = "",
            atMe = true,
            textType = if (imagesBase64.isNotEmpty()) 3 else 1,
            spoken = spoken,
            contextMessages = contextLines,
            imagesBase64 = imagesBase64,
            timestampMs = System.currentTimeMillis()
        )
    }

    suspend fun executeCommand(item: RawCommandItem): Pair<Boolean, String> {
        val (ok, err) = registry.dispatch(item)
        if (!ok) {
            // Auto-recover to home tab so a single failed command never blocks subsequent ones
            navigateBackToHome(ruleProvider())
        }
        return ok to err
    }

    private suspend fun sendTextCommand(item: RawCommandItem): Pair<Boolean, String> {
        val rule = ruleProvider()
        if (item.titleList.isEmpty() || item.receivedContent.isBlank()) {
            return false to "titleList 或 receivedContent 为空"
        }

        val minDelay = rule.polling.randomReplyDelayMinMs.coerceAtLeast(300)
        val maxDelay = rule.polling.randomReplyDelayMaxMs.coerceAtLeast(minDelay + 100)
        delay(Random.nextLong(minDelay, maxDelay))

        for (targetTitle in item.titleList) {
            ensureWeComForeground(rule)
            if (!openRoomDirectOrSearch(targetTitle, rule)) {
                return false to "未能打开目标会话: $targetTitle"
            }
            delay(rule.polling.postClickDelayMs)

            val chatRoot = service.rootInActiveWindow
                ?: return false to "打开会话后无法获取窗口根节点"
            val inputNode = findFirstByClass(chatRoot, rule.selectors.chatInputClass)
                ?: return false to "未找到聊天输入框 (${rule.selectors.chatInputClass})"

            val finalText = buildString {
                if (item.atList.isNotEmpty()) {
                    item.atList.forEach { name ->
                        append("@").append(name).append(" ")
                    }
                }
                append(item.receivedContent)
            }

            if (!inputTextWithFallback(inputNode, finalText)) {
                return false to "向输入框写入文本失败（SET_TEXT 与剪贴板粘贴均失败）"
            }
            delay(320)

            val refreshedRoot = service.rootInActiveWindow ?: chatRoot
            val sendBtn = findFirstByTexts(refreshedRoot, rule.selectors.sendButtonTexts)
                ?: return false to "未找到发送按钮 (${rule.selectors.sendButtonTexts})"
            HumanGesture.tapNodeOrBounds(service, sendBtn)
            delay(400)

            tracker.recordSelfSent(targetTitle, finalText)
            LogBus.append("已发送消息至 [$targetTitle] (${finalText.length} 字)")
            navigateBackToHome(rule)
        }
        return true to ""
    }

    private fun inputTextWithFallback(inputNode: AccessibilityNodeInfo, text: String): Boolean {
        inputNode.performAction(AccessibilityNodeInfo.ACTION_FOCUS)
        val args = Bundle().apply {
            putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, text)
        }
        if (inputNode.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, args)) {
            return true
        }
        // Fallback: ClipboardManager + ACTION_PASTE for WeCom versions blocking ACTION_SET_TEXT
        val cm = service.getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager ?: return false
        cm.setPrimaryClip(ClipData.newPlainText("dockbridge", text))
        return inputNode.performAction(AccessibilityNodeInfo.ACTION_PASTE)
    }

    private suspend fun ensureWeComForeground(rule: RuleConfig) {
        val pkg = service.rootInActiveWindow?.packageName?.toString()
        if (pkg == rule.targetPackage) return
        val intent = service.packageManager.getLaunchIntentForPackage(rule.targetPackage)
        if (intent != null) {
            intent.addFlags(android.content.Intent.FLAG_ACTIVITY_NEW_TASK)
            service.startActivity(intent)
            delay(1500)
        }
    }

    private suspend fun openRoomDirectOrSearch(targetTitle: String, rule: RuleConfig): Boolean {
        val root = service.rootInActiveWindow
        if (root != null) {
            // Fast path: if already inside target chat, return true immediately
            val currentTitle = readRoomTitle(root, rule)
            if (currentTitle != null && (currentTitle == targetTitle || currentTitle.startsWith("$targetTitle("))) {
                return true
            }
            // Fast path: if target room is directly visible on home chat list, tap it directly
            val directHit = root.findAccessibilityNodeInfosByText(targetTitle)
                ?.firstOrNull { node ->
                    val t = node.text?.toString()?.trim()
                    t == targetTitle && node.className?.toString() != rule.selectors.searchInputClass
                }
            if (directHit != null && HumanGesture.tapNodeOrBounds(service, directHit)) {
                delay(rule.polling.postClickDelayMs)
                return true
            }
        }
        return openRoomBySearch(targetTitle, rule)
    }

    private suspend fun openRoomBySearch(targetTitle: String, rule: RuleConfig): Boolean {
        val root = service.rootInActiveWindow ?: return false
        val searchEntry = findFirstByContentDesc(root, rule.selectors.searchEntryDesc)
            ?: findFirstByTexts(root, rule.selectors.searchEntryDesc)
            ?: return false
        HumanGesture.tapNodeOrBounds(service, searchEntry)
        delay(rule.polling.postClickDelayMs)

        val searchRoot = service.rootInActiveWindow ?: return false
        val edit = findFirstByIds(searchRoot, rule.selectors.searchInputIds)
            ?: findFirstByClass(searchRoot, rule.selectors.searchInputClass)
            ?: findFirstByClass(searchRoot, "android.widget.SearchView")
            ?: return false
        if (!inputTextWithFallback(edit, targetTitle)) return false
        delay(900)

        val resultRoot = service.rootInActiveWindow ?: return false
        val matches = resultRoot.findAccessibilityNodeInfosByText(targetTitle)
        val targetNode = matches.firstOrNull { node ->
            val cls = node.className?.toString() ?: ""
            cls != rule.selectors.searchInputClass && cls != "android.widget.SearchView"
        } ?: return false
        return HumanGesture.tapNodeOrBounds(service, targetNode)
    }

    private fun findFirstByIds(root: AccessibilityNodeInfo, ids: List<String>): AccessibilityNodeInfo? {
        for (id in ids) {
            val list = root.findAccessibilityNodeInfosByViewId(id)
            if (!list.isNullOrEmpty()) return list.first()
        }
        return null
    }

    private suspend fun navigateBackToHome(rule: RuleConfig) {
        repeat(3) {
            val root = service.rootInActiveWindow ?: return
            val hasHomeTab = root.findAccessibilityNodeInfosByText(rule.selectors.homeTabMessageText)
                ?.any { it.text?.toString()?.trim() == rule.selectors.homeTabMessageText } == true
            if (hasHomeTab) return
            val backBtn = findFirstByContentDesc(root, rule.selectors.backButtonDescs)
            if (backBtn != null) {
                HumanGesture.tapNodeOrBounds(service, backBtn)
            } else {
                service.performGlobalAction(AccessibilityService.GLOBAL_ACTION_BACK)
            }
            delay(350)
        }
    }

    private fun readRoomTitle(root: AccessibilityNodeInfo, rule: RuleConfig): String? {
        for (id in rule.selectors.roomTitleIds) {
            val nodes = root.findAccessibilityNodeInfosByViewId(id)
            val txt = nodes.firstOrNull()?.text?.toString()?.trim()
            if (!txt.isNullOrEmpty()) return txt
        }
        return null
    }

    private fun findFirstByClass(root: AccessibilityNodeInfo, className: String): AccessibilityNodeInfo? {
        if (root.className?.toString() == className) return root
        for (i in 0 until root.childCount) {
            val child = root.getChild(i) ?: continue
            val hit = findFirstByClass(child, className)
            if (hit != null) return hit
        }
        return null
    }

    private fun findNodesByClass(root: AccessibilityNodeInfo, classes: List<String>): List<AccessibilityNodeInfo> {
        val result = mutableListOf<AccessibilityNodeInfo>()
        fun walk(node: AccessibilityNodeInfo) {
            if (node.className?.toString() in classes) {
                result.add(node)
            }
            for (i in 0 until node.childCount) {
                node.getChild(i)?.let { walk(it) }
            }
        }
        walk(root)
        return result
    }

    private fun findFirstByTexts(root: AccessibilityNodeInfo, texts: List<String>): AccessibilityNodeInfo? {
        for (t in texts) {
            val list = root.findAccessibilityNodeInfosByText(t)
            val exact = list.firstOrNull { it.text?.toString()?.trim() == t }
            if (exact != null) return exact
        }
        return null
    }

    private fun findFirstByContentDesc(root: AccessibilityNodeInfo, descs: List<String>): AccessibilityNodeInfo? {
        val desc = root.contentDescription?.toString()?.trim()
        if (desc != null && descs.any { desc.contains(it, ignoreCase = true) }) {
            return root
        }
        for (i in 0 until root.childCount) {
            val child = root.getChild(i) ?: continue
            val hit = findFirstByContentDesc(child, descs)
            if (hit != null) return hit
        }
        return null
    }

    private fun collectTexts(root: AccessibilityNodeInfo): List<String> {
        val out = mutableListOf<String>()
        fun walk(node: AccessibilityNodeInfo) {
            val cls = node.className?.toString() ?: ""
            // Skip chat/search EditText placeholders like "发消息或按住..."
            if (cls == "android.widget.EditText" || cls == "android.widget.SearchView") {
                return
            }
            val txt = node.text?.toString()?.trim()
            if (!txt.isNullOrEmpty() && !txt.startsWith("发消息或按住")) {
                out.add(txt)
            }
            for (i in 0 until node.childCount) {
                node.getChild(i)?.let { walk(it) }
            }
        }
        walk(root)
        return out
    }
}

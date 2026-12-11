package ai.corpdock.dockbridge.engine

import android.accessibilityservice.AccessibilityService
import ai.corpdock.dockbridge.config.LogBus
import ai.corpdock.dockbridge.model.RuleConfig

/**
 * Guards unattended 24x7 execution by dismissing incoming voice/video calls and update/permission popups.
 */
object PopupGuard {

    suspend fun handleBlockingScreens(
        service: AccessibilityService,
        rule: RuleConfig
    ): Boolean {
        val root = service.rootInActiveWindow ?: return false

        if (rule.guards.autoRejectCall) {
            for (kw in rule.guards.rejectCallTexts) {
                val target = root.findAccessibilityNodeInfosByText(kw)
                    ?.firstOrNull { it.text?.toString()?.trim() == kw }
                if (target != null && HumanGesture.tapNodeOrBounds(service, target)) {
                    LogBus.append("守卫：自动挂断语音/视频通话 ($kw)")
                    return true
                }
            }
        }

        for (kw in rule.guards.popupDismissTexts) {
            val target = root.findAccessibilityNodeInfosByText(kw)
                ?.firstOrNull { it.text?.toString()?.trim() == kw }
            if (target != null && HumanGesture.tapNodeOrBounds(service, target)) {
                LogBus.append("守卫：自动关闭干扰弹窗 ($kw)")
                return true
            }
        }
        return false
    }
}

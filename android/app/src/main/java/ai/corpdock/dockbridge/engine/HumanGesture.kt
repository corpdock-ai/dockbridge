package ai.corpdock.dockbridge.engine

import android.accessibilityservice.AccessibilityService
import android.accessibilityservice.GestureDescription
import android.graphics.Path
import android.graphics.Rect
import android.view.accessibility.AccessibilityNodeInfo
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlin.coroutines.resume
import kotlin.random.Random

/**
 * Human-like gesture helpers (jittered tap & quadratic Bezier swipe) used as fallback
 * when WeCom renders non-clickable wrapper nodes.
 */
object HumanGesture {

    suspend fun tapNodeOrBounds(
        service: AccessibilityService,
        node: AccessibilityNodeInfo
    ): Boolean {
        var cur: AccessibilityNodeInfo? = node
        var depth = 0
        while (cur != null && depth < 6) {
            if (cur.isClickable) {
                if (cur.performAction(AccessibilityNodeInfo.ACTION_CLICK)) {
                    return true
                }
            }
            cur = cur.parent
            depth++
        }
        val rect = Rect()
        node.getBoundsInScreen(rect)
        if (rect.width() <= 0 || rect.height() <= 0) return false
        return tapPoint(service, rect.exactCenterX(), rect.exactCenterY())
    }

    suspend fun tapPoint(
        service: AccessibilityService,
        x: Float,
        y: Float,
        jitterPx: Float = 6f
    ): Boolean = suspendCancellableCoroutine { cont ->
        val tx = (x + Random.nextFloat() * jitterPx * 2f - jitterPx).coerceAtLeast(1f)
        val ty = (y + Random.nextFloat() * jitterPx * 2f - jitterPx).coerceAtLeast(1f)
        val path = Path().apply { moveTo(tx, ty) }
        val duration = Random.nextLong(55L, 115L)
        val gesture = GestureDescription.Builder()
            .addStroke(GestureDescription.StrokeDescription(path, 0L, duration))
            .build()

        val dispatched = service.dispatchGesture(
            gesture,
            object : AccessibilityService.GestureResultCallback() {
                override fun onCompleted(gestureDescription: GestureDescription?) {
                    if (cont.isActive) cont.resume(true)
                }

                override fun onCancelled(gestureDescription: GestureDescription?) {
                    if (cont.isActive) cont.resume(false)
                }
            },
            null
        )
        if (!dispatched && cont.isActive) {
            cont.resume(false)
        }
    }

    suspend fun swipeHuman(
        service: AccessibilityService,
        startX: Float,
        startY: Float,
        endX: Float,
        endY: Float
    ): Boolean = suspendCancellableCoroutine { cont ->
        val ctrlX = (startX + endX) / 2f + Random.nextFloat() * 60f - 30f
        val ctrlY = (startY + endY) / 2f + Random.nextFloat() * 60f - 30f
        val path = Path().apply {
            moveTo(startX, startY)
            quadTo(ctrlX, ctrlY, endX, endY)
        }
        val duration = Random.nextLong(280L, 520L)
        val gesture = GestureDescription.Builder()
            .addStroke(GestureDescription.StrokeDescription(path, 0L, duration))
            .build()

        val dispatched = service.dispatchGesture(
            gesture,
            object : AccessibilityService.GestureResultCallback() {
                override fun onCompleted(gestureDescription: GestureDescription?) {
                    if (cont.isActive) cont.resume(true)
                }

                override fun onCancelled(gestureDescription: GestureDescription?) {
                    if (cont.isActive) cont.resume(false)
                }
            },
            null
        )
        if (!dispatched && cont.isActive) {
            cont.resume(false)
        }
    }
}

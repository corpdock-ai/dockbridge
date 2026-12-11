package ai.corpdock.dockbridge.engine

import android.accessibilityservice.AccessibilityService
import android.graphics.Bitmap
import android.os.Build
import android.util.Base64
import android.view.Display
import kotlinx.coroutines.suspendCancellableCoroutine
import java.io.ByteArrayOutputStream
import java.util.concurrent.Executors
import kotlin.coroutines.resume

/**
 * On-demand silent screenshot capture using Android 11+ AccessibilityService.takeScreenshot().
 * Only invoked when an external group turn actually contains image bubbles.
 */
object ScreenCaptureHelper {
    private val captureExecutor = Executors.newSingleThreadExecutor()

    suspend fun captureBase64Png(
        service: AccessibilityService,
        maxWidth: Int = 1080
    ): String? {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.R) {
            return null
        }
        return suspendCancellableCoroutine { cont ->
            service.takeScreenshot(
                Display.DEFAULT_DISPLAY,
                captureExecutor,
                object : AccessibilityService.TakeScreenshotCallback {
                    override fun onSuccess(screenshot: AccessibilityService.ScreenshotResult) {
                        val hwBuffer = screenshot.hardwareBuffer
                        val colorSpace = screenshot.colorSpace
                        val wrapped = Bitmap.wrapHardwareBuffer(hwBuffer, colorSpace)
                        hwBuffer.close()
                        if (wrapped == null) {
                            if (cont.isActive) cont.resume(null)
                            return
                        }
                        val swBitmap = wrapped.copy(Bitmap.Config.ARGB_8888, false)
                        wrapped.recycle()
                        val scaled = if (swBitmap.width > maxWidth) {
                            val ratio = maxWidth.toFloat() / swBitmap.width.toFloat()
                            val targetH = (swBitmap.height * ratio).toInt().coerceAtLeast(1)
                            Bitmap.createScaledBitmap(swBitmap, maxWidth, targetH, true).also {
                                swBitmap.recycle()
                            }
                        } else {
                            swBitmap
                        }
                        val out = ByteArrayOutputStream()
                        scaled.compress(Bitmap.CompressFormat.PNG, 88, out)
                        scaled.recycle()
                        val encoded = Base64.encodeToString(out.toByteArray(), Base64.NO_WRAP)
                        if (cont.isActive) cont.resume(encoded)
                    }

                    override fun onFailure(errorCode: Int) {
                        if (cont.isActive) cont.resume(null)
                    }
                }
            )
        }
    }
}

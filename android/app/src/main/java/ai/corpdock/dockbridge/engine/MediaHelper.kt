package ai.corpdock.dockbridge.engine

import android.content.ContentValues
import android.content.Context
import android.os.Environment
import android.provider.MediaStore
import android.util.Base64
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.OkHttpClient
import okhttp3.Request
import java.util.Locale
import java.util.concurrent.TimeUnit

data class MediaSaveResult(
    val ok: Boolean,
    val fileName: String = "",
    val isAlbumMedia: Boolean = true,
    val error: String = ""
)

/**
 * Downloads remote WorkTool fileUrl (or decodes imageBase64) into Android 11+ scoped MediaStore
 * so WeCom's native Album / File picker immediately displays the newest item at the top.
 */
object MediaHelper {

    private val client = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(30, TimeUnit.SECONDS)
        .followRedirects(true)
        .build()

    suspend fun saveRemoteOrBase64(
        context: Context,
        fileUrl: String,
        imageBase64: String,
        fileType: String,
        objectName: String
    ): MediaSaveResult = withContext(Dispatchers.IO) {
        try {
            val bytes: ByteArray
            val guessedMime: String
            if (imageBase64.isNotBlank()) {
                val pure = imageBase64.substringAfter("base64,", imageBase64).trim()
                bytes = Base64.decode(pure, Base64.DEFAULT)
                guessedMime = "image/png"
            } else if (fileUrl.isNotBlank()) {
                val req = Request.Builder().url(fileUrl.trim()).get().build()
                client.newCall(req).execute().use { resp ->
                    if (!resp.isSuccessful) {
                        return@withContext MediaSaveResult(false, error = "下载文件失败 HTTP ${resp.code}")
                    }
                    bytes = resp.body?.bytes()
                        ?: return@withContext MediaSaveResult(false, error = "下载响应体为空")
                    guessedMime = resp.header("Content-Type")?.substringBefore(";")?.trim()
                        ?: guessMimeFromName(objectName.ifBlank { fileUrl }, fileType)
                }
            } else {
                return@withContext MediaSaveResult(false, error = "fileUrl 与 imageBase64 均为空")
            }

            if (bytes.isEmpty()) {
                return@withContext MediaSaveResult(false, error = "文件内容为空")
            }

            val lowerType = fileType.lowercase(Locale.ROOT)
            val isImage = lowerType == "image" || guessedMime.startsWith("image/")
            val isVideo = lowerType == "video" || guessedMime.startsWith("video/")
            val ext = when {
                isImage && guessedMime.contains("png") -> "png"
                isImage -> "jpg"
                isVideo -> "mp4"
                else -> objectName.substringAfterLast('.', "bin").take(8)
            }
            val safeName = objectName.trim().ifBlank { "dockbridge_${System.currentTimeMillis()}.$ext" }
                .let { if (it.contains('.')) it else "$it.$ext" }

            val resolver = context.contentResolver
            val (collection, relDir) = when {
                isImage -> MediaStore.Images.Media.EXTERNAL_CONTENT_URI to "${Environment.DIRECTORY_PICTURES}/DockBridge"
                isVideo -> MediaStore.Video.Media.EXTERNAL_CONTENT_URI to "${Environment.DIRECTORY_MOVIES}/DockBridge"
                else -> MediaStore.Downloads.EXTERNAL_CONTENT_URI to "${Environment.DIRECTORY_DOWNLOADS}/DockBridge"
            }

            val values = ContentValues().apply {
                put(MediaStore.MediaColumns.DISPLAY_NAME, safeName)
                put(MediaStore.MediaColumns.MIME_TYPE, guessedMime)
                put(MediaStore.MediaColumns.RELATIVE_PATH, relDir)
                put(MediaStore.MediaColumns.IS_PENDING, 1)
            }
            val uri = resolver.insert(collection, values)
                ?: return@withContext MediaSaveResult(false, error = "写入 MediaStore 失败")

            resolver.openOutputStream(uri)?.use { out ->
                out.write(bytes)
                out.flush()
            } ?: return@withContext MediaSaveResult(false, error = "无法打开 MediaStore 输出流")

            values.clear()
            values.put(MediaStore.MediaColumns.IS_PENDING, 0)
            resolver.update(uri, values, null, null)

            MediaSaveResult(
                ok = true,
                fileName = safeName,
                isAlbumMedia = isImage || isVideo
            )
        } catch (e: Exception) {
            MediaSaveResult(false, error = "媒体保存异常: ${e.message}")
        }
    }

    private fun guessMimeFromName(name: String, fileType: String): String {
        val lower = name.lowercase(Locale.ROOT)
        return when {
            fileType.equals("image", true) || lower.endsWith(".png") -> "image/png"
            lower.endsWith(".jpg") || lower.endsWith(".jpeg") -> "image/jpeg"
            lower.endsWith(".webp") -> "image/webp"
            fileType.equals("video", true) || lower.endsWith(".mp4") -> "video/mp4"
            fileType.equals("audio", true) || lower.endsWith(".mp3") -> "audio/mpeg"
            lower.endsWith(".pdf") -> "application/pdf"
            else -> "application/octet-stream"
        }
    }
}

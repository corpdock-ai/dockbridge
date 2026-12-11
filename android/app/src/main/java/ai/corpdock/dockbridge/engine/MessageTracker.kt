package ai.corpdock.dockbridge.engine

import java.security.MessageDigest
import java.util.concurrent.ConcurrentHashMap

/**
 * Tracks recent inbound & outbound message fingerprints per room to prevent duplicate uploads
 * and infinite self-reply loops.
 */
class MessageTracker(private val ttlMs: Long = 10 * 60 * 1000L) {
    private val seenFingerprints = ConcurrentHashMap<String, Long>()

    fun recordSelfSent(roomName: String, content: String) {
        val fp = fingerprint(roomName, content)
        seenFingerprints[fp] = System.currentTimeMillis() + ttlMs
        pruneIfNeeded()
    }

    fun shouldReportInbound(roomName: String, spoken: String): Boolean {
        if (spoken.isBlank()) return false
        val now = System.currentTimeMillis()
        val fp = fingerprint(roomName, spoken)
        val exp = seenFingerprints[fp]
        if (exp != null && now < exp) {
            return false
        }
        seenFingerprints[fp] = now + ttlMs
        pruneIfNeeded()
        return true
    }

    private fun pruneIfNeeded() {
        if (seenFingerprints.size < 512) return
        val now = System.currentTimeMillis()
        seenFingerprints.entries.removeIf { it.value < now }
    }

    private fun fingerprint(roomName: String, content: String): String {
        val normalized = "${roomName.trim()}|${content.trim()}"
        val bytes = MessageDigest.getInstance("SHA-256").digest(normalized.toByteArray())
        return bytes.take(12).joinToString("") { "%02x".format(it) }
    }
}

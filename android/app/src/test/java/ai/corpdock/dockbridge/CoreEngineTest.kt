package ai.corpdock.dockbridge

import ai.corpdock.dockbridge.engine.CommandRegistry
import ai.corpdock.dockbridge.engine.MessageTracker
import ai.corpdock.dockbridge.model.Envelope
import ai.corpdock.dockbridge.model.RawCommandItem
import ai.corpdock.dockbridge.model.RuleConfig
import com.google.gson.Gson
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class CoreEngineTest {

    @Test
    fun messageTrackerPreventsSelfReplyAndDuplicateLoops() {
        val tracker = MessageTracker(ttlMs = 60_000L)
        tracker.recordSelfSent("华理内部工作群", "照片已核对无误")
        assertFalse(tracker.shouldReportInbound("华理内部工作群", "照片已核对无误"))
        assertTrue(tracker.shouldReportInbound("华理内部工作群", "@陈晨助手 再查一下"))
        assertFalse(tracker.shouldReportInbound("华理内部工作群", "@陈晨助手 再查一下"))
    }

    @Test
    fun commandRegistryDispatchesRegisteredAndRejectsUnknown() = runTest {
        val reg = CommandRegistry()
        reg.register(203) { item -> true to "sent:${item.receivedContent}" }
        val (ok, msg) = reg.dispatch(RawCommandItem(type = 203, titleList = listOf("群A"), receivedContent = "hi"))
        assertTrue(ok)
        assertEquals("sent:hi", msg)

        val (badOk, _) = reg.dispatch(RawCommandItem(type = 999))
        assertFalse(badOk)
    }

    @Test
    fun protocolJsonMatchesGoGatewayContract() {
        val gson = Gson()
        val raw = """{"cmd":"sync_rules","req_id":"r1","robot_id":"android-11","payload":{"schema_version":1,"rule_version":"2026-test"}}"""
        val env = gson.fromJson(raw, Envelope::class.java)
        assertEquals("sync_rules", env.cmd)
        val cfg = gson.fromJson(env.payload, RuleConfig::class.java)
        assertEquals("2026-test", cfg.ruleVersion)

        val cmdJson = """{"type":213,"groupName":"1群","selectList":["张三"],"friend":{"phone":"13800138000","markName":"VIP"},"up":true,"priority":500}"""
        val item = gson.fromJson(cmdJson, RawCommandItem::class.java)
        assertEquals(213, item.type)
        assertEquals("13800138000", item.friend?.phone)
        assertEquals("VIP", item.friend?.markName)
        assertTrue(item.priorityHigh)
        assertEquals(500, item.priority)
    }
}

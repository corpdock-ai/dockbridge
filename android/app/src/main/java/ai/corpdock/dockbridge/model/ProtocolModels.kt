package ai.corpdock.dockbridge.model

import com.google.gson.JsonElement
import com.google.gson.annotations.SerializedName

data class Envelope(
    @SerializedName("cmd") val cmd: String,
    @SerializedName("req_id") val reqId: String = "",
    @SerializedName("robot_id") val robotId: String = "",
    @SerializedName("payload") val payload: JsonElement? = null
)

data class InboundMessage(
    @SerializedName("message_id") val messageId: String,
    @SerializedName("robot_id") val robotId: String,
    @SerializedName("room_name") val roomName: String,
    @SerializedName("room_type") val roomType: Int = 1,
    @SerializedName("sender_name") val senderName: String = "",
    @SerializedName("at_me") val atMe: Boolean = false,
    @SerializedName("text_type") val textType: Int = 1,
    @SerializedName("spoken") val spoken: String = "",
    @SerializedName("context_messages") val contextMessages: List<String> = emptyList(),
    @SerializedName("images_base64") val imagesBase64: List<String> = emptyList(),
    @SerializedName("timestamp_ms") val timestampMs: Long = System.currentTimeMillis()
)

data class FriendInfo(
    @SerializedName("phone") val phone: String = "",
    @SerializedName("name") val name: String = "",
    @SerializedName("markName") val markName: String = "",
    @SerializedName("tagList") val tagList: List<String> = emptyList(),
    @SerializedName("leavingMsg") val leavingMsg: String = ""
)

data class RawCommandItem(
    @SerializedName("type") val type: Int = 203,
    @SerializedName("titleList") val titleList: List<String> = emptyList(),
    @SerializedName("receivedContent") val receivedContent: String = "",
    @SerializedName("atList") val atList: List<String> = emptyList(),
    @SerializedName("groupName") val groupName: String = "",
    @SerializedName("newGroupName") val newGroupName: String = "",
    @SerializedName("groupRemark") val groupRemark: String = "",
    @SerializedName("groupTemplate") val groupTemplate: String = "",
    @SerializedName("groupAnnouncement") val groupAnnouncement: String = "",
    @SerializedName("newGroupAnnouncement") val newGroupAnnouncement: String = "",
    @SerializedName("selectList") val selectList: List<String> = emptyList(),
    @SerializedName("removeList") val removeList: List<String> = emptyList(),
    @SerializedName("nameList") val nameList: List<String> = emptyList(),
    @SerializedName("showMessageHistory") val showMessageHistory: Boolean = false,
    @SerializedName("objectName") val objectName: String = "",
    @SerializedName("originalContent") val originalContent: String = "",
    @SerializedName("fileUrl") val fileUrl: String = "",
    @SerializedName("fileType") val fileType: String = "",
    @SerializedName("imageBase64") val imageBase64: String = "",
    @SerializedName("extraText") val extraText: String = "",
    @SerializedName("textType") val textType: Int = 0,
    @SerializedName("friend") val friend: FriendInfo? = null,
    @SerializedName("up") val priorityHigh: Boolean = false,
    @SerializedName("priority") val priority: Int = 0
)

data class CommandAck(
    @SerializedName("req_id") val reqId: String,
    @SerializedName("success") val success: Boolean,
    @SerializedName("error_msg") val errorMsg: String = "",
    @SerializedName("latency_ms") val latencyMs: Long = 0,
    @SerializedName("raw_msg") val rawMsg: String = ""
)

data class RuleConfig(
    @SerializedName("schema_version") val schemaVersion: Int = 1,
    @SerializedName("rule_version") val ruleVersion: String = "builtin-default",
    @SerializedName("target_package") val targetPackage: String = "com.tencent.wework",
    @SerializedName("polling") val polling: PollingConfig = PollingConfig(),
    @SerializedName("guards") val guards: GuardsConfig = GuardsConfig(),
    @SerializedName("selectors") val selectors: SelectorConfig = SelectorConfig()
)

data class PollingConfig(
    @SerializedName("scan_interval_ms") val scanIntervalMs: Long = 2000L,
    @SerializedName("post_click_delay_ms") val postClickDelayMs: Long = 600L,
    @SerializedName("random_reply_delay_min_ms") val randomReplyDelayMinMs: Long = 1500L,
    @SerializedName("random_reply_delay_max_ms") val randomReplyDelayMaxMs: Long = 3500L,
    @SerializedName("max_images_per_turn") val maxImagesPerTurn: Int = 2
)

data class GuardsConfig(
    @SerializedName("auto_reject_call") val autoRejectCall: Boolean = true,
    @SerializedName("reject_call_texts") val rejectCallTexts: List<String> = listOf("挂断", "拒绝", "取消"),
    @SerializedName("popup_dismiss_texts") val popupDismissTexts: List<String> = listOf("暂不更新", "以后再说", "我知道了", "跳过"),
    @SerializedName("at_me_keywords") val atMeKeywords: List<String> = listOf("[有人@我]")
)

data class SelectorConfig(
    @SerializedName("home_tab_message_text") val homeTabMessageText: String = "消息",
    @SerializedName("search_entry_desc") val searchEntryDesc: List<String> = listOf("搜索", "Search"),
    @SerializedName("search_input_ids") val searchInputIds: List<String> = listOf("com.tencent.wework:id/m1t"),
    @SerializedName("search_input_class") val searchInputClass: String = "android.widget.EditText",
    @SerializedName("chat_list_classes") val chatListClasses: List<String> = listOf(
        "androidx.recyclerview.widget.RecyclerView",
        "android.widget.ListView"
    ),
    @SerializedName("chat_input_class") val chatInputClass: String = "android.widget.EditText",
    @SerializedName("send_button_texts") val sendButtonTexts: List<String> = listOf("发送", "Send"),
    @SerializedName("back_button_descs") val backButtonDescs: List<String> = listOf("返回", "Back"),
    @SerializedName("image_node_classes") val imageNodeClasses: List<String> = listOf("android.widget.ImageView"),
    @SerializedName("room_title_ids") val roomTitleIds: List<String> = emptyList(),
    @SerializedName("unread_badge_ids") val unreadBadgeIds: List<String> = emptyList()
)

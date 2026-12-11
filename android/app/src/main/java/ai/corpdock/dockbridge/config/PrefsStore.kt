package ai.corpdock.dockbridge.config

import android.content.Context
import ai.corpdock.dockbridge.model.RuleConfig
import com.google.gson.Gson

class PrefsStore(context: Context) {
    private val prefs = context.getSharedPreferences("dockbridge_prefs", Context.MODE_PRIVATE)
    private val gson = Gson()

    var gatewayUrl: String
        get() = prefs.getString("gateway_url", "ws://192.168.1.10:8787/ws/device") ?: ""
        set(value) = prefs.edit().putString("gateway_url", value.trim()).apply()

    var robotId: String
        get() = prefs.getString("robot_id", "android-11-bot") ?: "android-11-bot"
        set(value) = prefs.edit().putString("robot_id", value.trim()).apply()

    var authToken: String
        get() = prefs.getString("auth_token", "change-me") ?: ""
        set(value) = prefs.edit().putString("auth_token", value.trim()).apply()

    fun saveRuleJson(rawJson: String) {
        prefs.edit().putString("rule_json", rawJson).apply()
    }

    fun loadRuleConfig(): RuleConfig {
        val raw = prefs.getString("rule_json", null) ?: return RuleConfig()
        return runCatching { gson.fromJson(raw, RuleConfig::class.java) }.getOrElse { RuleConfig() }
    }
}

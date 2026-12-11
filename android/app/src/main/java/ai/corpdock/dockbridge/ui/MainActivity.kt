package ai.corpdock.dockbridge.ui

import android.content.Intent
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.widget.Button
import android.widget.EditText
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import ai.corpdock.dockbridge.R
import ai.corpdock.dockbridge.config.LogBus
import ai.corpdock.dockbridge.config.PrefsStore
import ai.corpdock.dockbridge.service.KeepAliveService
import ai.corpdock.dockbridge.service.WeComAccessibilityService

class MainActivity : AppCompatActivity() {

    private lateinit var prefs: PrefsStore
    private lateinit var tvEnvInfo: TextView
    private lateinit var tvStatus: TextView
    private lateinit var tvLogs: TextView
    private lateinit var etGatewayUrl: EditText
    private lateinit var etRobotId: EditText
    private lateinit var etToken: EditText

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)

        prefs = PrefsStore(applicationContext)
        tvEnvInfo = findViewById(R.id.tvEnvInfo)
        tvStatus = findViewById(R.id.tvStatus)
        tvLogs = findViewById(R.id.tvLogs)
        etGatewayUrl = findViewById(R.id.etGatewayUrl)
        etRobotId = findViewById(R.id.etRobotId)
        etToken = findViewById(R.id.etToken)

        etGatewayUrl.setText(prefs.gatewayUrl)
        etRobotId.setText(prefs.robotId)
        etToken.setText(prefs.authToken)

        startForegroundService(Intent(this, KeepAliveService::class.java))

        findViewById<Button>(R.id.btnSaveConnect).setOnClickListener {
            prefs.gatewayUrl = etGatewayUrl.text.toString()
            prefs.robotId = etRobotId.text.toString()
            prefs.authToken = etToken.text.toString()
            WeComAccessibilityService.instance?.reconnectGateway()
            Toast.makeText(this, "配置已保存并触发重连", Toast.LENGTH_SHORT).show()
            refreshUI()
        }

        findViewById<Button>(R.id.btnOpenA11y).setOnClickListener {
            startActivity(Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS))
        }

        findViewById<Button>(R.id.btnClearQueue).setOnClickListener {
            val cleared = WeComAccessibilityService.instance?.clearQueue() ?: 0
            Toast.makeText(this, "已清空 $cleared 条指令", Toast.LENGTH_SHORT).show()
            refreshUI()
        }

        findViewById<Button>(R.id.btnOpenWeCom).setOnClickListener {
            val launch = packageManager.getLaunchIntentForPackage("com.tencent.wework")
            if (launch != null) {
                startActivity(launch)
            } else {
                Toast.makeText(this, "未检测到企业微信 (com.tencent.wework)", Toast.LENGTH_SHORT).show()
            }
        }

        LogBus.onUpdate = { runOnUiThread { refreshUI() } }
        refreshUI()
    }

    override fun onResume() {
        super.onResume()
        refreshUI()
    }

    private fun refreshUI() {
        val wecomVer = detectWeComVersion()
        val a11yRunning = WeComAccessibilityService.instance != null
        val qSize = WeComAccessibilityService.instance?.queueSize() ?: 0
        tvEnvInfo.text = buildString {
            append("设备：Android ${Build.VERSION.RELEASE} (API ${Build.VERSION.SDK_INT}) · ${Build.MANUFACTURER} ${Build.MODEL}\n")
            append("企业微信：$wecomVer\n")
            append("无障碍服务：${if (a11yRunning) "已运行" else "未开启"} · 外置规则：${LogBus.ruleVersion}")
        }
        tvStatus.text = "网关状态：${LogBus.connectionState} · 待执行指令：$qSize"
        tvLogs.text = LogBus.snapshot()
    }

    private fun detectWeComVersion(): String {
        return runCatching {
            val info = packageManager.getPackageInfo("com.tencent.wework", 0)
            info.versionName ?: "已安装"
        }.getOrElse { "未安装或未授权读取" }
    }
}

package ai.corpdock.dockbridge.service

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Intent
import android.os.IBinder
import androidx.core.app.NotificationCompat

class KeepAliveService : Service() {

    override fun onCreate() {
        super.onCreate()
        val channelId = "dockbridge_keepalive"
        val mgr = getSystemService(NotificationManager::class.java)
        val channel = NotificationChannel(
            channelId,
            "DockBridge 常驻保活",
            NotificationManager.IMPORTANCE_LOW
        )
        mgr.createNotificationChannel(channel)

        val notification: Notification = NotificationCompat.Builder(this, channelId)
            .setContentTitle("DockBridge 正在运行")
            .setContentText("保持 WebSocket 与无障碍协作桥在线")
            .setSmallIcon(android.R.drawable.stat_notify_sync)
            .setOngoing(true)
            .build()

        startForeground(1001, notification)
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int = START_STICKY

    override fun onBind(intent: Intent?): IBinder? = null
}

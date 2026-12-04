package top.gullix.gullix_desktop

import android.app.Activity
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Intent
import android.content.pm.ServiceInfo
import android.net.LocalSocket
import android.net.LocalSocketAddress
import android.net.VpnService
import android.os.Build
import android.os.Process
import android.os.ResultReceiver
import android.system.OsConstants
import android.util.Log
import org.json.JSONObject
import java.io.IOException

class GullixVpnService : VpnService() {
    @Volatile private var bridge: LocalSocket? = null
    @Volatile private var stopping = false
    @Volatile private var ready = false
    private var worker: Thread? = null

    @Suppress("DEPRECATION")
    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val receiver = intent?.getParcelableExtra<ResultReceiver>(RECEIVER)
        val path = intent?.getStringExtra(SOCKET)
        if (path == null || prepare(this) != null) {
            receiver?.send(Activity.RESULT_CANCELED, null)
            stopSelf()
            return START_NOT_STICKY
        }
        try {
            val notification = vpnNotification()
            if (Build.VERSION.SDK_INT >= 34) {
                startForeground(NOTIFICATION_ID, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_SYSTEM_EXEMPTED)
            } else {
                startForeground(NOTIFICATION_ID, notification)
            }
        } catch (error: RuntimeException) {
            Log.w(TAG, "Could not start foreground VPN", error)
            receiver?.send(Activity.RESULT_CANCELED, null)
            stopSelf()
            return START_NOT_STICKY
        }
        if (worker != null) {
            receiver?.send(if (ready) Activity.RESULT_OK else Activity.RESULT_CANCELED, null)
            return START_NOT_STICKY
        }
        active = this
        worker = Thread({ runBridge(path, receiver) }, "Gullix VPN").also { it.start() }
        return START_NOT_STICKY
    }

    private fun runBridge(path: String, receiver: ResultReceiver?) {
        var acknowledged = false
        try {
            LocalSocket().use { socket ->
                bridge = socket
                if (stopping) return
                socket.connect(LocalSocketAddress(path, LocalSocketAddress.Namespace.FILESYSTEM))
                if (socket.peerCredentials.uid != Process.myUid()) throw IOException("Unexpected core UID")
                socket.soTimeout = 5000
                val input = socket.inputStream
                if (input.read() != 'R'.code) throw IOException("Core VPN interface unavailable")
                socket.soTimeout = 0
                ready = true
                acknowledged = true
                receiver?.send(Activity.RESULT_OK, null)
                val reader = input.bufferedReader(Charsets.UTF_8)
                while (true) {
                    val line = reader.readLine() ?: break
                    configureRoutes(JSONObject(line), socket)
                }
            }
        } catch (error: Exception) {
            if (!stopping) Log.w(TAG, "Core VPN interface ended", error)
        } finally {
            ready = false
            bridge = null
            if (!acknowledged) receiver?.send(Activity.RESULT_CANCELED, null)
            stopSelf()
        }
    }

    private fun configureRoutes(routes: JSONObject, socket: LocalSocket) {
        val output = socket.outputStream
        val remotes = routes.getJSONArray("remotes")
        if (remotes.length() == 0) {
            // The core owns and closes the last VPN descriptor.
            output.write('O'.code)
            return
        }
        val descriptor = try {
            val builder = Builder()
                .setSession(getString(R.string.gullix_vpn_title))
                .setMtu(1400)
                .allowFamily(OsConstants.AF_INET6)
                .addDisallowedApplication(packageName)
                .addAddress(routes.getString("local"), 32)
            for (index in 0 until remotes.length()) {
                builder.addRoute(remotes.getString(index), 32)
            }
            builder.establish()
        } catch (error: RuntimeException) {
            Log.w(TAG, "Could not establish peer routes", error)
            null
        }
        if (descriptor == null) {
            output.write('E'.code)
            return
        }
        descriptor.use {
            socket.setFileDescriptorsForSend(arrayOf(it.fileDescriptor))
            try {
                output.write('T'.code)
            } finally {
                socket.setFileDescriptorsForSend(null)
            }
        }
    }

    override fun onRevoke() = shutdown()

    private fun shutdown() {
        closeBridge()
        stopSelf()
    }

    private fun closeBridge() {
        stopping = true
        ready = false
        if (active === this) active = null
        try {
            bridge?.close()
        } catch (error: IOException) {
            Log.w(TAG, "Could not close the core VPN socket", error)
        }
    }

    override fun onDestroy() {
        closeBridge()
        stopForeground(STOP_FOREGROUND_REMOVE)
        super.onDestroy()
    }

    @Suppress("DEPRECATION")
    private fun vpnNotification(): Notification {
        val launch = Intent(this, MainActivity::class.java)
        val pending = PendingIntent.getActivity(this, 0, launch, PendingIntent.FLAG_IMMUTABLE)
        val builder = if (Build.VERSION.SDK_INT >= 26) {
            getSystemService(NotificationManager::class.java).createNotificationChannel(
                NotificationChannel(CHANNEL, getString(R.string.gullix_vpn_title), NotificationManager.IMPORTANCE_LOW),
            )
            Notification.Builder(this, CHANNEL)
        } else {
            Notification.Builder(this)
        }
        return builder.setSmallIcon(R.drawable.ic_vpn_status)
            .setContentTitle(getString(R.string.gullix_vpn_title))
            .setContentText(getString(R.string.gullix_vpn_description))
            .setContentIntent(pending)
            .setOngoing(true)
            .build()
    }

    companion object {
        const val SOCKET = "socket"
        const val RECEIVER = "receiver"
        private const val TAG = "GullixVpn"
        private const val CHANNEL = "gullix-vpn"
        private const val NOTIFICATION_ID = 602
        @Volatile private var active: GullixVpnService? = null
        val isReady: Boolean get() = active?.ready == true
        fun stop() { active?.shutdown() }
    }
}

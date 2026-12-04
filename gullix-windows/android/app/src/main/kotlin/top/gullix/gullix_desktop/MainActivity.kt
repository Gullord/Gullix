package top.gullix.gullix_desktop

import android.app.Activity
import android.content.Intent
import android.net.VpnService
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.ResultReceiver
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel
import java.io.File

class MainActivity : FlutterActivity() {
    private var vpnRequest: Pair<String, MethodChannel.Result>? = null

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "top.gullix/runtime")
            .setMethodCallHandler { call, result ->
                when (call.method) {
                    "nativeLibraryDirectory" -> result.success(applicationInfo.nativeLibraryDir)
                    "isVpnReady" -> result.success(GullixVpnService.isReady)
                    "startVpn" -> startVpn(
                        call.argument<String>("dataDirectory"),
                        call.argument<Boolean>("requestPermission") == true,
                        result,
                    )
                    "stopVpn" -> {
                        GullixVpnService.stop()
                        stopService(Intent(this, GullixVpnService::class.java))
                        result.success(null)
                    }
                    else -> result.notImplemented()
                }
            }
    }

    private fun startVpn(dataDirectory: String?, requestPermission: Boolean, result: MethodChannel.Result) {
        if (dataDirectory == null || vpnRequest != null) {
            result.error("vpn_unavailable", null, null)
            return
        }
        val socket = File(dataDirectory, "vpn.sock").absolutePath
        try {
            val permission = VpnService.prepare(this)
            if (permission == null) {
                launchVpn(socket, result)
            } else if (requestPermission) {
                vpnRequest = socket to result
                startActivityForResult(permission, VPN_PERMISSION_REQUEST)
            } else {
                result.success(false)
            }
        } catch (error: Exception) {
            vpnRequest = null
            android.util.Log.w("GullixVpn", "Could not request VPN permission", error)
            result.error("vpn_unavailable", null, null)
        }
    }

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode != VPN_PERMISSION_REQUEST) return
        val (socket, result) = vpnRequest ?: return
        vpnRequest = null
        if (resultCode == Activity.RESULT_OK) launchVpn(socket, result) else result.success(false)
    }

    private fun launchVpn(socket: String, result: MethodChannel.Result) {
        val receiver = object : ResultReceiver(Handler(Looper.getMainLooper())) {
            override fun onReceiveResult(resultCode: Int, data: Bundle?) {
                if (resultCode == Activity.RESULT_OK) result.success(true)
                else result.error("vpn_unavailable", null, null)
            }
        }
        val intent = Intent(this, GullixVpnService::class.java)
            .putExtra(GullixVpnService.SOCKET, socket)
            .putExtra(GullixVpnService.RECEIVER, receiver)
        try {
            if (Build.VERSION.SDK_INT >= 26) startForegroundService(intent) else startService(intent)
        } catch (error: RuntimeException) {
            android.util.Log.w("GullixVpn", "Could not start VPN service", error)
            result.error("vpn_unavailable", null, null)
        }
    }

    private companion object {
        const val VPN_PERMISSION_REQUEST = 602
    }
}

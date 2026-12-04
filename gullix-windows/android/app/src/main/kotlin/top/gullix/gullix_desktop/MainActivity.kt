package top.gullix.gullix_desktop

import android.app.Activity
import android.content.Intent
import android.net.VpnService
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.ResultReceiver
import android.os.UserManager
import android.provider.Settings
import android.util.Log
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel
import java.io.File

class MainActivity : FlutterActivity() {
    private data class VpnRequest(val socket: String, val result: MethodChannel.Result)

    private var consentRequest: VpnRequest? = null
    private var foregroundRequest: VpnRequest? = null
    private var resumed = false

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
                    "openVpnSettings" -> openVpnSettings(result)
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
        if (dataDirectory == null || consentRequest != null || foregroundRequest != null) {
            result.error("vpn_unavailable", null, null)
            return
        }
        val request = VpnRequest(File(dataDirectory, "vpn.sock").absolutePath, result)
        try {
            val permission = VpnService.prepare(this)
            when {
                permission == null -> startApprovedVpn(request)
                !requestPermission -> result.success(false)
                getSystemService(UserManager::class.java).hasUserRestriction(UserManager.DISALLOW_CONFIG_VPN) ->
                    result.error("vpn_restricted", null, null)
                else -> {
                    consentRequest = request
                    startActivityForResult(permission, VPN_PERMISSION_REQUEST)
                }
            }
        } catch (error: RuntimeException) {
            consentRequest = null
            Log.w(TAG, "Could not request VPN permission", error)
            result.error("vpn_prompt_unavailable", null, null)
        }
    }

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode != VPN_PERMISSION_REQUEST) return
        val request = consentRequest ?: return
        consentRequest = null
        // Android can finish the consent activity without showing it, for example when another VPN is always on.
        val prepared = try {
            VpnService.prepare(this) == null
        } catch (error: RuntimeException) {
            Log.w(TAG, "Could not verify VPN permission", error)
            request.result.error("vpn_prompt_unavailable", null, null)
            return
        }
        if (prepared) startApprovedVpn(request)
        else request.result.error("vpn_permission_required", null, null)
    }

    private fun startApprovedVpn(request: VpnRequest) {
        // The result can arrive before onPostResume. Start the service once the app returns to the foreground.
        if (resumed) launchVpn(request) else foregroundRequest = request
    }

    override fun onPostResume() {
        super.onPostResume()
        resumed = true
        val request = foregroundRequest ?: return
        foregroundRequest = null
        launchVpn(request)
    }

    override fun onPause() {
        resumed = false
        super.onPause()
    }

    override fun onDestroy() {
        consentRequest?.result?.error("vpn_unavailable", null, null)
        foregroundRequest?.result?.error("vpn_unavailable", null, null)
        consentRequest = null
        foregroundRequest = null
        super.onDestroy()
    }

    private fun openVpnSettings(result: MethodChannel.Result) {
        try {
            startActivity(Intent(Settings.ACTION_VPN_SETTINGS))
            result.success(null)
        } catch (error: RuntimeException) {
            Log.w(TAG, "Could not open Android VPN settings", error)
            result.error("vpn_settings_unavailable", null, null)
        }
    }

    private fun launchVpn(request: VpnRequest) {
        val receiver = object : ResultReceiver(Handler(Looper.getMainLooper())) {
            override fun onReceiveResult(resultCode: Int, data: Bundle?) {
                if (resultCode == Activity.RESULT_OK) request.result.success(true)
                else request.result.error("vpn_unavailable", null, null)
            }
        }
        val intent = Intent(this, GullixVpnService::class.java)
            .putExtra(GullixVpnService.SOCKET, request.socket)
            .putExtra(GullixVpnService.RECEIVER, receiver)
        try {
            if (Build.VERSION.SDK_INT >= 26) startForegroundService(intent) else startService(intent)
        } catch (error: RuntimeException) {
            Log.w(TAG, "Could not start VPN service", error)
            request.result.error("vpn_unavailable", null, null)
        }
    }

    private companion object {
        const val TAG = "GullixVpn"
        const val VPN_PERMISSION_REQUEST = 602
    }
}

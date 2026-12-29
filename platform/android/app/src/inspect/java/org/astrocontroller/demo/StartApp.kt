package org.astrocontroller.demo

import android.content.Context
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import android.os.ParcelFileDescriptor
import org.astrocontroller.bridge.Bridge
import org.astrocontroller.bridge.Display
import org.astrocontroller.bridge.SkyPortalWiFi

fun startApp(context: Context, display: Display): String {
    val manager = requireNotNull(context.getSystemService(ConnectivityManager::class.java))
    val wifi = object : SkyPortalWiFi {
        @Suppress("DEPRECATION")
        override fun bind(fd: Long): Boolean {
            return try {
                // SkyPortal may have no Internet access and may not be Android's
                // default network. Never use the system route as a fallback.
                val network = manager.allNetworks.singleOrNull { network ->
                    val caps = manager.getNetworkCapabilities(network) ?: return@singleOrNull false
                    if (!caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) ||
                        !caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)) return@singleOrNull false
                    val link = manager.getLinkProperties(network) ?: return@singleOrNull false
                    val gateways = link.routes.filter { it.isDefaultRoute }.map { it.gateway?.hostAddress }
                    link.linkAddresses.any { matchesPortal(it.address.hostAddress, it.prefixLength, gateways) }
                } ?: return false
                // Borrow the socket via a duplicate. Go owns the original descriptor.
                ParcelFileDescriptor.fromFd(fd.toInt()).use { network.bindSocket(it.fileDescriptor) }
                true
            } catch (_: Exception) {
                false
            }
        }
    }
    val dir = context.filesDir.absolutePath
    return when (BuildConfig.BUILD_TYPE) {
        "jog" -> Bridge.startJog(dir, wifi, display)
        "inspect" -> Bridge.startInspect(dir, wifi, display)
        "stopcheck" -> Bridge.startZeroCheck(dir, wifi, display)
        else -> error("Invalid build")
    }
}

// Permit DHCP changes only inside the observed direct-mode subnet.
internal fun matchesPortal(host: String?, prefix: Int, gateways: List<String?>): Boolean {
    if (prefix != 28 || "1.2.3.4" !in gateways || host?.startsWith("1.2.3.") != true) return false
    val last = host.removePrefix("1.2.3.").toIntOrNull() ?: return false
    return last in 1..14 && last != 4
}

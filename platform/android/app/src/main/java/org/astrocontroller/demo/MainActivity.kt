package org.astrocontroller.demo

import android.app.Activity
import android.content.Intent
import java.io.ByteArrayOutputStream
import org.json.JSONTokener
import org.json.JSONArray
import android.hardware.input.InputManager
import android.view.KeyEvent
import android.view.MotionEvent
import android.net.Uri
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.TextView
import android.widget.Toast
import org.astrocontroller.bridge.Bridge
import org.astrocontroller.bridge.Display

class MainActivity : Activity() {
    private val jog = BuildConfig.BUILD_TYPE == "jog"
    private val diagnostic = BuildConfig.BUILD_TYPE in setOf("inspect", "stopcheck")
    private var browser: WebView? = null
    private var sharingDiagnostic = false
    private val reportPicker = 9201

    private val input = ControllerInput(
        interrupt = { if (jog) Bridge.interruptJog() },
        send = { js -> browser?.evaluateJavascript(js, null) }
    )
    private val inputManager by lazy { requireNotNull(getSystemService(InputManager::class.java)) }

    override fun dispatchKeyEvent(event: KeyEvent): Boolean {
        if (!diagnostic && browser != null && hasWindowFocus() && input.key(event)) return true
        return super.dispatchKeyEvent(event)
    }

    override fun dispatchGenericMotionEvent(event: MotionEvent): Boolean {
        if (!diagnostic && browser != null && hasWindowFocus() && input.motion(event)) return true
        return super.dispatchGenericMotionEvent(event)
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (!diagnostic) { if (hasFocus) input.focusGained() else input.reset() }
    }

    override fun onResume() {
        super.onResume()
        if (browser != null) return
        try {
            val view = WebView(this)
            browser = view
            val start = Uri.parse(startApp(applicationContext, object : Display {
                override fun keepScreenOn(enabled: Boolean) {
                    runOnUiThread {
                        // An old session must never change a replacement WebView.
                        if (browser === view) view.keepScreenOn = enabled
                    }
                }
            }))
            fun allowed(uri: Uri) = uri.scheme == "http" && uri.authority == start.authority
            view.setBackgroundColor(android.graphics.Color.BLACK)
            view.settings.apply {
                javaScriptEnabled = true
                allowContentAccess = false
                allowFileAccess = false
                javaScriptCanOpenWindowsAutomatically = false
            }
            view.webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                    if (jog && request.isForMainFrame && request.hasGesture() && allowed(request.url)
                        && request.url.path == "/pick-report" && allowed(Uri.parse(view.url ?: ""))) {
                        startActivityForResult(Intent(Intent.ACTION_OPEN_DOCUMENT).apply {
                            type = "*/*"
                            addCategory(Intent.CATEGORY_OPENABLE)
                        }, reportPicker)
                        return true
                    }
                    if ((diagnostic || jog) && request.isForMainFrame && request.hasGesture() && allowed(request.url)
                        && request.url.path == "/share" && allowed(Uri.parse(view.url ?: ""))) {
                        val format = request.url.query
                        if (jog && (format == "history-json" || format == "history-csv")) {
                            shareDiagnostics(view, start.port, format == "history-csv", history = true)
                            return true
                        }
                        if (jog && (format == "json" || format == "csv")) {
                            shareDiagnostics(view, start.port, format == "csv")
                            return true
                        }
                        val field = if (jog && format == "lab") "labLog" else "log"
                        view.evaluateJavascript("document.getElementById('$field').textContent") { result ->
                            if (browser !== view) return@evaluateJavascript
                            try {
                                val log = JSONTokener(result ?: "null").nextValue() as? String
                                require(!log.isNullOrBlank() && log.length <= (if (jog) 524288 else 16384))
                                val send = if (jog) jogShareIntent(this@MainActivity, log)
                                else Intent(Intent.ACTION_SEND).apply {
                                    type = "text/plain"
                                    putExtra(Intent.EXTRA_TEXT, log)
                                }
                                startActivity(Intent.createChooser(send, "AstroController"))
                            } catch (e: Exception) {
                                Toast.makeText(this@MainActivity, "Cannot share log / 日志分享失败", Toast.LENGTH_LONG).show()
                            }
                        }
                    }
                    return true
                }
                override fun shouldInterceptRequest(view: WebView, request: WebResourceRequest): WebResourceResponse? =
                    if (allowed(request.url)) null else WebResourceResponse("text/plain", "UTF-8", null)
            }
            setContentView(view)
            if (!diagnostic) inputManager.registerInputDeviceListener(input, null)
            view.requestFocus()
            view.loadUrl(start.toString())
        } catch (e: Exception) {
            browser?.keepScreenOn = false
            browser?.destroy()
            browser = null
            Bridge.stop()
            setContentView(TextView(this).apply { text = "AstroController startup failed / 启动失败" })
        }
    }

    private fun shareDiagnostics(view: WebView, port: Int, csv: Boolean, history: Boolean = false) {
        if (sharingDiagnostic) return
        sharingDiagnostic = true
        view.evaluateJavascript(if (history) "window.astroHistoryExport()" else "window.astroDiagnosticExport()") { result ->
            if (browser !== view) {
                sharingDiagnostic = false
                return@evaluateJavascript
            }
            val report = try {
                JSONArray(result ?: "null")
            } catch (e: Exception) {
                sharingDiagnostic = false
                Toast.makeText(this, "Cannot share log / 日志分享失败", Toast.LENGTH_LONG).show()
                return@evaluateJavascript
            }
            Thread {
                val send = runCatching {
                    if (history) historyShareIntent(applicationContext, port, report.getString(0), report.getString(1),
                        report.getString(3), report.getLong(2), csv)
                    else diagnosticShareIntent(applicationContext, port, report.getString(0), report.getLong(1), csv)
                }.getOrNull()
                runOnUiThread {
                    sharingDiagnostic = false
                    if (browser === view) {
                        if (send != null) startActivity(Intent.createChooser(send, "AstroController"))
                        else Toast.makeText(this, "Cannot share log / 日志分享失败", Toast.LENGTH_LONG).show()
                    }
                }
            }.start()
        }
    }

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode != reportPicker || resultCode != RESULT_OK) return
        val uri = data?.data ?: return
        val app = applicationContext
        Thread {
            val result = runCatching {
                val report = requireNotNull(app.contentResolver.openInputStream(uri)).use { input ->
                    val buffer = ByteArray(16384)
                    val bytes = ByteArrayOutputStream()
                    while (true) {
                        val count = input.read(buffer)
                        if (count < 0) break
                        require(bytes.size() + count <= 64 * 1024 * 1024)
                        bytes.write(buffer, 0, count)
                    }
                    bytes.toByteArray()
                }
                Bridge.importJogReport(app.filesDir.absolutePath, report)
            }
            runOnUiThread {
                val message = if (result.isSuccess) "Report imported / 已导入报告" else "Import failed / 导入失败"
                Toast.makeText(this, message, Toast.LENGTH_LONG).show()
            }
        }.start()
    }

    override fun onPause() {
        if (!diagnostic) inputManager.unregisterInputDeviceListener(input)
        input.reset()
        browser?.keepScreenOn = false
        // Invalidate control in Go even when JS is suspended or the page has crashed.
        Bridge.stop()
        browser?.let {
            (it.parent as? android.view.ViewGroup)?.removeView(it)
            it.destroy()
        }
        browser = null
        super.onPause()
    }
}

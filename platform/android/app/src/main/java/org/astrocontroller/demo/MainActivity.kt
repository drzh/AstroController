package org.astrocontroller.demo

import android.app.Activity
import android.content.Intent
import org.json.JSONTokener
import android.hardware.input.InputManager
import android.view.KeyEvent
import android.view.MotionEvent
import android.net.Uri
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.TextView
import org.astrocontroller.bridge.Bridge

class MainActivity : Activity() {
    private val inspect = BuildConfig.BUILD_TYPE == "inspect"
    private var browser: WebView? = null

    private val input = ControllerInput { js -> browser?.evaluateJavascript(js, null) }
    private val inputManager by lazy { requireNotNull(getSystemService(InputManager::class.java)) }

    override fun dispatchKeyEvent(event: KeyEvent): Boolean {
        if (!inspect && browser != null && hasWindowFocus() && input.key(event)) return true
        return super.dispatchKeyEvent(event)
    }

    override fun dispatchGenericMotionEvent(event: MotionEvent): Boolean {
        if (!inspect && browser != null && hasWindowFocus() && input.motion(event)) return true
        return super.dispatchGenericMotionEvent(event)
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (!inspect) { if (hasFocus) input.focusGained() else input.reset() }
    }

    override fun onResume() {
        super.onResume()
        if (browser != null) return
        try {
            val start = Uri.parse(if (inspect) Bridge.startReadOnly(filesDir.absolutePath) else Bridge.start(filesDir.absolutePath))
            fun allowed(uri: Uri) = uri.scheme == "http" && uri.authority == start.authority
            val view = WebView(this)
            browser = view
            view.setBackgroundColor(android.graphics.Color.BLACK)
            view.settings.apply {
                javaScriptEnabled = true
                allowContentAccess = false
                allowFileAccess = false
                javaScriptCanOpenWindowsAutomatically = false
            }
            view.webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                    if (inspect && request.isForMainFrame && request.hasGesture() && allowed(request.url)
                        && request.url.path == "/share" && allowed(Uri.parse(view.url ?: ""))) {
                        view.evaluateJavascript("document.getElementById('log').textContent") { result ->
                            val log = JSONTokener(result ?: "null").nextValue() as? String
                            if (!log.isNullOrBlank() && log.length <= 16384 && browser === view) {
                                val send = Intent(Intent.ACTION_SEND).apply {
                                    type = "text/plain"
                                    putExtra(Intent.EXTRA_TEXT, log)
                                }
                                startActivity(Intent.createChooser(send, "AstroController"))
                            }
                        }
                    }
                    return true
                }
                override fun shouldInterceptRequest(view: WebView, request: WebResourceRequest): WebResourceResponse? =
                    if (allowed(request.url)) null else WebResourceResponse("text/plain", "UTF-8", null)
            }
            setContentView(view)
            if (!inspect) inputManager.registerInputDeviceListener(input, null)
            view.requestFocus()
            view.loadUrl(start.toString())
        } catch (e: Exception) {
            Bridge.stop()
            setContentView(TextView(this).apply { text = "AstroController startup failed / 启动失败" })
        }
    }

    override fun onPause() {
        if (!inspect) inputManager.unregisterInputDeviceListener(input)
        input.reset()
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

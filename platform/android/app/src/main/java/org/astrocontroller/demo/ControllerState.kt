package org.astrocontroller.demo

import android.view.KeyEvent

// Normalize Android key codes and joystick axes to the Web Gamepad layout.
// A direction reported both as a key and as a HAT stays down until both clear.
internal class ControllerState {
    private var keys = 0
    private var analog = 0
    private val axes = FloatArray(4)
    val buttons get() = keys or analog
    val active get() = buttons != 0 || axes.any { kotlin.math.abs(it) >= .05f }

    fun key(code: Int, down: Boolean): Boolean {
        val index = when (code) {
            KeyEvent.KEYCODE_BUTTON_A, KeyEvent.KEYCODE_DPAD_CENTER -> 0
            KeyEvent.KEYCODE_BUTTON_B -> 1
            KeyEvent.KEYCODE_BUTTON_X -> 2
            KeyEvent.KEYCODE_BUTTON_Y -> 3
            KeyEvent.KEYCODE_BUTTON_L1 -> 4
            KeyEvent.KEYCODE_BUTTON_R1 -> 5
            KeyEvent.KEYCODE_BUTTON_L2 -> 6
            KeyEvent.KEYCODE_BUTTON_R2 -> 7
            KeyEvent.KEYCODE_BUTTON_SELECT -> 8
            KeyEvent.KEYCODE_BUTTON_START -> 9
            KeyEvent.KEYCODE_BUTTON_THUMBL -> 10
            KeyEvent.KEYCODE_BUTTON_THUMBR -> 11
            KeyEvent.KEYCODE_DPAD_UP -> 12
            KeyEvent.KEYCODE_DPAD_DOWN -> 13
            KeyEvent.KEYCODE_DPAD_LEFT -> 14
            KeyEvent.KEYCODE_DPAD_RIGHT -> 15
            in KeyEvent.KEYCODE_BUTTON_1..KeyEvent.KEYCODE_BUTTON_16 -> 16 + code - KeyEvent.KEYCODE_BUTTON_1
            else -> return false
        }
        val mask = 1 shl index
        keys = if (down) keys or mask else keys and mask.inv()
        return true
    }

    fun motion(x: Float, y: Float, rx: Float, ry: Float, hatX: Float, hatY: Float, l2: Float, r2: Float) {
        floatArrayOf(x, y, rx, ry).forEachIndexed { i, value ->
            axes[i] = if (value.isFinite()) value.coerceIn(-1f, 1f) else 0f
        }
        analog = 0
        if (l2 > .5f) analog = analog or (1 shl 6)
        if (r2 > .5f) analog = analog or (1 shl 7)
        if (hatX < -.5f) analog = analog or (1 shl 14)
        if (hatX > .5f) analog = analog or (1 shl 15)
        if (hatY < -.5f) analog = analog or (1 shl 12)
        if (hatY > .5f) analog = analog or (1 shl 13)
    }

    fun clear() {
        keys = 0
        analog = 0
        axes.fill(0f)
    }

    // Only generated numbers cross into the trusted local page.
    fun snapshot(now: Long) = "window.astroInput?.($buttons,[${axes.joinToString(",")}],$now)"
}

// Revoke via Go directly, independently of WebView event delivery.
internal fun interruptJog(previous: Int, current: Int): Boolean {
    val held = previous and 64 != 0 && previous and 0xf000 != 0
    return current and 2 != 0 || (held && current != previous)
}

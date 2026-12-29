package org.astrocontroller.demo

import android.hardware.input.InputManager
import android.os.Handler
import android.os.Looper
import android.view.InputDevice
import android.view.KeyEvent
import android.view.MotionEvent

internal class ControllerInput(private val interrupt: () -> Unit, private val send: (String) -> Unit) : InputManager.InputDeviceListener {
    private val state = ControllerState()
    private val handler = Handler(Looper.getMainLooper())
    private val pulse = Runnable { publish() }
    private val devices = mutableSetOf<Int>()

    private var previous = 0

    private fun publish() {
        val buttons = state.buttons
        if (interruptJog(previous, buttons)) interrupt()
        previous = buttons
        handler.removeCallbacks(pulse)
        send(state.snapshot(System.currentTimeMillis()))
        if (state.active) handler.postDelayed(pulse, 90)
    }

    fun reset() {
        interrupt()
        previous = 0
        handler.removeCallbacks(pulse)
        state.clear()
        devices.clear()
        send("window.astroInput?.(null)")
    }

    // On return from an Android popup no held key can be inherited.
    fun focusGained() {
        if (!state.active) publish()
    }

    fun key(event: KeyEvent): Boolean {
        if (event.action != KeyEvent.ACTION_DOWN && event.action != KeyEvent.ACTION_UP) return false
        if (event.isCanceled) {
            if (devices.contains(event.deviceId)) reset()
            return false
        }
        if (event.repeatCount > 0) return KeyEvent.isGamepadButton(event.keyCode) || event.keyCode in KeyEvent.KEYCODE_DPAD_UP..KeyEvent.KEYCODE_DPAD_CENTER
        if (!state.key(event.keyCode, event.action == KeyEvent.ACTION_DOWN)) return false
        devices.add(event.deviceId)
        publish()
        return true
    }

    fun motion(event: MotionEvent): Boolean {
        if (!event.isFromSource(InputDevice.SOURCE_JOYSTICK) && !event.isFromSource(InputDevice.SOURCE_GAMEPAD)) return false
        if (event.actionMasked == MotionEvent.ACTION_CANCEL) {
            reset()
            return true
        }
        if (event.actionMasked != MotionEvent.ACTION_MOVE) return false
        devices.add(event.deviceId)
        fun axis(id: Int) = event.getAxisValue(id)
        state.motion(
            axis(MotionEvent.AXIS_X), axis(MotionEvent.AXIS_Y),
            axis(MotionEvent.AXIS_Z), axis(MotionEvent.AXIS_RZ),
            axis(MotionEvent.AXIS_HAT_X), axis(MotionEvent.AXIS_HAT_Y),
            maxOf(axis(MotionEvent.AXIS_LTRIGGER), axis(MotionEvent.AXIS_BRAKE)),
            maxOf(axis(MotionEvent.AXIS_RTRIGGER), axis(MotionEvent.AXIS_GAS))
        )
        publish()
        return true
    }

    override fun onInputDeviceAdded(id: Int) = focusGained()
    override fun onInputDeviceChanged(id: Int) { if (id in devices) reset() }
    override fun onInputDeviceRemoved(id: Int) { if (id in devices) reset() }
}

package org.astrocontroller.demo

import android.view.KeyEvent
import org.junit.Assert.*
import org.junit.Test

class ControllerStateTest {
    @Test fun nativeJogInterruption() {
        val left = 64 or (1 shl 14)
        assertFalse(interruptJog(64, left))
        assertFalse(interruptJog(left, left))
        assertTrue(interruptJog(left, 64))
        assertTrue(interruptJog(left, 1 shl 14))
        assertTrue(interruptJog(left, left or (1 shl 15)))
        assertTrue(interruptJog(0, 2))
    }

    @Test fun keyEdgesAndReset() {
        val pad = ControllerState()
        val codes = listOf(KeyEvent.KEYCODE_BUTTON_A, KeyEvent.KEYCODE_BUTTON_B, KeyEvent.KEYCODE_BUTTON_X,
            KeyEvent.KEYCODE_BUTTON_Y, KeyEvent.KEYCODE_BUTTON_L1, KeyEvent.KEYCODE_BUTTON_R1,
            KeyEvent.KEYCODE_BUTTON_L2, KeyEvent.KEYCODE_BUTTON_R2, KeyEvent.KEYCODE_BUTTON_SELECT,
            KeyEvent.KEYCODE_BUTTON_START, KeyEvent.KEYCODE_BUTTON_THUMBL, KeyEvent.KEYCODE_BUTTON_THUMBR,
            KeyEvent.KEYCODE_DPAD_UP, KeyEvent.KEYCODE_DPAD_DOWN, KeyEvent.KEYCODE_DPAD_LEFT,
            KeyEvent.KEYCODE_DPAD_RIGHT)
        codes.forEachIndexed { index, code ->
            assertTrue(pad.key(code,true))
            assertEquals(1 shl index,pad.buttons)
            pad.key(code,false)
            assertFalse(pad.active)
        }
        assertFalse(pad.key(KeyEvent.KEYCODE_VOLUME_UP,true))
        pad.key(KeyEvent.KEYCODE_BUTTON_L2,true)
        pad.key(KeyEvent.KEYCODE_DPAD_LEFT,true)
        assertEquals("window.astroInput?.(16448,[0.0,0.0,0.0,0.0],123)",pad.snapshot(123))
        pad.clear()
        assertFalse(pad.active)
    }

    @Test fun triggerHatAndKeyDuplicates() {
        val pad = ControllerState()
        pad.motion(0f,0f,0f,0f,1f,0f,.9f,0f)
        assertEquals(32832,pad.buttons)
        pad.key(KeyEvent.KEYCODE_DPAD_RIGHT,true)
        pad.motion(0f,0f,0f,0f,0f,0f,0f,0f)
        assertEquals(32768,pad.buttons)
        pad.key(KeyEvent.KEYCODE_DPAD_RIGHT,false)
        assertFalse(pad.active)
        pad.motion(.5f,Float.NaN,2f,-2f,0f,-1f,0f,0f)
        assertEquals("window.astroInput?.(4096,[0.5,0.0,1.0,-1.0],5)",pad.snapshot(5))
    }
}

package org.astrocontroller.demo

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class WiFiTest {
    @Test fun directModeOnly() {
        val gateway = listOf("1.2.3.4")
        assertTrue(matchesPortal("1.2.3.5", 28, gateway))
        assertTrue(matchesPortal("1.2.3.14", 28, gateway))
        assertFalse(matchesPortal("1.2.3.5", 24, gateway))
        assertFalse(matchesPortal("1.2.3.5", 28, listOf("1.2.3.1")))
        assertFalse(matchesPortal("1.2.3.5", 28, emptyList()))
        for (address in listOf(null, "1.2.3.0", "1.2.3.4", "1.2.3.15", "1.2.3.17", "10.0.0.5", "fe80::1"))
            assertFalse(matchesPortal(address, 28, gateway))
    }
}

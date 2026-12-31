package org.astrocontroller.demo

import java.io.File
import java.io.FileNotFoundException
import java.time.ZoneId
import java.time.ZoneOffset
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class JogReportsTest {
    @get:Rule val cache = TemporaryFolder()
    private val start = 1798597841650L
    private val zone = ZoneId.of("America/Chicago")

    @Test fun timestampUsesRoundStartAndPreservesUTF8Bytes() {
        val reports = JogReports(cache.root)
        val json = "{\n  \"scenario\": \"tracking_zero\",\n  \"note\": \"现场\"\n}"
        val file = reports.save(json, "tracking_zero", start, zone)
        assertEquals("AstroController_20261229_203041_650_tracking_zero.txt", file.name)
        assertArrayEquals(json.toByteArray(), reports.resolve(file.name).readBytes())
        val tracking = reports.save(json, "sidereal_north", start, zone)
        assertEquals("AstroController_20261229_203041_650_sidereal_north.txt", tracking.name)
        assertEquals(json, reports.resolve(tracking.name).readText())
        val jog = reports.save("{}", "jog_once", start, ZoneOffset.UTC)
        assertEquals("AstroController_20261230_023041_650_jog_once.txt", jog.name)
    }

    @Test fun sharingTwiceKeepsTheFirstAttachmentReadable() {
        val reports = JogReports(cache.root)
        val first = reports.save("first", "jog_once", start, zone)
        val second = reports.save("second", "jog_once", start, zone)
        assertEquals("AstroController_20261229_203041_650_jog_once_2.txt", second.name)
        assertEquals("first", JogReports(cache.root).resolve(first.name).readText())
        assertEquals("second", reports.resolve(second.name).readText())
    }

    @Test fun diagnosticExports() {
        val reports = JogReports(cache.root)
        for (csv in listOf(true, false)) {
            val payload = "x".repeat(580000)
            val f = reports.save(payload, "communication_diagnostics", start, zone, csv)
            assertEquals(if (csv) "csv" else "json", f.extension)
            assertEquals(payload, reports.resolve(f.name).readText())
        }
        assertThrows(IllegalArgumentException::class.java) { reports.save("x", "jog_once", start, zone, true) }
    }

    @Test fun streamsLongDiagnosticsAndDropsIncompleteDownloads() {
        val reports = JogReports(cache.root)
        val payload = ByteArray(2_100_000) { (it % 256).toByte() }
        for (csv in listOf(true, false)) {
            val file = reports.saveDiagnostic(payload.inputStream(), start, csv, zone)
            assertEquals(if (csv) "csv" else "json", file.extension)
            assertArrayEquals(payload, file.readBytes())
        }
        assertThrows(java.io.IOException::class.java) {
            reports.saveDiagnostic(ByteArray(0).inputStream(), start, false, zone)
        }
        assertEquals(2, File(cache.root, "jog-reports").listFiles()?.size)
    }

    @Test fun historyAttachmentsSupportJsonAndCsvWithoutChangingTheOriginal() {
        val original = cache.newFile("persistent-snapshot.json").apply { writeText("{\"phase\":\"fault\"}") }
        val reports = JogReports(cache.root)
        for (csv in listOf(false, true)) {
            val attachment = original.inputStream().use { reports.saveHistory(it, "sidereal_north", start, csv, zone) }
            val ext = if (csv) "csv" else "json"
            assertEquals("AstroController_20261229_203041_650_sidereal_north.$ext", attachment.name)
            assertArrayEquals(original.readBytes(), reports.resolve(attachment.name).readBytes())
            assertNotEquals(original.canonicalPath, attachment.canonicalPath)
        }
    }

    @Test fun longSimulationReport() {
        val reports = JogReports(cache.root)
        val log = "x".repeat(100000)
        val file = reports.save(log, "tracking_lab", start, zone)
        assertEquals(log, reports.resolve(file.name).readText())
        assertThrows(IllegalArgumentException::class.java) { reports.save("x".repeat(524289), "tracking_lab", start, zone) }
    }

    @Test fun onlyGeneratedNamesAreReadable() {
        val reports = JogReports(cache.root)
        val file = reports.save("{}", "tracking_zero", start, zone)
        val other = File(file.parentFile, "prefs.json").apply { writeText("private") }
        for (name in listOf(other.name, "../" + file.name, file.path, "file.txt", "", file.name + "/..")) {
            assertThrows(FileNotFoundException::class.java) { reports.resolve(name) }
        }
        assertThrows(IllegalArgumentException::class.java) { reports.save("{}", "../escape", start, zone) }
        assertThrows(IllegalArgumentException::class.java) { reports.save("x".repeat(16385), "jog_once", start, zone) }
        assertTrue(file.setLastModified(1000))
        assertTrue(other.setLastModified(1000))
        reports.save("{}", "jog_once", start, zone)
        assertFalse(file.exists())
        assertTrue(other.exists())
    }
}

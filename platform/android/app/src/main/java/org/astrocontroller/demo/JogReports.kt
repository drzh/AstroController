package org.astrocontroller.demo

import java.io.File
import java.io.FileNotFoundException
import java.io.IOException
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

// Share immutable snapshots. A chooser can outlive both the WebView and the session.
internal class JogReports(cache: File) {
    private val directory = File(cache, "jog-reports")
    private val allowed = Regex("AstroController_[0-9]{8}_[0-9]{6}_[0-9]{3}_(tracking_zero|jog_once|sidereal_north|tracking_lab)(_[0-9]+)?[.]txt")
    private val diagnostic = Regex("AstroController_[0-9]{8}_[0-9]{6}_[0-9]{3}_communication_diagnostics(_[0-9]+)?[.](json|csv)")
    private fun valid(name: String) = allowed.matches(name) || diagnostic.matches(name)
    private val format = DateTimeFormatter.ofPattern("yyyyMMdd_HHmmss_SSS", Locale.ROOT)

    fun save(log: String, scenario: String, armedAt: Long, zone: ZoneId = ZoneId.systemDefault(), csv: Boolean = false): File {
        val diag = scenario == "communication_diagnostics"
        require(!csv || diag)
        val extension = if (csv) "csv" else if (diag) "json" else "txt"
        require(diag || scenario in setOf("tracking_zero", "jog_once", "sidereal_north", "tracking_lab"))
        require(armedAt > 0 && log.isNotBlank() && log.length <= (if (diag) 1048576 else if (scenario == "tracking_lab" || scenario == "sidereal_north") 524288 else 16384))
        val timestamp = format.format(Instant.ofEpochMilli(armedAt).atZone(zone))
        val stem = "AstroController_${timestamp}_$scenario"
        require(valid("$stem.$extension"))
        if (!directory.isDirectory && !directory.mkdirs()) throw IOException("No report cache")
        val cutoff = System.currentTimeMillis() - 86_400_000L
        directory.listFiles()?.forEach {
            if (valid(it.name) && it.lastModified() < cutoff) it.delete()
        }
        var file = File(directory, "$stem.$extension")
        var copy = 1
        while (!file.createNewFile()) file = File(directory, "${stem}_${++copy}.$extension")
        try {
            file.writeText(log, Charsets.UTF_8)
        } catch (e: IOException) {
            file.delete()
            throw e
        }
        return file
    }

    fun resolve(name: String): File {
        if (!valid(name)) throw FileNotFoundException()
        val file = File(directory, name)
        if (!file.isFile || file.canonicalFile.parentFile != directory.canonicalFile) throw FileNotFoundException()
        return file
    }
}

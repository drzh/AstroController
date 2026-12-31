package org.astrocontroller.demo

import android.content.ClipData
import android.content.ContentProvider
import android.content.ContentValues
import android.content.Context
import android.content.Intent
import android.database.MatrixCursor
import android.net.Uri
import android.os.ParcelFileDescriptor
import android.provider.OpenableColumns
import org.json.JSONObject
import java.io.File
import java.io.FileNotFoundException
import java.net.HttpURLConnection
import java.net.Proxy
import java.net.URL

private fun reportType(name: String?) = when (name?.substringAfterLast('.')) {
    "csv" -> "text/csv"
    "json" -> "application/json"
    else -> "text/plain"
}

internal fun jogShareIntent(context: Context, log: String): Intent {
    val report = JSONObject(log)
    val csv = report.getString("scenario") == "communication_diagnostics" && report.has("csv")
    val file = JogReports(context.cacheDir).save(if (csv) report.getString("csv") else log,
        report.getString("scenario"), report.getLong("armedAt"), csv = csv)
    return shareFile(context, file)
}

internal fun diagnosticShareIntent(context: Context, port: Int, token: String, armedAt: Long, csv: Boolean): Intent {
    require(port in 1..65535 && token.isNotBlank() && armedAt > 0)
    val format = if (csv) "csv" else "json"
    val url = URL("http://127.0.0.1:$port/api/v1/diagnostic-report?format=$format&armedAt=$armedAt")
    val connection = url.openConnection(Proxy.NO_PROXY) as HttpURLConnection
    try {
        connection.instanceFollowRedirects = false
        connection.connectTimeout = 3000
        connection.readTimeout = 10000
        connection.setRequestProperty("Authorization", "Bearer $token")
        check(connection.responseCode == 200)
        val file = connection.inputStream.use { JogReports(context.cacheDir).saveDiagnostic(it, armedAt, csv) }
        return shareFile(context, file)
    } finally {
        connection.disconnect()
    }
}

internal fun historyShareIntent(context: Context, port: Int, token: String, id: String,
                                scenario: String, armedAt: Long, csv: Boolean): Intent {
    require(port in 1..65535 && token.isNotBlank() && Regex("([A-Z2-7]{26}|import-[a-f0-9]{64})").matches(id))
    val format = if (csv) "csv" else "json"
    val url = URL("http://127.0.0.1:$port/api/v1/reports/file?id=$id&format=$format")
    val connection = url.openConnection(Proxy.NO_PROXY) as HttpURLConnection
    try {
        connection.instanceFollowRedirects = false
        connection.connectTimeout = 3000
        connection.readTimeout = 10000
        connection.setRequestProperty("Authorization", "Bearer $token")
        check(connection.responseCode == 200)
        val file = connection.inputStream.use { JogReports(context.cacheDir).saveHistory(it, scenario, armedAt, csv) }
        return shareFile(context, file)
    } finally {
        connection.disconnect()
    }
}

private fun shareFile(context: Context, file: File): Intent {
    val uri = Uri.Builder().scheme("content").authority(context.packageName + ".reports")
        .appendPath(file.name).build()
    return Intent(Intent.ACTION_SEND).apply {
        type = reportType(file.name)
        putExtra(Intent.EXTRA_STREAM, uri)
        clipData = ClipData.newUri(context.contentResolver, file.name, uri)
        addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
    }
}

// Only the Jog manifest registers this private, read-only provider. Bluetooth
// obtains the suggested filename and byte count through OpenableColumns.
class JogReportProvider : ContentProvider() {
    override fun onCreate() = true

    private fun report(uri: Uri): File {
        val name = uri.pathSegments.singleOrNull() ?: throw FileNotFoundException()
        return JogReports(requireNotNull(context).cacheDir).resolve(name)
    }

    override fun getType(uri: Uri) = reportType(uri.lastPathSegment)

    override fun openFile(uri: Uri, mode: String): ParcelFileDescriptor {
        if (mode != "r") throw FileNotFoundException()
        return ParcelFileDescriptor.open(report(uri), ParcelFileDescriptor.MODE_READ_ONLY)
    }

    override fun query(uri: Uri, projection: Array<out String>?, selection: String?,
                       selectionArgs: Array<out String>?, sortOrder: String?): MatrixCursor {
        val file = report(uri)
        val columns = projection ?: arrayOf(OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE)
        return MatrixCursor(columns, 1).apply {
            val row = newRow()
            for (column in columns) row.add(when (column) {
                OpenableColumns.DISPLAY_NAME -> file.name
                OpenableColumns.SIZE -> file.length()
                else -> null
            })
        }
    }

    override fun insert(uri: Uri, values: ContentValues?): Uri = throw UnsupportedOperationException()
    override fun delete(uri: Uri, selection: String?, selectionArgs: Array<out String>?): Int =
        throw UnsupportedOperationException()
    override fun update(uri: Uri, values: ContentValues?, selection: String?, selectionArgs: Array<out String>?): Int =
        throw UnsupportedOperationException()
}

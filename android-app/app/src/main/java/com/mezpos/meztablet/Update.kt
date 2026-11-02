package com.mezpos.meztablet

import android.content.pm.PackageInstaller
import java.io.File
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URI
import java.net.URISyntaxException
import java.security.MessageDigest
import java.util.concurrent.TimeUnit

/*
 * The app's updates from the PC (ADR-422). The PC serves the app it was
 * built with (ADR-421): its version at GET /api/v1/app, the package at
 * /app/mez.apk. A newer one is fetched and checked before it is offered, and
 * offered only at a quiet moment the page names (window.mezQuiet(), 8a).
 */

/** Where the PC says which app it carries. */
const val APP_VERSION = "/api/v1/app"

/** Where the PC serves the package: the only path the app fetches one from. */
const val APP_PACKAGE = "/app/mez.apk"

/** The largest package fetched: a release's is about 1.5 MB. */
const val MAX_PACKAGE = 64L * 1024 * 1024

/** The largest version code Android takes (ADR-421). */
private const val MAX_CODE = 2_100_000_000L

/** The app a PC carries, as `GET /api/v1/app` says. */
data class PcApp(val version: String, val code: Long, val size: Long, val sha256: String)

private const val HTTP_OK = 200
private val VERSION = Regex("\"version\":\"([0-9A-Za-z][0-9A-Za-z.+-]{0,63})\"")
private val CODE = Regex("\"version_code\":([0-9]{1,10})[,}]")
private val SIZE = Regex("\"size\":([0-9]{1,12})[,}]")
private val SHA256 = Regex("\"sha256\":\"([0-9a-f]{64})\"")
private val PATH = Regex("\"path\":\"([^\"\\\\]{1,64})\"")

/**
 * What the PC's answer [status] and [body] to `GET /api/v1/app` says: the
 * app it carries, or null for anything else (a PC built without the app
 * answers 404 `app_not_built`). A package served from another path, or
 * larger than [MAX_PACKAGE], is no app the tablet takes.
 */
fun pcAppOf(status: Int, body: String): PcApp? {
    if (status != HTTP_OK) return null
    val version = VERSION.find(body)?.groupValues?.get(1) ?: return null
    val code = CODE.find(body)?.groupValues?.get(1)?.toLongOrNull() ?: return null
    val size = SIZE.find(body)?.groupValues?.get(1)?.toLongOrNull() ?: return null
    val sha256 = SHA256.find(body)?.groupValues?.get(1) ?: return null
    if (PATH.find(body)?.groupValues?.get(1) != APP_PACKAGE) return null
    if (code !in 1..MAX_CODE || size !in 1..MAX_PACKAGE) return null
    return PcApp(version, code, size, sha256)
}

/** Whether [app] is newer than this app, whose version code is [own]: never older. */
fun isNewer(app: PcApp, own: Long): Boolean = app.code > own

/** [path] on the PC at [pc]: its scheme, host and port, and nothing else of it. Null if [pc] is no PC's. */
fun onPc(pc: String, path: String): String? {
    if (AppPages.isOwn(pc)) return null
    val uri = try {
        URI(pc)
    } catch (e: URISyntaxException) {
        return null
    }
    val web = uri.scheme.equals("http", ignoreCase = true) || uri.scheme.equals("https", ignoreCase = true)
    if (!web || uri.host.isNullOrEmpty()) return null
    return URI(uri.scheme, null, uri.host, uri.port, path, null, null).toString()
}

/**
 * What Android read of a package file: its id, its version code, its
 * signers' SHA-256s, and the keys a package signed by one key has rotated
 * from ([lineage], that key's own included).
 */
data class Archive(val pkg: String, val code: Long, val signers: Set<String>, val lineage: Set<String> = emptySet())

/** Whether a fetched package may be offered, and if not, why. */
enum class UpdateFit {
    FITS,

    /** Android could not read it as a package, or read no signer. */
    UNREADABLE,

    /** Another app's id. */
    OTHER_APP,

    /** Not the version code the PC said. */
    OTHER_VERSION,

    /** Signed by another key, not rotated from this app's: Android would refuse it over this app (ADR-421). */
    OTHER_KEY,
}

/**
 * Whether [archive], the package fetched for [app], may be offered to this
 * app, [pkg] signed by [signers]: the same id, the version code the PC
 * said, and the same signers, or one key whose lineage holds them (a key
 * rotated, which Android takes). A tablet whose app another key signed is
 * never offered what Android would refuse.
 */
fun fitOf(archive: Archive?, app: PcApp, pkg: String, signers: Set<String>): UpdateFit = when {
    archive == null || archive.signers.isEmpty() -> UpdateFit.UNREADABLE
    archive.pkg != pkg -> UpdateFit.OTHER_APP
    archive.code != app.code -> UpdateFit.OTHER_VERSION
    signers.isEmpty() -> UpdateFit.OTHER_KEY
    archive.signers == signers || archive.lineage.containsAll(signers) -> UpdateFit.FITS
    else -> UpdateFit.OTHER_KEY
}

/** The PC is asked which app it carries when its page first shows, then every half hour. */
const val ASK_EVERY_MS = 30 * 60_000L

/** Not now is asked again after four hours, or at the next start. */
const val NOT_NOW_MS = 4 * 60 * 60_000L

/** Whether to ask the PC now, [now] on the clock it was [lastAsked] on; never asked, at once. */
fun askDue(now: Long, lastAsked: Long?): Boolean = lastAsked == null || now - lastAsked >= ASK_EVERY_MS

/** Whether to offer the update now, Not now having been chosen at [declined]. */
fun offerDue(now: Long, declined: Long?): Boolean = declined == null || now - declined >= NOT_NOW_MS

/**
 * A kiosk installs only once the page has said quiet at every ask for this
 * long (Task 8c): between services, not in a lull mid-service.
 */
const val KIOSK_QUIET_MS = 10 * 60_000L

/** A run of the page's quiet answers: since when, and the last of them. */
data class QuietRun(val since: Long, val last: Long)

/**
 * The longest gap between two asks that one run spans: four of the watch's
 * ticks. Longer, and nobody asked the page in between: the run starts again.
 */
const val QUIET_GAP_MS = 60_000L

/**
 * The run after the page's answer, [quiet], at [now]: it goes on; it starts,
 * if there was none or the last ask was too long ago to vouch for the time
 * between; or a no ends it.
 */
fun nextRun(run: QuietRun?, quiet: Boolean, now: Long): QuietRun? = when {
    !quiet -> null
    run == null || now - run.last > QUIET_GAP_MS -> QuietRun(now, now)
    else -> QuietRun(run.since, now)
}

/** Whether a kiosk installs now: the page quiet at every ask through [run], for long enough. */
fun kioskDue(now: Long, run: QuietRun?): Boolean = run != null && now - run.since >= KIOSK_QUIET_MS

/**
 * Whether Android's [status] for an install refuses that package for good
 * (not a package, signed by another key, a downgrade, blocked by a rule):
 * not fetched again this start. Anything else, as a full disk, is tried
 * again later.
 */
fun refusedFor(status: Int): Boolean = status in setOf(
    PackageInstaller.STATUS_FAILURE_INVALID,
    PackageInstaller.STATUS_FAILURE_INCOMPATIBLE,
    PackageInstaller.STATUS_FAILURE_CONFLICT,
    PackageInstaller.STATUS_FAILURE_BLOCKED,
)

/**
 * Asks the page whether this is a quiet moment for an update (ADR-422): the
 * terminal's bundle answers `mezQuiet()`. Anything but true, a page without
 * it included, is no.
 */
const val ASK_QUIET = """(function () {
  try {
    return typeof window.mezQuiet === "function" && window.mezQuiet() === true;
  } catch (e) {
    return false;
  }
})()"""

/** Whether the page's answer to [ASK_QUIET], as evaluateJavascript gives it, is yes. */
fun quietOf(answer: String?): Boolean = answer == "true"

/** The SHA-256 of [bytes], in hex: a signer's certificate, named as [Archive] names it. */
fun sha256Of(bytes: ByteArray): String = MessageDigest.getInstance("SHA-256").digest(bytes).toHex()

private fun ByteArray.toHex(): String = joinToString("") { "%02x".format(it) }

/** Fetching the package, on the caller's thread. */
object Fetch {
    /** A PC on the venue's wifi answers in milliseconds. */
    private const val CONNECT_MS = 3_000

    /** One read that waits longer than this is a PC gone. */
    private const val READ_MS = 10_000

    /** The whole of it: 1.5 MB on poor wifi is seconds, not minutes. */
    private const val WHOLE_MS = 120_000L

    private const val BUFFER = 64 * 1024

    /**
     * Fetches [url] into [into], keeping it only if it is [size] bytes whose
     * SHA-256 is [sha256]: true when kept. Nothing is left behind otherwise,
     * and no redirect is followed. Takes about two minutes at most.
     */
    fun download(url: String, size: Long, sha256: String, into: File): Boolean {
        val part = File(into.path + ".part")
        into.delete()
        val kept = try {
            fetch(url, size, sha256, part) && part.renameTo(into)
        } catch (e: IOException) {
            false
        } catch (e: URISyntaxException) {
            false
        } catch (e: IllegalArgumentException) {
            false
        }
        part.delete()
        if (!kept) into.delete()
        return kept
    }

    private fun fetch(url: String, size: Long, sha256: String, part: File): Boolean {
        val call = URI(url).toURL().openConnection() as HttpURLConnection
        call.connectTimeout = CONNECT_MS
        call.readTimeout = READ_MS
        call.useCaches = false
        call.instanceFollowRedirects = false
        try {
            if (call.responseCode != HTTP_OK) return false
            val digest = MessageDigest.getInstance("SHA-256")
            val until = System.nanoTime() + TimeUnit.MILLISECONDS.toNanos(WHOLE_MS)
            var read = 0L
            call.inputStream.use { body ->
                part.outputStream().use { out ->
                    val buffer = ByteArray(BUFFER)
                    while (true) {
                        val n = body.read(buffer)
                        if (n < 0) break
                        read += n
                        if (read > size || System.nanoTime() > until) return false
                        digest.update(buffer, 0, n)
                        out.write(buffer, 0, n)
                    }
                }
            }
            return read == size && digest.digest().toHex() == sha256
        } finally {
            call.disconnect()
        }
    }
}

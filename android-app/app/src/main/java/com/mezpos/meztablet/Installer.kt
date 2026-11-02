package com.mezpos.meztablet

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.PackageInstaller
import android.content.pm.PackageManager
import android.content.pm.SigningInfo
import android.os.Build
import androidx.core.content.ContextCompat
import androidx.core.content.IntentCompat
import androidx.core.content.pm.PackageInfoCompat
import java.io.File

/**
 * Installs a package over this app through Android's `PackageInstaller`
 * (ADR-422): the one way a device owner installs with no dialog, and for an
 * ordinary tablet the way Android asks the person to confirm. Android's
 * answers come to a receiver that only Android, through the session's
 * intent, can reach.
 */
class Installer(private val context: Context) {

    /** What Android said of a session: its id, its status, and the screen it asks to show, if it asks. */
    class Heard(val session: Int, val status: Int, val confirm: Intent?)

    private var listening: BroadcastReceiver? = null

    /** Hears Android's answers from now on, until [stop]. */
    fun listen(heard: (Heard) -> Unit) {
        if (listening != null) return
        val receiver = object : BroadcastReceiver() {
            override fun onReceive(context: Context, intent: Intent) {
                heard(
                    Heard(
                        session = intent.getIntExtra(PackageInstaller.EXTRA_SESSION_ID, -1),
                        status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE),
                        confirm = IntentCompat.getParcelableExtra(intent, Intent.EXTRA_INTENT, Intent::class.java),
                    ),
                )
            }
        }
        // Not exported: no other app may send it an intent to start.
        ContextCompat.registerReceiver(context, receiver, IntentFilter(ACTION), ContextCompat.RECEIVER_NOT_EXPORTED)
        listening = receiver
    }

    fun stop() {
        listening?.let(context::unregisterReceiver)
        listening = null
    }

    /**
     * Hands [file] to Android to install over this app, on the caller's
     * thread (it writes the package). [created] is told the session's id
     * before it is committed, so that Android's first answer finds it, and
     * says whether to commit it: no, and it is given up. Throws what Android
     * or the file throw.
     */
    fun install(file: File, created: (Int) -> Boolean) {
        val installer = context.packageManager.packageInstaller
        val params = PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL).apply {
            setAppPackageName(context.packageName)
            setSize(file.length())
        }
        val id = installer.createSession(params)
        try {
            installer.openSession(id).use { session ->
                file.inputStream().use { input ->
                    session.openWrite(PACKAGE_NAME, 0, file.length()).use { output ->
                        input.copyTo(output)
                        session.fsync(output)
                    }
                }
                if (!created(id)) {
                    installer.abandonSession(id)
                    return
                }
                // Explicit by package, and mutable: Android fills in the status.
                val answer = Intent(ACTION).setPackage(context.packageName)
                val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_MUTABLE
                session.commit(PendingIntent.getBroadcast(context, id, answer, flags).intentSender)
            }
        } catch (e: Exception) {
            installer.abandonSession(id)
            throw e
        }
    }

    /** What Android reads of [file] as a package, or null if it reads none. */
    fun archiveOf(file: File): Archive? {
        val info = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            context.packageManager.getPackageArchiveInfo(file.path, PackageManager.PackageInfoFlags.of(SIGNERS.toLong()))
        } else {
            @Suppress("DEPRECATION")
            context.packageManager.getPackageArchiveInfo(file.path, SIGNERS)
        } ?: return null
        val signing = info.signingInfo
        return Archive(info.packageName, PackageInfoCompat.getLongVersionCode(info), signersOf(signing), lineageOf(signing))
    }

    /** This app's own signers, as [Archive] names them; empty if Android says none. */
    fun ownSigners(): Set<String> {
        val info = try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
                context.packageManager.getPackageInfo(context.packageName, PackageManager.PackageInfoFlags.of(SIGNERS.toLong()))
            } else {
                @Suppress("DEPRECATION")
                context.packageManager.getPackageInfo(context.packageName, SIGNERS)
            }
        } catch (e: PackageManager.NameNotFoundException) {
            return emptySet()
        }
        return signersOf(info.signingInfo)
    }

    // The keys that sign the package now: a key rotated away from is not one.
    private fun signersOf(signing: SigningInfo?): Set<String> =
        signing?.apkContentsSigners?.map { sha256Of(it.toByteArray()) }?.toSet().orEmpty()

    // The keys a package signed by one key has rotated from, and that one.
    private fun lineageOf(signing: SigningInfo?): Set<String> {
        if (signing == null || signing.hasMultipleSigners()) return emptySet()
        return signing.signingCertificateHistory?.map { sha256Of(it.toByteArray()) }?.toSet().orEmpty()
    }

    private companion object {
        const val ACTION = "com.mezpos.meztablet.INSTALL_STATUS"
        const val PACKAGE_NAME = "mez.apk"
        const val SIGNERS = PackageManager.GET_SIGNING_CERTIFICATES
    }
}

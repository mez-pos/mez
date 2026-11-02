package com.mezpos.meztablet

import android.app.admin.DevicePolicyManager
import android.content.ActivityNotFoundException
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.util.Log

/**
 * After an update (ADR-422, Task 8c), a kiosk's mez starts itself again:
 * Android stopped it to replace it, and nobody at a kiosk is there to open
 * it. As the device owner it may start its activity from here; its lock
 * holds again there. An ordinary tablet's mez is left for its person to
 * open, as Android leaves it.
 */
class Replaced : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != Intent.ACTION_MY_PACKAGE_REPLACED) return
        val policy = context.getSystemService(DevicePolicyManager::class.java)
        if (policy?.isDeviceOwnerApp(context.packageName) != true) return
        try {
            context.startActivity(Intent(context, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
        } catch (e: ActivityNotFoundException) {
            Log.w(TAG, "mez could not start itself again after its update", e)
        }
    }

    private companion object {
        const val TAG = "mez"
    }
}

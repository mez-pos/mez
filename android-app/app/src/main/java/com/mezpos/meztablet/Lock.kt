package com.mezpos.meztablet

import android.app.admin.DeviceAdminReceiver

/*
 * The tablet locked to mez (ADR-419, ADR-420): lock task mode when the app is
 * the tablet's device owner. The lock waits for the till to show once, so
 * that Android's permission prompts and the first pairing come before it, and
 * from then on holds on every page of the app's while mez is in front. The
 * way out lifts it. Any other tablet is not asked to pin (ADR-744); one its
 * owner pinned by hand is pinned again after an update's prompt. Unless it
 * is kept on mez (ADR-750), a switch in the way out: then it is pinned as
 * mez starts, and after the way out, as every tablet once was.
 */

/** How a locked tablet is held to mez. */
enum class Locking(val id: String) {
    /** Lock task mode as the device owner: home, recents and the shade do nothing. */
    KIOSK("kiosk"),

    /** Screen pinning, by the tablet's owner: Android's own gesture unpins. */
    PINNED("pinned"),
}

/**
 * Whether to start the lock now. [owner]: the app is the device owner.
 * [engaged]: the till has shown on this tablet since it was last released.
 * [already]: locked now. [left]: lifted by the way out, until mez has gone
 * behind another app and come back. [pin]: a tablet that is not a kiosk is
 * to be pinned now ([pinDue]).
 */
fun shouldLock(owner: Boolean, engaged: Boolean, already: Boolean, left: Boolean, pin: Boolean): Boolean =
    engaged && !already && !left && (owner || pin)

/**
 * Whether a tablet that is not a kiosk is to be pinned. [restorePin]:
 * Android's update prompt needed a pin lifted, and it goes back. [keep]: the
 * tablet is kept on mez (ADR-750), and [asked]: it was asked to pin already
 * this start, so one refused, or undone by Android's own gesture, is not
 * asked over and over; the way out's own leaving asks again.
 */
fun pinDue(restorePin: Boolean, keep: Boolean, asked: Boolean): Boolean = restorePin || (keep && !asked)

/**
 * Whether Android's bars are hidden: on a kiosk, and on a tablet kept on mez
 * while it is pinned. A tablet its owner pinned by hand keeps them, as any
 * ordinary tablet does (ADR-744).
 */
fun hidesBars(locking: Locking?, keep: Boolean): Boolean =
    locking == Locking.KIOSK || (locking == Locking.PINNED && keep)

/** How the tablet is held now, or null if it is not locked. */
fun lockingOf(owner: Boolean, inLockTask: Boolean): Locking? = when {
    !inLockTask -> null
    owner -> Locking.KIOSK
    else -> Locking.PINNED
}

/** A home app on the tablet: its package, its activity, and its filter's priority. */
data class HomeApp(val pkg: String, val activity: String, val priority: Int)

/**
 * The tablet's own home app, for "Leave mez" to open: not mez, and not
 * Android's fallback, which claims a negative priority and shows only while
 * the tablet starts. Null when there is none.
 */
fun otherHome(homes: List<HomeApp>, self: String): HomeApp? =
    homes.filter { it.pkg != self && it.priority >= 0 }.maxByOrNull { it.priority }

/**
 * The app's device admin, which lets it become the tablet's device owner:
 * `adb shell dpm set-device-owner com.mezpos.meztablet/.Admin`, on a tablet
 * with no accounts (ADR-420). It holds no policy of its own; the lock is the
 * activity's.
 */
class Admin : DeviceAdminReceiver()

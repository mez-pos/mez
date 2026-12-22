package com.mezpos.meztablet

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class LockTest {

    @Test
    fun `a device owner's tablet locks once the till has shown, and stays locked`() {
        assertTrue(shouldLock(owner = true, engaged = true, already = false, left = false, pin = false))
        assertTrue("asked or not, a kiosk locks again", shouldLock(owner = true, engaged = true, already = false, left = false, pin = true))
        assertFalse("before the till first shows: Android's prompts and pairing come first", shouldLock(owner = true, engaged = false, already = false, left = false, pin = false))
        assertFalse("locked already", shouldLock(owner = true, engaged = true, already = true, left = false, pin = false))
        assertFalse("left by the way out, until mez starts again", shouldLock(owner = true, engaged = true, already = false, left = true, pin = false))
    }

    @Test
    fun `a tablet that is not a kiosk is pinned only when a pin is due`() {
        assertFalse(shouldLock(owner = false, engaged = true, already = false, left = false, pin = false))
        assertTrue(shouldLock(owner = false, engaged = true, already = false, left = false, pin = true))
        assertFalse(shouldLock(owner = false, engaged = true, already = false, left = true, pin = true))
    }

    @Test
    fun `a pin is due for a tablet kept on mez until it has been asked, and after an update`() {
        assertFalse("an ordinary tablet", pinDue(restorePin = false, keep = false, asked = false))
        assertTrue("kept on mez, as it starts", pinDue(restorePin = false, keep = true, asked = false))
        assertFalse("asked already: a pin refused or undone is not asked over and over", pinDue(restorePin = false, keep = true, asked = true))
        assertTrue("an update's prompt lifted the pin", pinDue(restorePin = true, keep = false, asked = true))
        assertTrue(shouldLock(owner = false, engaged = true, already = false, left = false, pin = pinDue(false, keep = true, asked = false)))
        assertFalse("the way out has it", shouldLock(owner = false, engaged = true, already = false, left = true, pin = pinDue(false, keep = true, asked = false)))
        assertFalse("not before the till first shows", shouldLock(owner = false, engaged = false, already = false, left = false, pin = pinDue(false, keep = true, asked = false)))
    }

    @Test
    fun `Android's bars are hidden on a kiosk and on a tablet kept on mez while pinned`() {
        assertTrue(hidesBars(Locking.KIOSK, keep = false))
        assertTrue(hidesBars(Locking.PINNED, keep = true))
        assertFalse("pinned by its owner's own hand", hidesBars(Locking.PINNED, keep = false))
        assertFalse("kept, and not pinned yet", hidesBars(null, keep = true))
        assertFalse(hidesBars(null, keep = false))
    }

    @Test
    fun `how a locked tablet is held, for its pages`() {
        assertEquals(Locking.KIOSK, lockingOf(owner = true, inLockTask = true))
        assertEquals(Locking.PINNED, lockingOf(owner = false, inLockTask = true))
        assertNull("not locked", lockingOf(owner = true, inLockTask = false))
    }

    @Test
    fun `leaving mez opens the tablet's own home app`() {
        val mez = HomeApp("com.mezpos.meztablet", "com.mezpos.meztablet.MainActivity", 0)
        val fallback = HomeApp("com.android.settings", "com.android.settings.FallbackHome", -1000)
        val pixel = HomeApp("com.google.android.apps.nexuslauncher", "com.google.android.apps.nexuslauncher.NexusLauncherActivity", 0)
        assertEquals(pixel, otherHome(listOf(mez, fallback, pixel), self = mez.pkg))
        assertNull("mez and Android's fallback alone: no home of the tablet's own", otherHome(listOf(mez, fallback), self = mez.pkg))
        val vendor = HomeApp("com.vendor.launcher", "com.vendor.launcher.Home", 10)
        assertEquals("the higher priority", vendor, otherHome(listOf(pixel, vendor), self = mez.pkg))
    }

    @Test
    fun `the pages say how the tablet is held`() {
        assertTrue(AppPages.unreachable("http://192.168.1.45:7777/", Locking.KIOSK).contains("lock=kiosk"))
        assertFalse(AppPages.unreachable("http://192.168.1.45:7777/", null).contains("lock="))
        assertTrue(AppPages.wayOutOpen("Priya", Locking.PINNED).contains("lock=pinned"))
        assertTrue(AppPages.wayOutOpen("Priya", Locking.PINNED).endsWith("#way-out-open"))
        assertTrue("the switch, off", AppPages.wayOutOpen("Priya", null, keep = false).contains("&keep=off#"))
        assertTrue("the switch, on", AppPages.wayOutOpen("Priya", Locking.PINNED, keep = true).contains("keep=on"))
        assertTrue(AppPages.wayOutOpen("Priya", Locking.PINNED, keep = true).contains("lock=pinned"))
        assertFalse("a kiosk has no switch", AppPages.wayOutOpen("Priya", Locking.KIOSK).contains("keep="))
    }

    @Test
    fun `the lock's own links`() {
        val own = AppPages.page(AppPages.UNREACHABLE)
        assertEquals(Action.WIFI, Action.of("mez-app:wifi", from = own))
        assertEquals(Action.WAY_OUT_LEAVE, Action.of("mez-app:way-out-leave", from = own))
        assertEquals(Action.WAY_OUT_RELEASE, Action.of("mez-app:way-out-release", from = own))
        assertEquals(Action.WAY_OUT_KEEP, Action.of("mez-app:way-out-keep", from = own))
        assertEquals(Action.WAY_OUT_FREE, Action.of("mez-app:way-out-free", from = own))
        assertNull("not from a page of the PC's", Action.of("mez-app:way-out-keep", from = "http://192.168.1.45:7777/"))
        assertNull("not from a page of the PC's", Action.of("mez-app:way-out-release", from = "http://192.168.1.45:7777/"))
    }
}

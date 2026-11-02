package com.mezpos.meztablet

import com.sun.net.httpserver.HttpServer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.net.InetSocketAddress

class UpdateTest {

    @get:Rule
    val folder = TemporaryFolder()

    private val digest = "ab".repeat(32)
    private val answer =
        """{"version":"v0.3.0","version_code":530,"size":1500000,"sha256":"$digest","path":"/app/mez.apk"}"""

    @Test
    fun `the PC's answer read`() {
        assertEquals(PcApp("v0.3.0", 530, 1_500_000, digest), pcAppOf(200, answer))
        assertEquals(
            "a field it does not know is let be, and the order does not matter",
            PcApp("v0.3.0-4-gabc", 7, 10, digest),
            pcAppOf(200, """{"path":"/app/mez.apk","sha256":"$digest","size":10,"version_code":7,"version":"v0.3.0-4-gabc","new":1}"""),
        )
    }

    @Test
    fun `and anything that is not an app the tablet takes refused`() {
        assertNull("a PC built without the app", pcAppOf(404, """{"error":{"code":"app_not_built"}}"""))
        assertNull("not a 200", pcAppOf(500, answer))
        assertNull("another path", pcAppOf(200, answer.replace("/app/mez.apk", "/elsewhere.apk")))
        assertNull("too large", pcAppOf(200, answer.replace("1500000", "${MAX_PACKAGE + 1}")))
        assertNull("empty", pcAppOf(200, answer.replace("1500000", "0")))
        assertNull("no code Android takes", pcAppOf(200, answer.replace("530", "0")))
        assertNull("a code too large", pcAppOf(200, answer.replace("530", "2100000001")))
        assertNull("a digest that is not one", pcAppOf(200, answer.replace(digest, "xyz")))
        assertNull("a version with a quote", pcAppOf(200, answer.replace("v0.3.0", "v0\\\"3")))
        assertNull("nothing", pcAppOf(200, ""))
    }

    @Test
    fun `only a higher version code is newer`() {
        val app = PcApp("v", 530, 1, digest)
        assertTrue(isNewer(app, own = 529))
        assertFalse("the same", isNewer(app, own = 530))
        assertFalse("older: a PC restored to an older mez", isNewer(app, own = 531))
    }

    @Test
    fun `the PC's paths, at its address only`() {
        assertEquals("http://192.168.1.20:7777/api/v1/app", onPc("http://192.168.1.20:7777/pos#code=ABCD-EFGH", APP_VERSION))
        assertEquals("http://mez.local/app/mez.apk", onPc("http://mez.local/kitchen", APP_PACKAGE))
        assertNull("the app's own page", onPc(AppPages.page("update"), APP_VERSION))
        assertNull("not the web", onPc("file:///sdcard/x", APP_VERSION))
        assertNull("nothing", onPc("", APP_VERSION))
    }

    @Test
    fun `a package offered only when Android reads it as this app's next version, signed by its key`() {
        val app = PcApp("v", 530, 1, digest)
        val ours = setOf("k1")
        val good = Archive("com.mezpos.meztablet", 530, ours)
        assertEquals(UpdateFit.FITS, fitOf(good, app, "com.mezpos.meztablet", ours))
        assertEquals(UpdateFit.UNREADABLE, fitOf(null, app, "com.mezpos.meztablet", ours))
        assertEquals(UpdateFit.UNREADABLE, fitOf(good.copy(signers = emptySet()), app, "com.mezpos.meztablet", ours))
        assertEquals(UpdateFit.OTHER_APP, fitOf(good.copy(pkg = "com.example"), app, "com.mezpos.meztablet", ours))
        assertEquals(UpdateFit.OTHER_VERSION, fitOf(good.copy(code = 531), app, "com.mezpos.meztablet", ours))
        assertEquals(UpdateFit.OTHER_KEY, fitOf(good.copy(signers = setOf("k2")), app, "com.mezpos.meztablet", ours))
        assertEquals("one more signer is another key", UpdateFit.OTHER_KEY, fitOf(good.copy(signers = setOf("k1", "k2")), app, "com.mezpos.meztablet", ours))
        assertEquals("this app's own signers unread", UpdateFit.OTHER_KEY, fitOf(good, app, "com.mezpos.meztablet", emptySet()))
        assertEquals(
            "a key rotated from this app's, which Android takes",
            UpdateFit.FITS,
            fitOf(good.copy(signers = setOf("k2"), lineage = setOf("k1", "k2")), app, "com.mezpos.meztablet", ours),
        )
        assertEquals(
            "a lineage that never held this app's key",
            UpdateFit.OTHER_KEY,
            fitOf(good.copy(signers = setOf("k3"), lineage = setOf("k2", "k3")), app, "com.mezpos.meztablet", ours),
        )
    }

    @Test
    fun `asked at once and every half hour, offered again four hours after Not now`() {
        assertTrue(askDue(now = 5, lastAsked = null))
        assertFalse(askDue(now = ASK_EVERY_MS - 1, lastAsked = 0))
        assertTrue(askDue(now = ASK_EVERY_MS, lastAsked = 0))
        assertTrue(offerDue(now = 5, declined = null))
        assertFalse(offerDue(now = NOT_NOW_MS - 1, declined = 0))
        assertTrue(offerDue(now = NOT_NOW_MS, declined = 0))
    }

    @Test
    fun `only the page's true is quiet`() {
        assertTrue(quietOf("true"))
        assertFalse(quietOf("false"))
        assertFalse("a page without mezQuiet answers false; one that failed, null", quietOf(null))
        assertFalse(quietOf("\"true\""))
    }

    @Test
    fun `a signer named by its certificate's SHA-256`() {
        assertEquals("e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", sha256Of(ByteArray(0)))
    }

    @Test
    fun `the package kept only when it is all there, as the PC said`() {
        val body = ByteArray(200_000) { (it % 251).toByte() }
        val sum = sha256Of(body)
        serving(body) { url ->
            val into = folder.root.resolve("mez-530.apk")
            assertTrue(Fetch.download(url, body.size.toLong(), sum, into))
            assertTrue(into.readBytes().contentEquals(body))

            assertFalse("another digest", Fetch.download(url, body.size.toLong(), "00".repeat(32), into))
            assertFalse("nothing left behind", into.exists())
            assertFalse("longer than said", Fetch.download(url, body.size - 1L, sum, into))
            assertFalse("shorter than said", Fetch.download(url, body.size + 1L, sum, into))
            assertFalse(into.exists())
            assertEquals("no part left either", 0, folder.root.listFiles()?.size)
        }
        serving(body, status = 404) { url ->
            assertFalse("not served", Fetch.download(url, body.size.toLong(), sum, folder.root.resolve("x.apk")))
        }
        serving(body, status = 302) { url ->
            assertFalse("a redirect is not followed", Fetch.download(url, body.size.toLong(), sum, folder.root.resolve("z.apk")))
        }
        assertFalse("nothing answers", Fetch.download("http://127.0.0.1:9/app/mez.apk", 1, sum, folder.root.resolve("y.apk")))
    }

    private fun serving(body: ByteArray, status: Int = 200, use: (String) -> Unit) {
        val server = HttpServer.create(InetSocketAddress("127.0.0.1", 0), 0)
        server.createContext("/elsewhere.apk") { exchange ->
            exchange.sendResponseHeaders(200, body.size.toLong())
            exchange.responseBody.use { it.write(body) }
        }
        server.createContext(APP_PACKAGE) { exchange ->
            if (status == 302) exchange.responseHeaders.add("Location", "/elsewhere.apk")
            exchange.sendResponseHeaders(status, if (status == 200) body.size.toLong() else -1)
            if (status == 200) exchange.responseBody.use { it.write(body) } else exchange.close()
        }
        server.start()
        try {
            use("http://127.0.0.1:${server.address.port}$APP_PACKAGE")
        } finally {
            server.stop(0)
        }
    }
}

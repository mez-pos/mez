package com.mezpos.meztablet

import org.junit.Assert.assertEquals
import org.junit.Test

class GroundTest {

    @Test
    fun `the ground a page draws on, from what the WebView hands back`() {
        // evaluateJavascript answers in JSON: a string comes quoted, nothing as null.
        val cases = listOf(
            Triple("a screen at night: the kitchen, or the till with night on", "\"ink\"", true),
            Triple("a screen on paper", "\"paper\"", false),
            Triple("a page that names no surface: the app's own pages", "\"\"", false),
            Triple("no answer at all", "null", false),
            Triple("a page gone before it answered", null, false),
            Triple("spaces around the answer", " \"ink\" ", true),
        )
        for ((name, answer, want) in cases) assertEquals(name, want, isNight(answer))
    }
}

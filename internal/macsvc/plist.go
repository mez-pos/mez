package macsvc

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"time"
)

// plist is the daemon's property list, as launchd reads it (man
// launchd.plist), for the server started as o says, its standard error kept
// in errorLog.
func plist(o Options, errorLog string) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
`)
	text(&b, "Label", Label)
	b.WriteString("\t<key>ProgramArguments</key>\n\t<array>\n")
	for _, arg := range append([]string{o.Program}, o.Arguments...) {
		fmt.Fprintf(&b, "\t\t<string>%s</string>\n", escape(arg))
	}
	b.WriteString("\t</array>\n")
	// Its group is the account's own: launchd takes the user's primary
	// group when none is named.
	text(&b, "UserName", Account)
	// A path in the settings that is not in full lands in the venue's
	// folder, not in /, where _mez may write nothing.
	text(&b, "WorkingDirectory", o.DataDir)
	// Loaded when the Mac starts, before anyone signs in (ADR-732, 4).
	flag(&b, "RunAtLoad")
	// Started again whenever it ends, ten seconds apart, for ever: a till
	// that stays down until someone walks to the Mac is the worse failure.
	flag(&b, "KeepAlive")
	fmt.Fprintf(&b, "\t<key>ExitTimeOut</key>\n\t<integer>%d</integer>\n", ExitTimeout/time.Second)
	// What the server says before its own log is open, and a crash. Its
	// standard output is left to launchd's nothing: it is the log, which
	// the server keeps in logs/ and turns over itself.
	text(&b, "StandardErrorPath", errorLog)
	b.WriteString("</dict>\n</plist>\n")
	return b.Bytes()
}

func text(b *bytes.Buffer, key, value string) {
	fmt.Fprintf(b, "\t<key>%s</key>\n\t<string>%s</string>\n", key, escape(value))
}

func flag(b *bytes.Buffer, key string) {
	fmt.Fprintf(b, "\t<key>%s</key>\n\t<true/>\n", key)
}

// escape makes s safe inside an element: a folder named "Bar & Grill" is a
// venue's, and an unescaped one is a plist launchd will not read.
func escape(s string) string {
	var b bytes.Buffer
	// EscapeText's only error is its writer's, and a Buffer's is none.
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

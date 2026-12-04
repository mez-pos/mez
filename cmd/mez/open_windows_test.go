//go:build windows

package main

import (
	"testing"
	"unsafe"
)

// TestShellExecuteInfoIsAsWindowsLaysItOut: SHELLEXECUTEINFOW is written by
// hand here, x/sys/windows having none; Windows reads cbSize and refuses a
// struct of another size (ADR-729, 4).
func TestShellExecuteInfoIsAsWindowsLaysItOut(t *testing.T) {
	want := uintptr(60) // 32-bit
	if unsafe.Sizeof(uintptr(0)) == 8 {
		want = 112
	}
	if got := unsafe.Sizeof(shellExecuteInfo{}); got != want {
		t.Errorf("shellExecuteInfo is %d bytes, want %d", got, want)
	}
	if off := unsafe.Offsetof(shellExecuteInfo{}.hProcess); off != want-unsafe.Sizeof(uintptr(0)) {
		t.Errorf("hProcess is at %d, want the last field", off)
	}
}

// TestCommandLineQuotesAsWindowsReadsIt: mez pair's arguments reach it as
// they left mez open: a profile folder with a space, a data folder ending
// in a backslash.
func TestCommandLineQuotesAsWindowsReadsIt(t *testing.T) {
	got := commandLine([]string{"pair", "-first", "-code-file", `C:\Users\Joel Lobo\AppData\Local\mez\pair-1\code`, "-data-dir", `C:\Program Data\mez\`})
	want := `pair -first -code-file "C:\Users\Joel Lobo\AppData\Local\mez\pair-1\code" -data-dir "C:\Program Data\mez\\"`
	if got != want {
		t.Errorf("commandLine =\n %s\nwant\n %s", got, want)
	}
	if got := commandLine([]string{"-data-dir", `I:\data\`}); got != `-data-dir I:\data\` {
		t.Errorf("a path with no space = %s", got)
	}
}

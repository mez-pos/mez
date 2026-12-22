//go:build windows

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/winsvc"
)

var kernel32 = windows.NewLazySystemDLL("kernel32.dll")

// ownConsole reports whether this process is the only one on its console:
// what a double-click in Explorer gives it, where a terminal's command line
// shares the terminal's. No console at all (a service, a scheduled task) is
// not a double-click.
func ownConsole() bool {
	proc := kernel32.NewProc("GetConsoleProcessList")
	if proc.Find() != nil {
		return false
	}
	var ids [2]uint32
	n, _, _ := proc.Call(uintptr(unsafe.Pointer(&ids[0])), uintptr(len(ids)))
	return n == 1
}

// noConsole reports whether this process has no console at all: a
// shortcut's, once it has been let go of. Nothing it prints is seen, so
// "mez open" shows its failures in a box (ADR-731).
func noConsole() bool {
	proc := kernel32.NewProc("GetConsoleProcessList")
	if proc.Find() != nil {
		return false
	}
	var ids [1]uint32
	n, _, _ := proc.Call(uintptr(unsafe.Pointer(&ids[0])), uintptr(len(ids)))
	return n == 0
}

// freeConsole lets go of the console window this process was given, so
// that a shortcut does not leave a black box on the screen.
func freeConsole() {
	proc := kernel32.NewProc("FreeConsole")
	if proc.Find() == nil {
		_, _, _ = proc.Call()
	}
}

// alertBox shows text in a box the person must dismiss.
func alertBox(text string) {
	caption, _ := windows.UTF16PtrFromString("mez")
	body, _ := windows.UTF16PtrFromString(text)
	_, _ = windows.MessageBox(0, body, caption, windows.MB_OK|windows.MB_ICONWARNING|windows.MB_SETFOREGROUND|windows.MB_TOPMOST)
}

// browserPaths is where Edge, which every Windows 10 and 11 has, and then
// Chrome are found: the installer's own order, which these replace
// (ADR-366).
func browserPaths() []string {
	pf64, pf32, local := os.Getenv("ProgramW6432"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")
	if pf64 == "" {
		pf64 = os.Getenv("ProgramFiles")
	}
	var paths []string
	for _, dir := range []string{pf32, pf64} {
		if dir != "" {
			paths = append(paths, filepath.Join(dir, "Microsoft", "Edge", "Application", "msedge.exe"))
		}
	}
	for _, dir := range []string{pf64, pf32, local} {
		if dir != "" {
			paths = append(paths, filepath.Join(dir, "Google", "Chrome", "Application", "chrome.exe"))
		}
	}
	return paths
}

// openBrowser opens the till at url as an app: a window of its own with no
// address bar or tabs (ADR-272). Full screen is the browser's kiosk mode.
// With neither browser the address is handed to Windows, which opens it in
// whatever the person uses.
func openBrowser(url string, fullscreen bool) error {
	for _, path := range browserPaths() {
		if _, err := os.Stat(path); err != nil {
			continue
		}
		args := []string{"--app=" + url, "--start-maximized"}
		if fullscreen {
			args = []string{"--app=" + url, "--kiosk"}
			if filepath.Base(path) == "msedge.exe" {
				args = append(args, "--edge-kiosk-type=fullscreen")
			}
		}
		cmd := exec.Command(path, args...)
		cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
		if err := cmd.Start(); err != nil {
			continue
		}
		_ = cmd.Process.Release()
		return nil
	}
	verb, _ := windows.UTF16PtrFromString("open")
	file, _ := windows.UTF16PtrFromString(url)
	return windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL)
}

// elevateServiceStart runs "mez service start" as an administrator, which
// asks the person. Saying no is an error.
func elevateServiceStart() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(exe)
	args, _ := windows.UTF16PtrFromString("service start")
	return windows.ShellExecute(0, verb, file, args, nil, windows.SW_HIDE)
}

// shellExecuteInfo is SHELLEXECUTEINFOW, which x/sys/windows does not have:
// Go lays these fields out as C does, 112 bytes on 64-bit Windows.
type shellExecuteInfo struct {
	cbSize       uint32
	fMask        uint32
	hwnd         windows.Handle
	lpVerb       *uint16
	lpFile       *uint16
	lpParameters *uint16
	lpDirectory  *uint16
	nShow        int32
	hInstApp     windows.Handle
	lpIDList     uintptr
	lpClass      *uint16
	hkeyClass    windows.Handle
	dwHotKey     uint32
	hIcon        windows.Handle // a union with hMonitor
	hProcess     windows.Handle
}

const (
	seeMaskNoCloseProcess = 0x00000040 // hProcess is kept, to be waited on
	seeMaskNoAsync        = 0x00000100 // the call returns once the launch is done
)

var procShellExecuteEx = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

// commandLine is args as one command line, each quoted as Windows reads it back.
func commandLine(args []string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = windows.EscapeArg(a)
	}
	return strings.Join(quoted, " ")
}

// elevatePair runs "mez" with args as an administrator, which asks the
// person: `mez pair` for this computer, for a venue nothing has paired with
// (ADR-729, 4). It answers once the person has, with the process it started,
// so the till stops waiting when it ends; saying no is an error
// (ERROR_CANCELLED).
func elevatePair(args []string) (elevated, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(exe)
	params, _ := windows.UTF16PtrFromString(commandLine(args))
	info := shellExecuteInfo{
		fMask: seeMaskNoCloseProcess | seeMaskNoAsync, lpVerb: verb, lpFile: file, lpParameters: params, nShow: windows.SW_HIDE,
	}
	info.cbSize = uint32(unsafe.Sizeof(info))
	if ok, _, err := procShellExecuteEx.Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		return nil, err
	}
	if info.hProcess == 0 {
		return nil, errors.New("mez pair was started, and no process came back from Windows to wait on")
	}
	return process{info.hProcess}, nil
}

// process is a started process, by its handle.
type process struct{ h windows.Handle }

// Ended reports whether the process has ended, and its exit code if so.
func (p process) Ended() (int, bool) {
	if ev, err := windows.WaitForSingleObject(p.h, 0); err != nil || ev != windows.WAIT_OBJECT_0 {
		return 0, false
	}
	var code uint32
	if err := windows.GetExitCodeProcess(p.h, &code); err != nil {
		return -1, true
	}
	return int(code), true
}

// Close lets go of the handle.
func (p process) Close() { _ = windows.CloseHandle(p.h) }

// doubleClicked is what "mez" with no arguments does when it was started by
// a double-click rather than from a terminal (ADR-366). With the service
// installed, the till is opened through it, as the shortcut does: a second
// server could not take the port, and the person wanted the till. Without
// it the server runs here, with no window, and the till is opened, or the
// setup link where there is no venue yet (ADR-745); a click after that opens
// the till of the one running, waiting for it if it is still starting. A
// failure is said in a box: there is no console to say it in.
func doubleClicked() (handled bool, err error) {
	if !ownConsole() {
		return false, nil
	}
	freeConsole()
	svc, err := winsvc.New(winsvc.Options{})
	if err == nil {
		if status, e := svc.Status(); e == nil && status != winsvc.StatusNotInstalled {
			return true, runOpen(nil, io.Discard)
		}
	}
	running := func() bool {
		cfg, err := config.LoadArgs(nil)
		if err != nil {
			return false
		}
		base, err := localURL(cfg.ListenAddr)
		return err == nil && serverHealthy(base)
	}
	if running() {
		return true, runOpen(nil, io.Discard)
	}
	err = runUntilStopped(context.Background(), nil, runOptions{stdout: io.Discard, openTill: openTillWindow})
	if holderAnswers(err, running, time.Sleep) {
		return true, runOpen(nil, io.Discard)
	}
	if err != nil {
		alertBox(err.Error())
	}
	return true, err
}

// openTillWindow opens the till at url beside the server. On its own: the
// box said when no browser opens waits for the person, and the server must
// not.
func openTillWindow(url string) {
	go func() {
		if err := openBrowser(url, false); err != nil {
			alertBox("mez is running. Open it in your browser at:\n\n" + url)
		}
	}()
}

// hideOwnConsole lets go of a console nobody is reading: the one a
// shortcut gave "mez open".
func hideOwnConsole() {
	if ownConsole() {
		freeConsole()
	}
}

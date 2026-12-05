package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/config"
)

// command is one of the words mez takes before its flags. commandList is
// the one list of them: main dispatches from it and help prints it, so a
// command cannot be served and left out of -h, as unlock, reset-pin and
// open were (ES-5).
type command struct {
	name    string
	summary string
	run     func(args []string, stdout io.Writer) error
}

// commandList is a function, not a variable, because help is in it and
// help prints it.
func commandList() []command {
	return []command{
		{"setup", "create the venue, its owner and the first pairing code", runSetup},
		{"setup-link", "print the address that opens the setup wizard on this machine", runSetupLink},
		{"pair", "make a pairing code for one more device", runPair},
		{"unlock", "list who and what wrong PINs have locked, or clear one", runUnlock},
		{"reset-pin", "give a person a new PIN, or list everyone's ids", runResetPIN},
		{"table-codes", "list each table's code for guest ordering, making any that are missing", runTableCodes},
		{"restore", "bring a venue back from its backup, into a data directory with no venue in it", runRestore},
		{"go-back", "put back the copy of the venue's database from before an upgrade", runGoBack},
		{"mirror", "open the back office over a copy of a venue's backup, to read", runMirror},
		{"service", "run as a service that starts with Windows or the Mac: install, uninstall, start, stop, status", runService},
		{"open", "open the till in a window on this computer, starting mez on Windows if it is not running", runOpen},
		{"version", "say which build this is", runVersion},
		{"help", "this list; help COMMAND for one command's flags", runHelp},
	}
}

// testPrintSummary is the printer test's line in help. It is a flag, not a
// word (`mez --test-print ADDRESS`), so it is not in commandList.
const testPrintSummary = "print a test page on a receipt printer, with no venue needed"

func findCommand(name string) (command, bool) {
	for _, c := range commandList() {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}

func commandNames() []string {
	var names []string
	for _, c := range commandList() {
		names = append(names, c.name)
	}
	return names
}

// isVersionFlag is `mez -version` and `mez --version`, which people type
// from habit and which once printed the whole usage as a log line.
func isVersionFlag(arg string) bool { return arg == "-version" || arg == "--version" }

// writeHelp is `mez help` and `mez -h`: every command, then every server
// flag with its default.
func writeHelp(out io.Writer) {
	fmt.Fprintf(out, "mez %s: the point of sale for a cafe, bar or small restaurant, served from this computer.\n\n", buildInfo().Version)
	fmt.Fprint(out, "Usage:\n"+
		"  mez [flags]           serve the venue: the till, the kitchen, the back office and the guests' pages\n"+
		"  mez COMMAND [flags]   do one thing at this machine, then stop\n"+
		"  mez help COMMAND      a command's own flags, the same as mez COMMAND -h\n\n"+
		"Commands:\n")
	const testPrint = "--test-print ADDRESS"
	width := len(testPrint)
	for _, c := range commandList() {
		fmt.Fprintf(out, "  %-*s  %s\n", width, c.name, c.summary)
	}
	fmt.Fprintf(out, "  %-*s  %s\n\n", width, testPrint, testPrintSummary)
	fmt.Fprintf(out, "Flags, for serving. Each can be a line of %s beside mez instead (data_dir = \"D:/mez-data\"),\n"+
		"or a variable in the environment (MEZ_DATA_DIR); a flag wins over both.\n%s", config.FileName, config.Usage())
}

// runHelp is `mez help`, or `mez help COMMAND`, which is that command's -h.
// It returns flag.ErrHelp, as -h does, so main treats both alike.
func runHelp(args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "-help" || args[0] == "--help" {
		writeHelp(stdout)
		return flag.ErrHelp
	}
	if len(args) > 1 {
		return &usageError{command: "mez", problem: "help takes one command at a time, not " + quoted(args[1]) + " as well"}
	}
	name := strings.TrimLeft(args[0], "-")
	switch name {
	case "test-print":
		_, err := parseTestPrintFlags([]string{"-h"}, stdout)
		return err
	case "help":
		writeHelp(stdout)
		return flag.ErrHelp
	}
	c, ok := findCommand(name)
	if !ok {
		usage := &usageError{command: "mez", problem: "there is no command " + quoted(args[0])}
		if guess := closest(name, append(commandNames(), "test-print")); guess != "" {
			usage.suggest = "mez help " + guess
		}
		return usage
	}
	return c.run([]string{"-h"}, stdout)
}

// buildLines is what `mez version` says.
type buildLines struct {
	version, commit, date string
}

func (b buildLines) write(out io.Writer) {
	fmt.Fprintf(out, "mez %s\n", b.version)
	switch {
	case b.commit != "" && b.date != "":
		fmt.Fprintf(out, "commit %s, built %s\n", b.commit, b.date)
	case b.commit != "":
		fmt.Fprintf(out, "commit %s\n", b.commit)
	case b.date != "":
		fmt.Fprintf(out, "built %s\n", b.date)
	}
	fmt.Fprintf(out, "%s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

// runVersion is `mez version`: the build, its commit and date, and the Go
// it was built with, the lines an owner reads out when asked what they run.
func runVersion(args []string, stdout io.Writer) error {
	set := flag.NewFlagSet("mez version", flag.ContinueOnError)
	set.SetOutput(stdout)
	set.Usage = func() { fmt.Fprintln(stdout, "mez version: say which build this is. It takes no flags.") }
	if err := parseCommandFlags(set, args); err != nil {
		var usage *usageError
		if errors.As(err, &usage) {
			usage.usage, usage.help = "mez version", "mez help"
			if set.NArg() > 0 {
				usage.problem = "unexpected argument " + quoted(set.Arg(0)) + ": it takes nothing after it"
			}
		}
		return err
	}
	info := buildInfo()
	buildLines{version: info.Version, commit: info.Commit, date: info.BuildDate}.write(stdout)
	return nil
}

// usageError is a command line that cannot be read: a flag the command does
// not have, one with no value, a word it does not take. It is a typo, not a
// failure, so main says it in two plain lines on stderr and exits 2, and
// does not log it with the whole usage inside, as one escaped line about
// 2,000 characters long (ES-5).
type usageError struct {
	// command is how it was called: "mez", "mez setup".
	command string
	// problem is what is wrong, in words: "there is no flag -bogus".
	problem string
	// suggest is what was probably meant, or "": "mez version", "-data-dir".
	suggest string
	// usage is the command's short form, and help what lists its flags;
	// each is worked out from command when it is "".
	usage, help string
}

func (e *usageError) Error() string {
	return strings.TrimPrefix(e.command+": ", "mez ") + e.problem
}

// write is the two lines: what is wrong, then the short usage.
func (e *usageError) write(out io.Writer) {
	fmt.Fprintf(out, "%s: %s", e.command, sentence(e.problem))
	if e.suggest != "" {
		fmt.Fprintf(out, " Did you mean %s?", e.suggest)
	}
	fmt.Fprintln(out)
	usage, help := e.usage, e.help
	if usage == "" {
		usage = e.command + " [flags]"
		if e.command == "mez" {
			usage = "mez [flags], or mez COMMAND [flags]"
		}
	}
	if help == "" {
		help = e.command + " -h"
		if e.command == "mez" {
			help = "mez help"
		}
	}
	what := "its flags"
	if help == "mez help" {
		what = "the commands and the flags"
	}
	fmt.Fprintf(out, "Usage: %s. Run %s for %s.\n", usage, quoted(help), what)
}

// refusal is a command declining what it was asked, for a reason the person
// at the terminal can act on: the venue is made already, say. It is not a
// typo, so no usage follows it, and not a failure to log, with its words
// escaped inside a line about something else: main says it as one plain
// line and exits 1.
type refusal struct {
	// command is how it was called: "mez setup".
	command string
	// reason is what stands in the way and what to do, as a sentence.
	reason string
	// err is what it is, for errors.Is: ErrAlreadySetUp.
	err error
}

func (e *refusal) Error() string {
	return strings.TrimPrefix(e.command+": ", "mez ") + e.reason
}

func (e *refusal) Unwrap() error { return e.err }

// parseCommandFlags parses a command's flags, as every command does first.
// -h prints the command's usage, defaults and all, and returns flag.ErrHelp;
// a flag it does not have, or a word left over, is a usageError, with
// nothing printed: the flag package would print the whole usage, and main
// says it shorter.
func parseCommandFlags(set *flag.FlagSet, args []string) error {
	usage, out := set.Usage, set.Output()
	set.Usage = func() {}
	set.SetOutput(io.Discard)
	err := set.Parse(args)
	set.Usage = usage
	set.SetOutput(out)

	switch {
	case errors.Is(err, flag.ErrHelp):
		set.Usage()
		return flag.ErrHelp
	case err != nil:
		problem, suggest := flagProblem(err, flagNamesOf(set))
		return &usageError{command: set.Name(), problem: problem, suggest: suggest}
	case set.NArg() > 0:
		if name, ok := switchBefore(set, args); ok && isBoolWord(set.Arg(0)) {
			return &usageError{command: set.Name(), problem: fmt.Sprintf("-%s is a switch and takes no value: give it alone, or as -%s=%s", name, name, set.Arg(0))}
		}
		return &usageError{command: set.Name(), problem: "unexpected argument " + quoted(set.Arg(0)) + ": it takes only flags"}
	}
	return nil
}

// switchBefore is the switch (a bool flag) just before the first word the
// flags left over, as in `-demo-menu true`, where the flag package takes
// the switch as on and stops at its value.
func switchBefore(set *flag.FlagSet, args []string) (string, bool) {
	at := len(args) - set.NArg()
	if at < 1 {
		return "", false
	}
	before := args[at-1]
	if !strings.HasPrefix(before, "-") || strings.Contains(before, "=") {
		return "", false
	}
	f := set.Lookup(strings.TrimLeft(before, "-"))
	if f == nil {
		return "", false
	}
	b, ok := f.Value.(interface{ IsBoolFlag() bool })
	return f.Name, ok && b.IsBoolFlag()
}

func isBoolWord(s string) bool {
	_, err := strconv.ParseBool(s)
	return err == nil
}

// quoted puts a word in quotes as the person typed it. %q would double
// every backslash, and a Windows path would be said as D:\\mez-data.
func quoted(s string) string { return `"` + s + `"` }

// shellWord is an argument as it would be typed again: in quotes when it
// holds a space.
func shellWord(s string) string {
	if strings.ContainsAny(s, " \t") {
		return quoted(s)
	}
	return s
}

func flagNamesOf(set *flag.FlagSet) []string {
	var names []string
	set.VisitAll(func(f *flag.Flag) { names = append(names, f.Name) })
	return names
}

// flagProblem is the flag package's complaint in plainer words, and the
// flag probably meant when one was misspelt.
func flagProblem(err error, known []string) (problem, suggest string) {
	msg := err.Error()
	if name, ok := strings.CutPrefix(msg, "flag provided but not defined: "); ok {
		if guess := closest(strings.TrimLeft(name, "-"), known); guess != "" {
			suggest = "-" + guess
		}
		return "there is no flag " + name, suggest
	}
	if name, ok := strings.CutPrefix(msg, "flag needs an argument: "); ok {
		return name + " needs a value after it", ""
	}
	return msg, ""
}

// serverUsageError is the words for a command line the server cannot read.
// args is the whole command line after "mez", to say where the trouble is.
func serverUsageError(err *config.FlagError, args []string) *usageError {
	usage := &usageError{command: "mez"}
	if len(err.Rest) == 0 {
		// -version and -help are the server's too, in main: a misspelling
		// of either is pointed at the command.
		problem, suggest := flagProblem(err.Err, append(config.FlagNames(), "version", "help"))
		if suggest == "-version" || suggest == "-help" {
			suggest = "mez " + strings.TrimPrefix(suggest, "-")
		}
		usage.problem, usage.suggest = problem, suggest
		return usage
	}
	word := err.Rest[0]
	// The flags before the word, without the -- that may end them.
	before := slices.DeleteFunc(slices.Clone(args[:len(args)-len(err.Rest)]), func(a string) bool { return a == "--" })
	switch {
	case len(before) == 0:
		usage.problem = "there is no command " + quoted(word)
		switch guess := closest(word, append(commandNames(), "test-print")); guess {
		case "":
		case "test-print":
			usage.suggest = "mez --test-print ADDRESS"
		default:
			usage.suggest = "mez " + guess
		}
	case slices.Contains(commandNames(), word):
		line := []string{"mez", word}
		for _, a := range slices.Concat(before, err.Rest[1:]) {
			line = append(line, shellWord(a))
		}
		usage.problem = quoted(word) + " comes after the flags: a command goes first, as in " + strings.Join(line, " ")
	default:
		usage.problem = quoted(word) + " is not a flag: a value with a space in it goes in quotes"
	}
	return usage
}

// exitCode is what main does with what a command or the server returned:
// nothing to say for success or for -h, two plain lines for a usage error,
// one for a refusal, and the error logged, as it always was, for a failure.
func exitCode(err error, stderr io.Writer, logFailure func(error)) int {
	var usage *usageError
	var refused *refusal
	var file *config.FileError
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return 0
	case errors.As(err, &usage):
		usage.write(stderr)
		return 2
	case errors.As(err, &refused):
		fmt.Fprintf(stderr, "%s: %s\n", refused.command, sentence(refused.reason))
		return 1
	case errors.As(err, &file):
		// Said as it is: in a log line its advice on a path would come
		// out with every backslash doubled (ES-6). What the command said
		// before it stays, so an install refused says it was the install.
		where := file.Path
		if file.Line > 0 {
			where = fmt.Sprintf("%s, line %d", file.Path, file.Line)
		}
		before := strings.TrimSuffix(err.Error(), file.Error())
		fmt.Fprintf(stderr, "mez: %s%s: %s\n", before, where, sentence(file.Err.Error()))
		return 1
	default:
		logFailure(err)
		return 1
	}
}

// sentence ends s with a full stop, unless it ends in one already, or in a
// question.
func sentence(s string) string {
	if strings.HasSuffix(s, ".") || strings.HasSuffix(s, "?") || strings.HasSuffix(s, "!") {
		return s
	}
	return s + "."
}

// closest is the name word was most likely meant to be, or "" when none is
// near: at most two letters added, dropped, changed or swapped, and fewer
// than the word has.
func closest(word string, names []string) string {
	const most = 2
	best, bestAt := "", most+1
	for _, name := range names {
		d := editDistance(word, name)
		if d < bestAt && d < utf8.RuneCountInString(word) {
			best, bestAt = name, d
		}
	}
	return best
}

// editDistance counts the letters added, dropped, changed or swapped with
// the one beside it that turn a into b (the optimal string alignment
// distance), so that "versoin" is one from "version", not two.
func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	d := make([][]int, len(ra)+1)
	for i := range d {
		d[i] = make([]int, len(rb)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(ra); i++ {
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(ra)][len(rb)]
}

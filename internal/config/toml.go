package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// maxFileSize is more than any config.toml holds. A file past it is not the
// configuration, and it is not read whole into memory to find that out.
const maxFileSize = 1 << 20

// setting is one key = value line of the file.
type setting struct {
	key, value string
	line       int
}

// lineError is a refusal of one line of the file, kept apart from its line
// so that readFile can hand both on in a FileError.
type lineError struct {
	line int
	err  error
}

func (e *lineError) Error() string { return fmt.Sprintf("line %d: %v", e.line, e.err) }

func (e *lineError) Unwrap() error { return e.err }

func atLine(line int, format string, a ...any) error {
	return &lineError{line: line, err: fmt.Errorf(format, a...)}
}

// readSettings reads the file's settings, each with its line.
//
// It is hand-written rather than a dependency. The whole configuration is a
// short list of scalar settings; adding a TOML library would mean an ADR and a
// supply-chain surface for a cafe owner's antivirus to object to, and the cost
// of not supporting tables and arrays is a clearer error message rather than a
// missing feature. See ADR-018.
//
// The file is an owner's, written in Notepad on the computer under the
// counter, and read by nothing but mez, so it is read as they write it
// (ADR-614): a Windows path in double quotes keeps its backslashes, single
// quotes are TOML's literal strings, and a file saved with a byte order mark,
// or as UTF-16, is read.
//
// Everything it refuses - tables, arrays, inline tables, strings over more
// than one line, duplicate keys - is refused loudly, with a line number and
// what to write instead. Silence is the one behaviour a config parser must
// not have: a setting that does not apply is worse than a file that does not
// load.
func readSettings(r io.Reader) ([]setting, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("reading lines: %w", err)
	}
	if len(data) > maxFileSize {
		return nil, fmt.Errorf("it is over %d KB, far more than any configuration: is it the right file?", maxFileSize>>10)
	}
	text, err := decodeText(data)
	if err != nil {
		return nil, err
	}

	var settings []setting
	seen := make(map[string]bool)
	// Split, not scanned: the file is in memory already, and a scanner's
	// line limit would refuse a long line with no line number.
	for i, raw := range strings.Split(text, "\n") {
		line := i + 1
		if !utf8.ValidString(raw) {
			return nil, atLine(line, "it is not UTF-8 text: %s", saveAsUTF8)
		}
		text := strings.TrimSpace(raw)
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		if strings.HasPrefix(text, "[") {
			section, _, _ := strings.Cut(text, "#")
			return nil, atLine(line, "tables are not supported, this config is a flat list of key = value: take the %s line out", strings.TrimSpace(section))
		}

		name, rest, ok := strings.Cut(text, "=")
		if !ok {
			return nil, atLine(line, "want key = value, got %q", text)
		}
		name = strings.TrimSpace(name)
		if err := validKeyName(name); err != nil {
			return nil, atLine(line, "%w", err)
		}
		if seen[name] {
			return nil, atLine(line, "duplicate key %q: a setting is given once", name)
		}
		seen[name] = true

		value, err := parseValue(strings.TrimSpace(rest))
		if err != nil {
			return nil, atLine(line, "%s: %w", name, err)
		}
		settings = append(settings, setting{key: name, value: value, line: line})
	}
	return settings, nil
}

// saveAsUTF8 is how to fix a file in a text encoding mez does not read.
const saveAsUTF8 = "save it as UTF-8 (in Notepad: File, Save as, Encoding UTF-8)"

// decodeText is the file's bytes as text. TOML is UTF-8; Notepad may put a
// byte order mark before it, and PowerShell 5's Out-File and > write UTF-16
// with one, so both are read. UTF-16 with no mark is refused: it cannot be
// told apart for certain, and read as UTF-8 it is a first key full of NULs.
// No text holds a NUL, whatever its mark said, so one is refused too.
func decodeText(data []byte) (string, error) {
	var text string
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		text = string(data[3:])
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE, 0x00, 0x00}), bytes.HasPrefix(data, []byte{0x00, 0x00, 0xFE, 0xFF}):
		return "", fmt.Errorf("it is UTF-32: %s", saveAsUTF8)
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		decoded, err := decodeUTF16(data[2:], false)
		if err != nil {
			return "", err
		}
		text = decoded
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		decoded, err := decodeUTF16(data[2:], true)
		if err != nil {
			return "", err
		}
		text = decoded
	default:
		text = string(data)
	}
	if before, _, found := strings.Cut(text, "\x00"); found {
		line := 1 + strings.Count(before, "\n")
		return "", atLine(line, "it has a NUL byte, which no text has: it was saved in an encoding mez does not read, UTF-16 with no mark perhaps: %s", saveAsUTF8)
	}
	return text, nil
}

func decodeUTF16(data []byte, bigEndian bool) (string, error) {
	if len(data)%2 != 0 {
		return "", fmt.Errorf("it is UTF-16 with a byte missing at its end: %s", saveAsUTF8)
	}
	units := make([]uint16, len(data)/2)
	for i := range units {
		hi, lo := data[2*i+1], data[2*i]
		if bigEndian {
			hi, lo = lo, hi
		}
		units[i] = uint16(hi)<<8 | uint16(lo)
	}
	return string(utf16.Decode(units)), nil
}

func validKeyName(name string) error {
	if name == "" {
		return errors.New("empty key")
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '_', r == '-':
		default:
			return fmt.Errorf("key %q: only letters, digits, underscore and dash are allowed", name)
		}
	}
	return nil
}

// parseValue reads one right-hand side. Every setting is a string by the time
// it reaches the caller, so numbers and booleans need no conversion here: build
// is the one place that decides what a value means.
func parseValue(v string) (string, error) {
	if v == "" {
		return "", errors.New("missing value")
	}
	switch v[0] {
	case '\'':
		return parseLiteral(v)
	case '[', '{':
		return "", errors.New("arrays and inline tables are not supported: give the setting one value")
	case '"':
		return parseBasic(v)
	}

	// A bare value. A # here starts a comment: no unquoted setting this config
	// holds can legitimately contain one.
	if i := strings.IndexByte(v, '#'); i >= 0 {
		v = v[:i]
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return "", errors.New("missing value")
	}
	if strings.ContainsAny(v, "[]{}") {
		return "", errors.New("arrays and inline tables are not supported: give the setting one value")
	}
	return v, nil
}

// parseBasic reads a double-quoted value. Only \" (a quote) and \\ (one
// backslash) are escapes; every other backslash is itself (ADR-614). TOML
// would read "D:\temp\new" with a TAB and a newline in it and refuse
// "D:\mez-data" outright, and no setting here can hold a TAB, a newline or
// any other character an escape makes, so nothing a setting means is lost.
// A path written TOML's way, "C:\\ProgramData\\mez", is read as TOML reads it.
func parseBasic(v string) (string, error) {
	if strings.HasPrefix(v, `"""`) {
		return "", errors.New(`a value is on one line: """ strings over several lines are not supported`)
	}
	var b strings.Builder
	end := -1
	for i := 1; i < len(v) && end < 0; i++ {
		switch {
		case v[i] == '\\' && i+1 < len(v) && (v[i+1] == '"' || v[i+1] == '\\'):
			b.WriteByte(v[i+1])
			i++
		case v[i] == '"':
			end = i
		default:
			b.WriteByte(v[i])
		}
	}
	if end < 0 {
		// "D:\mez\" is the likeliest way to get here: its \" is a quote
		// in the value, and the value goes on to the end of the line. It
		// is that when nothing but a comment follows the \".
		at := strings.LastIndex(v, `\"`)
		if after := strings.TrimSpace(v[max(at, 0)+2:]); at > 0 && (after == "" || strings.HasPrefix(after, "#")) {
			path := v[1:at]
			if strings.HasPrefix(path, `\\`) {
				return "", fmt.Errorf(`the value has no closing ": the backslash before its last quote keeps that quote in the value: write it in single quotes, '%s\'`, path)
			}
			return "", fmt.Errorf(`the value has no closing ": the backslash before its last quote keeps that quote in the value: leave the last backslash off ("%s") or use single quotes ('%s\')`, path, path)
		}
		return "", errors.New(`the value has no closing "`)
	}
	s := b.String()
	// A network path typed as it is in Explorer, "\\nas\mez", has its first
	// two backslashes read as one, which names a folder at the root of this
	// drive: refused, not read as something else.
	if strings.HasPrefix(v[1:], `\\`) && strings.HasPrefix(s, `\`) && !strings.HasPrefix(s, `\\`) {
		return "", fmt.Errorf(`in double quotes \\ is one backslash, so this would be read as %s: for a network path, write it in single quotes, '%s'`, s, v[1:end])
	}
	if err := afterValue(v[end+1:]); err != nil {
		return "", err
	}
	return s, nil
}

// parseLiteral reads a single-quoted value: TOML's literal string, every
// character as it is, with no escapes.
func parseLiteral(v string) (string, error) {
	if strings.HasPrefix(v, "'''") {
		return "", errors.New("a value is on one line: ''' strings over several lines are not supported")
	}
	end := strings.IndexByte(v[1:], '\'')
	if end < 0 {
		return "", errors.New("the value has no closing '")
	}
	if err := afterValue(v[end+2:]); err != nil {
		return "", err
	}
	return v[1 : end+1], nil
}

// afterValue is what may follow a quoted value: nothing, or a comment.
func afterValue(tail string) error {
	if tail = strings.TrimSpace(tail); tail != "" && !strings.HasPrefix(tail, "#") {
		return fmt.Errorf("unexpected text after value: %q; a comment starts with #", tail)
	}
	return nil
}

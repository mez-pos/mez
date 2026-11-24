package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// PIN length bounds. Four digits is what staff will choose; eight is the most
// anyone types with a queue watching.
const (
	MinPINLength = 4
	MaxPINLength = 8
)

// MinPowerfulPINLength is the shortest PIN for a role that manages staff,
// devices or settings (ADR-260). Whoever holds one can add a person, pair a
// device or change the tax, so their PIN is worth a hundred times the
// guessing a cashier's is: with the lockouts, months rather than days.
const MinPowerfulPINLength = 6

// powerfulPermissions are what make a role's PIN need MinPowerfulPINLength.
var powerfulPermissions = []Permission{PermStaffManage, PermDeviceManage, PermSettingsEdit}

// argonParams are Argon2id's cost settings. They are written into every hash,
// so raising them later affects new PINs only and old ones still verify.
type argonParams struct {
	memoryKiB uint32
	time      uint32
	threads   uint8
}

// pinParams is OWASP's minimum for Argon2id: 19 MiB, two passes, one lane.
// On a two-core venue PC that is tens of milliseconds, which is invisible at
// a PIN pad, and enough to make a stolen database's four-digit PINs cost
// something to recover rather than nothing.
var pinParams = argonParams{memoryKiB: 19 * 1024, time: 2, threads: 1}

const (
	saltBytes = 16
	keyBytes  = 32
)

var (
	// ErrPINFormat means a PIN that is not 4 to 8 digits.
	ErrPINFormat = fmt.Errorf("a PIN is %d to %d digits", MinPINLength, MaxPINLength)

	// ErrPINTooShortForRole means a PIN of the right form that is too short
	// for a role that manages staff, devices or settings.
	ErrPINTooShortForRole = fmt.Errorf("a PIN for a role that manages staff, devices or settings is %d to %d digits",
		MinPowerfulPINLength, MaxPINLength)

	// ErrPINWeak means a PIN of the right form and length that is one digit
	// repeated or a run (EB-10): the first ones tried at a till by someone
	// who does not work there, which the lockouts would let through first.
	ErrPINWeak = errors.New("one digit repeated, or a run such as 1234, is the first PIN anyone tries: choose another")

	// errHashFormat means a stored hash this package cannot read.
	errHashFormat = errors.New("auth: stored PIN hash is not an argon2id hash")
)

// checkPIN refuses anything but 4 to 8 ASCII digits.
func checkPIN(pin string) error {
	if len(pin) < MinPINLength || len(pin) > MaxPINLength {
		return ErrPINFormat
	}
	for i := range len(pin) {
		if pin[i] < '0' || pin[i] > '9' {
			return ErrPINFormat
		}
	}
	return nil
}

// MinPINLengthFor is the shortest PIN a role's permissions allow.
func MinPINLengthFor(role PermissionSet) int {
	for _, p := range powerfulPermissions {
		if role.Has(p) {
			return MinPowerfulPINLength
		}
	}
	return MinPINLength
}

// CheckPINFor checks a PIN for someone holding a role: its form first
// (ErrPINFormat), then its length against what the role can do
// (ErrPINTooShortForRole), then whether it is one anyone would try
// (ErrPINWeak). A hash says nothing of a PIN's length or its digits, so
// this is checked where a PIN is set and nowhere else: a PIN set before a
// rule signs in as it did.
func CheckPINFor(pin string, role PermissionSet) error {
	if err := checkPIN(pin); err != nil {
		return err
	}
	if len(pin) < MinPINLengthFor(role) {
		return ErrPINTooShortForRole
	}
	if WeakPIN(pin) {
		return ErrPINWeak
	}
	return nil
}

// WeakPIN reports whether a PIN of digits is one digit repeated (0000) or a
// run up or down (1234, 98765). The 0 counts as coming after the 9, as on a
// keyboard's top row, so 7890 is a run too. Each step between two digits is
// the same, and is none, one up or one down. web/shared/pin-rule.ts is the
// same rule, for a form to say so as the PIN is typed.
func WeakPIN(pin string) bool {
	if len(pin) < 2 {
		return false
	}
	step := digitStep(pin[0], pin[1])
	if step != 0 && step != 1 && step != 9 {
		return false
	}
	for i := 2; i < len(pin); i++ {
		if digitStep(pin[i-1], pin[i]) != step {
			return false
		}
	}
	return true
}

// digitStep is how far b is above a, counted round the ten digits: 1 for
// one up, 9 for one down.
func digitStep(a, b byte) int {
	return (int(b) - int(a) + 10) % 10
}

// HashPIN hashes a PIN for staff.pin_hash, as a PHC string:
// $argon2id$v=19$m=19456,t=2,p=1$<salt>$<key>.
func HashPIN(pin string) (string, error) {
	if err := checkPIN(pin); err != nil {
		return "", err
	}
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("auth: drawing a salt: %w", err)
	}
	return encodeHash(pinParams, salt, derive(pin, salt, pinParams)), nil
}

// verifyPIN reports whether pin matches a stored hash, comparing in constant
// time. A malformed hash is an error, never a match.
func verifyPIN(stored, pin string) (bool, error) {
	p, salt, want, err := decodeHash(stored)
	if err != nil {
		return false, err
	}
	got := derive(pin, salt, p)
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

func derive(pin string, salt []byte, p argonParams) []byte {
	return argon2.IDKey([]byte(pin), salt, p.time, p.memoryKiB, p.threads, keyBytes)
}

func encodeHash(p argonParams, salt, key []byte) string {
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.memoryKiB, p.time, p.threads, b64.EncodeToString(salt), b64.EncodeToString(key))
}

// maxMemoryKiB bounds the memory a stored hash may ask for. A hash is read
// from the database, and one written with absurd parameters must not be able
// to take the machine down at the next sign-in.
const maxMemoryKiB = 256 * 1024

func decodeHash(s string) (argonParams, []byte, []byte, error) {
	parts := strings.Split(s, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return argonParams{}, nil, nil, errHashFormat
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return argonParams{}, nil, nil, errHashFormat
	}
	var p argonParams
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memoryKiB, &p.time, &p.threads); err != nil {
		return argonParams{}, nil, nil, errHashFormat
	}
	if p.memoryKiB < 8 || p.memoryKiB > maxMemoryKiB || p.time < 1 || p.time > 16 || p.threads < 1 {
		return argonParams{}, nil, nil, errHashFormat
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 8 {
		return argonParams{}, nil, nil, errHashFormat
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(key) < 16 {
		return argonParams{}, nil, nil, errHashFormat
	}
	return p, salt, key, nil
}

// dummyHash is compared against when the staff member asked for does not
// exist or cannot sign in, so that answer takes as long as a wrong PIN and
// the timing says nothing about who works here. It is made once, when a
// StaffAuth is, so that the one thing that can fail in it (drawing a salt)
// fails at startup and not under a sign-in.
func dummyHash() (string, error) {
	h, err := HashPIN("00000000")
	if err != nil {
		return "", fmt.Errorf("auth: building the dummy PIN hash: %w", err)
	}
	return h, nil
}

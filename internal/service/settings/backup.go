package settings

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/backup"
)

// Backups is what the settings need from the venue's backup (phase 12,
// Task 4d). *backup.Manager is the implementation.
type Backups interface {
	Config() backup.Config
	Status() backup.Status
	SyncInterval() time.Duration
	RestartNeeded() bool
	Set(ctx context.Context, cfg backup.Config) (restartNeeded bool, err error)
	BackUpNow(ctx context.Context) error
	// LastWhole is the last time any destination had everything, kept
	// across a restart (ADR-557).
	LastWhole() backup.Whole
	// Places is where on this computer a backup could go.
	Places(ctx context.Context) ([]backup.Place, error)
	// DataDir is the venue's data directory, which a destination is held
	// to before anyone is asked to make its folder (ADR-661).
	DataDir() string
	// Offered is the destination the venue was restored from, offered and
	// not in use, secret and all (ADR-694), and whether there is one.
	Offered() (backup.Offer, bool)
}

// ErrNoBackups means this server was built without a backup to set.
var ErrNoBackups = errors.New("this server has no backup to configure")

// ErrBackupOff means there is no destination to back up to.
var ErrBackupOff = errors.New("no backup destination is set")

// BackupUnusable is a destination that is written correctly and could not
// be written to: a drive not plugged in, a key refused, no internet. The
// reason is the destination's own.
type BackupUnusable struct{ Reason string }

func (e *BackupUnusable) Error() string { return "the backup destination cannot be used: " + e.Reason }

// BackupFailed is "back up now" not getting through, and why.
type BackupFailed struct{ Reason string }

func (e *BackupFailed) Error() string { return "the backup did not go: " + e.Reason }

// BackupInput is where the owner wants the backup to go. Kind is "", for
// none, "folder" or "s3"; the fields of the other kinds are ignored, so a
// screen need not clear a box the owner has moved away from.
//
// SecretAccessKey left empty keeps the secret already saved, when the
// bucket, its region and endpoint and the key id are all as they were:
// the secret is never sent back to a screen, so a screen has none to send
// again. Change any of those and the secret is asked for again.
type BackupInput struct {
	Kind            string
	Folder          string
	Bucket          string
	Path            string
	Region          string
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	// AskBeforeMaking refuses a folder that is not there with
	// FolderMissing, so the screen can ask whether to make it (ADR-661).
	// Unset, mez makes it, as the setup wizard means it to: the folder it
	// offers on a stick is its own suggestion.
	AskBeforeMaking bool
}

// FolderMissing is a backup folder that is not there, refused because the
// screen asked first (ADR-661): it is as often a name mistyped, or a stick
// not in, as a folder the owner means mez to make.
type FolderMissing struct {
	Folder string
}

func (e *FolderMissing) Error() string {
	return "settings: the backup folder " + e.Folder + " is not there"
}

// Backup is where the backup goes and how it is doing. It never carries
// the secret, only whether one is saved.
type Backup struct {
	Kind        backup.Kind
	Folder      string
	Bucket      string
	Path        string
	Region      string
	Endpoint    string
	AccessKeyID string
	SecretSet   bool

	// State, LastSyncedAt and Error are the backup that is running, and
	// Cause why it is failing while it is, in a word a screen can act on
	// (ADR-660).
	State        backup.State
	LastSyncedAt time.Time
	Error        string
	Cause        backup.Cause
	// SyncInterval is how often it sends what changed. Zero with none
	// running.
	SyncInterval time.Duration
	// RestartNeeded says the destination above is saved and not yet in
	// use: the one in use is the one from before, until mez is restarted.
	RestartNeeded bool

	// Offered is the destination the venue was restored from, offered to
	// back up to again (ADR-694); nil where there is none. Never its secret.
	Offered *Offered
}

// Offered is a destination offered and not in use: where the venue was
// restored from, and when. SecretSet says a bucket's secret is kept with it,
// lent to a save of that bucket with the same key at the same place.
type Offered struct {
	Kind        backup.Kind
	Folder      string
	Bucket      string
	Path        string
	Region      string
	Endpoint    string
	AccessKeyID string
	SecretSet   bool
	RestoredAt  time.Time
}

// Backup reads where the backup goes and how it is doing.
func (s *Service) Backup(context.Context) (Backup, error) {
	if s.backups == nil {
		return Backup{}, ErrNoBackups
	}
	return s.backupNow(), nil
}

func (s *Service) backupNow() Backup {
	cfg, st := s.backups.Config(), s.backups.Status()
	return Backup{
		Kind: cfg.Kind, Folder: cfg.Folder,
		Bucket: cfg.S3.Bucket, Path: cfg.S3.Path, Region: cfg.S3.Region, Endpoint: cfg.S3.Endpoint,
		AccessKeyID: cfg.S3.AccessKeyID, SecretSet: cfg.S3.SecretAccessKey != "",
		State: st.State, LastSyncedAt: st.LastSyncedAt, Error: st.Error, Cause: st.Cause,
		SyncInterval:  s.backups.SyncInterval(),
		RestartNeeded: s.backups.RestartNeeded(),
		Offered:       s.offered(),
	}
}

// offered is the offer as a screen may see it: the secret only as set.
func (s *Service) offered() *Offered {
	o, ok := s.backups.Offered()
	if !ok {
		return nil
	}
	c := o.Config
	return &Offered{
		Kind: c.Kind, Folder: c.Folder,
		Bucket: c.S3.Bucket, Path: c.S3.Path, Region: c.S3.Region, Endpoint: c.S3.Endpoint,
		AccessKeyID: c.S3.AccessKeyID, SecretSet: c.S3.SecretAccessKey != "",
		RestoredAt: o.RestoredAt,
	}
}

// UpdateBackup saves a new destination. It is tried before it is kept: one
// that cannot be written to is refused and nothing changes.
func (s *Service) UpdateBackup(ctx context.Context, in BackupInput) (Backup, error) {
	if s.backups == nil {
		return Backup{}, ErrNoBackups
	}
	cfg, err := s.backupConfig(in)
	if err != nil {
		return Backup{}, err
	}
	// What is wrong with the folder as written is said before anyone is
	// asked to make it: a folder inside the data directory is refused,
	// made or not.
	if in.AskBeforeMaking && cfg.Kind == backup.KindFolder && cfg.Validate(s.backups.DataDir()) == nil {
		// A folder that could not be looked at is not offered to be made:
		// the destination's check below tries it and says why.
		if there, err := backup.FolderThere(ctx, cfg.Folder); err == nil && !there {
			return Backup{}, &FolderMissing{Folder: cfg.Folder}
		}
	}
	if _, err := s.backups.Set(ctx, cfg); err != nil {
		return Backup{}, backupError(err)
	}
	return s.backupNow(), nil
}

// backupConfig is the input as a destination, with only its own kind's
// fields and the saved secret where none was sent.
func (s *Service) backupConfig(in BackupInput) (backup.Config, error) {
	switch backup.Kind(strings.TrimSpace(in.Kind)) {
	case backup.KindOff:
		return backup.Config{}, nil
	case backup.KindFolder:
		return backup.Config{Kind: backup.KindFolder, Folder: in.Folder}.Tidy(), nil
	case backup.KindS3:
		// Tidied as an offer is, so that the offer saved as it was shown
		// matches it (ADR-694); the secret as sent.
		b := backup.Config{Kind: backup.KindS3, S3: backup.S3{
			Bucket: in.Bucket, Path: in.Path, Region: in.Region, Endpoint: in.Endpoint,
			AccessKeyID: in.AccessKeyID, SecretAccessKey: in.SecretAccessKey,
		}}.Tidy().S3
		if b.SecretAccessKey == "" {
			// Kept only for the key it belongs to, at the place it was
			// given for. A new key id with the old secret would be a pair
			// nobody chose, and the old key signed for another address is
			// a key lent to wherever the box now says. The saved
			// destination's first, then the one the venue was restored
			// from (ADR-694), so that taking the offer types nothing.
			b.SecretAccessKey = secretFor(b, s.backups.Config().S3)
			if offer, ok := s.backups.Offered(); b.SecretAccessKey == "" && ok && offer.Config.Kind == backup.KindS3 {
				b.SecretAccessKey = secretFor(b, offer.Config.S3)
			}
		}
		return backup.Config{Kind: backup.KindS3, S3: b}, nil
	default:
		return backup.Config{}, &Invalid{Field: "kind", Message: "The kind of backup is none, a folder or a bucket."}
	}
}

// secretFor is the secret kept for was, if b is the same key at the same
// place, and "" otherwise.
func secretFor(b, was backup.S3) string {
	if was.AccessKeyID != "" && was.AccessKeyID == b.AccessKeyID &&
		was.Bucket == b.Bucket && was.Endpoint == b.Endpoint && was.Region == b.Region {
		return was.SecretAccessKey
	}
	return ""
}

// BackupPlaces is where on this computer a backup could go: the sticks,
// disks and network drives it has, each with a folder to suggest
// (ADR-557).
func (s *Service) BackupPlaces(ctx context.Context) ([]backup.Place, error) {
	if s.backups == nil {
		return nil, ErrNoBackups
	}
	places, err := s.backups.Places(ctx)
	if err != nil {
		return nil, fmt.Errorf("settings: looking for where a backup could go: %w", err)
	}
	return places, nil
}

// BackUpNow copies everything to the destination now and reports how the
// backup stands after it.
func (s *Service) BackUpNow(ctx context.Context) (Backup, error) {
	if s.backups == nil {
		return Backup{}, ErrNoBackups
	}
	// A bucket on a bad line is retried for minutes, and somebody is
	// watching a button.
	ctx, cancel := context.WithTimeout(ctx, backUpNowTimeout)
	defer cancel()
	if err := s.backups.BackUpNow(ctx); err != nil {
		if errors.Is(err, backup.ErrOff) {
			return Backup{}, ErrBackupOff
		}
		return Backup{}, &BackupFailed{Reason: err.Error()}
	}
	return s.backupNow(), nil
}

// backUpNowTimeout is how long "back up now" is given.
const backUpNowTimeout = 30 * time.Second

// backupError puts the backup's refusals into the settings' words.
func backupError(err error) error {
	var invalid *backup.InvalidConfig
	switch {
	case errors.As(err, &invalid):
		return &Invalid{Field: invalid.Field, Message: sentence(invalid.Reason)}
	case errors.Is(err, backup.ErrUnusable):
		reason := strings.TrimPrefix(err.Error(), backup.ErrUnusable.Error()+": ")
		return &BackupUnusable{Reason: reason}
	default:
		return err
	}
}

// sentence makes a reason written for a log into one a screen can show.
func sentence(reason string) string {
	if reason == "" {
		return reason
	}
	out := strings.ToUpper(reason[:1]) + reason[1:]
	if !strings.HasSuffix(out, ".") {
		out += "."
	}
	return out
}

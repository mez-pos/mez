package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/backup"
	"github.com/mez-pos/mez/internal/service/settings"
)

// The backup settings error codes.
const (
	// CodeBackupUnusable is a destination written correctly that could not
	// be written to. Nothing was saved; the message is the reason.
	CodeBackupUnusable ErrorCode = "backup_unusable"
	// CodeBackupOff is "back up now" with no destination set.
	CodeBackupOff ErrorCode = "backup_off"
	// CodeBackupFailed is "back up now" not getting through. The message
	// is the reason.
	CodeBackupFailed ErrorCode = "backup_failed"
	// CodeBackupUnavailable is a server with no backup to configure.
	CodeBackupUnavailable ErrorCode = "backup_unavailable"
	// CodeBackupFolderMissing is a folder that is not there, refused
	// because the request asked first (ask_before_making, ADR-661).
	// Nothing was saved; the screen asks whether to make it.
	CodeBackupFolderMissing ErrorCode = "backup_folder_missing"
)

// backupBucket is an S3 bucket: Amazon's, R2, or any service that speaks
// it. path is the folder inside it, "" for "mez"; region is for Amazon,
// endpoint for everyone else.
type backupBucket struct {
	Bucket      string `json:"bucket"`
	Path        string `json:"path"`
	Region      string `json:"region"`
	Endpoint    string `json:"endpoint"`
	AccessKeyID string `json:"access_key_id"`
}

// backupRequest is where the owner wants the backup to go. kind is "" for
// none, "folder" or "s3"; the other kind's fields are ignored.
// secret_access_key left out or empty keeps the secret already saved,
// when bucket, region, endpoint and access_key_id are all as they were.
// ask_before_making refuses a folder that is not there (409
// backup_folder_missing) rather than making it, so the screen can ask
// first (ADR-661); left out, mez makes it.
type backupRequest struct {
	Kind            string              `json:"kind"`
	Folder          string              `json:"folder"`
	S3              backupBucketRequest `json:"s3"`
	AskBeforeMaking bool                `json:"ask_before_making,omitempty"`
}

// backupBucketRequest is a bucket and the secret half of its key.
type backupBucketRequest struct {
	backupBucket
	SecretAccessKey string `json:"secret_access_key"`
}

// backupStatus is how the running backup is doing. last_synced_at is when
// the destination last had everything, absent if it has not since the
// server started; error is what is wrong while something is, in the
// destination's own words, and cause why, in a word a screen says what to
// do about (ADR-660): absent while nothing is wrong.
// sync_interval_seconds is how often it sends what changed, and so the most
// a dead machine can lose (ADR-315); absent with no backup running.
type backupStatus struct {
	State               backup.State `json:"state"`
	LastSyncedAt        *time.Time   `json:"last_synced_at,omitempty"`
	Error               string       `json:"error,omitempty"`
	Cause               backup.Cause `json:"cause,omitempty"`
	SyncIntervalSeconds int          `json:"sync_interval_seconds,omitempty"`
}

// backupResponse is the backup as saved and as running. The secret is
// never in it: secret_set says whether one is saved. restart_needed means
// the destination shown is saved and not yet in use, and status is still
// the one from before, until mez is restarted.
//
// offer is where the venue was restored from, offered to back up to again
// and not in use (ADR-694), absent where there is none: a save of it, with
// no secret sent for a bucket, takes the one kept with it. It goes once any
// destination is saved.
type backupResponse struct {
	Kind          backup.Kind  `json:"kind"`
	Folder        string       `json:"folder"`
	S3            backupS3     `json:"s3"`
	Status        backupStatus `json:"status"`
	RestartNeeded bool         `json:"restart_needed"`
	Offer         *backupOffer `json:"offer,omitempty"`
}

// backupOffer is a destination offered: a folder or a bucket, as the saved
// one is said, its secret only as secret_set, and when the venue was
// restored from it.
type backupOffer struct {
	Kind       backup.Kind `json:"kind"`
	Folder     string      `json:"folder"`
	S3         backupS3    `json:"s3"`
	RestoredAt time.Time   `json:"restored_at"`
}

type backupS3 struct {
	backupBucket
	SecretSet bool `json:"secret_set"`
}

func (s *Server) mountBackupSettings(mux *http.ServeMux) {
	handle := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, s.requireDevice(s.requireStaff(s.requirePermission(auth.PermSettingsEdit, h))))
	}
	handle("GET /api/v1/settings/backup", s.readBackup)
	handle("PUT /api/v1/settings/backup", s.updateBackup)
	mux.HandleFunc("/api/v1/settings/backup", s.methodNotAllowed)
	handle("POST /api/v1/settings/backup/now", s.backUpNow)
	mux.HandleFunc("/api/v1/settings/backup/now", s.methodNotAllowed)
	// Where on this computer a backup could go, for the wizard's step and
	// the settings to offer by name (ADR-557).
	handle("GET /api/v1/settings/backup/places", s.readBackupPlaces)
	mux.HandleFunc("/api/v1/settings/backup/places", s.methodNotAllowed)
	// What no backup holds, for every signed-in device: the till's close
	// of day names it to whoever closes, who may not read the settings
	// above (ADR-557). It says nothing of where the backup goes.
	mux.Handle("GET /api/v1/backup/risk", s.requireDevice(s.requireStaff(http.HandlerFunc(s.readBackupRisk))))
	mux.HandleFunc("/api/v1/backup/risk", s.methodNotAllowed)
}

// backupPlace is somewhere this computer has that a backup could go:
// root is where it is (E:\ or /media/usb), name its label, folder the
// folder on it to suggest. same_disk is the disk the venue's data is on,
// where a backup goes with the data if the disk fails; holds_backup says
// folder holds a mez backup already. free_bytes and total_bytes are 0
// where it would not say.
type backupPlace struct {
	Root        string           `json:"root"`
	Name        string           `json:"name"`
	Kind        backup.PlaceKind `json:"kind"`
	FreeBytes   uint64           `json:"free_bytes"`
	TotalBytes  uint64           `json:"total_bytes"`
	Folder      string           `json:"folder"`
	SameDisk    bool             `json:"same_disk"`
	HoldsBackup bool             `json:"holds_backup"`
}

// backupPlacesResponse is every place found in time: sticks first, then
// disks, then network drives, and the data's own disk last.
type backupPlacesResponse struct {
	Places []backupPlace `json:"places"`
}

func (s *Server) readBackupPlaces(w http.ResponseWriter, r *http.Request) {
	places, err := s.settings.BackupPlaces(r.Context())
	if errors.Is(err, settings.ErrNoBackups) {
		writeError(w, s.log, http.StatusNotFound, CodeBackupUnavailable, "This server has no backup to configure.")
		return
	}
	if err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	out := backupPlacesResponse{Places: make([]backupPlace, len(places))}
	for i, p := range places {
		out.Places[i] = backupPlace{Root: p.Root, Name: p.Name, Kind: p.Kind, FreeBytes: p.FreeBytes, TotalBytes: p.TotalBytes,
			Folder: p.Folder, SameDisk: p.SameDisk, HoldsBackup: p.HoldsBackup}
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

// backupRiskResponse is what no backup holds (ADR-557): the trading days
// with a bill opened or changed, and the invoices issued, since
// last_whole_at, when a backup last had everything (absent if none ever
// has, as far as this computer knows). Both are 0 while state is "ok".
// cause is why the backup is failing, while it is (ADR-660): the word and
// nothing of where the backup goes.
type backupRiskResponse struct {
	State          backup.State `json:"state"`
	Cause          backup.Cause `json:"cause,omitempty"`
	LastWholeAt    *time.Time   `json:"last_whole_at,omitempty"`
	DaysAtRisk     int64        `json:"days_at_risk"`
	InvoicesAtRisk int64        `json:"invoices_at_risk"`
}

func (s *Server) readBackupRisk(w http.ResponseWriter, r *http.Request) {
	risk, err := s.settings.BackupRisk(r.Context(), Meta(r).VenueID)
	if errors.Is(err, settings.ErrNoBackups) {
		writeError(w, s.log, http.StatusNotFound, CodeBackupUnavailable, "This server has no backup.")
		return
	}
	if err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	out := backupRiskResponse{State: risk.State, Cause: risk.Cause, DaysAtRisk: risk.Days, InvoicesAtRisk: risk.Invoices}
	if !risk.LastWhole.At.IsZero() {
		at := risk.LastWhole.At.UTC()
		out.LastWholeAt = &at
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

func (s *Server) readBackup(w http.ResponseWriter, r *http.Request) {
	b, err := s.settings.Backup(r.Context())
	s.writeBackup(w, r, b, err)
}

func (s *Server) updateBackup(w http.ResponseWriter, r *http.Request) {
	var req backupRequest
	if !s.decode(w, r, &req) {
		return
	}
	b, err := s.settings.UpdateBackup(r.Context(), settings.BackupInput{
		Kind: req.Kind, Folder: req.Folder,
		Bucket: req.S3.Bucket, Path: req.S3.Path, Region: req.S3.Region, Endpoint: req.S3.Endpoint,
		AccessKeyID: req.S3.AccessKeyID, SecretAccessKey: req.S3.SecretAccessKey,
		AskBeforeMaking: req.AskBeforeMaking,
	})
	s.writeBackup(w, r, b, err)
}

func (s *Server) backUpNow(w http.ResponseWriter, r *http.Request) {
	b, err := s.settings.BackUpNow(r.Context())
	s.writeBackup(w, r, b, err)
}

// writeBackup answers with the backup as it now stands, or the refusal.
func (s *Server) writeBackup(w http.ResponseWriter, r *http.Request, b settings.Backup, err error) {
	var unusable *settings.BackupUnusable
	var failed *settings.BackupFailed
	var missing *settings.FolderMissing
	switch {
	case err == nil:
	case errors.As(err, &missing):
		writeFieldError(w, s.log, http.StatusConflict, CodeBackupFolderMissing, missing.Folder+" is not there.", "folder")
		return
	case errors.As(err, &unusable):
		writeError(w, s.log, http.StatusUnprocessableEntity, CodeBackupUnusable, unusable.Reason)
		return
	case errors.As(err, &failed):
		// The server is well; what it was asked to reach is not.
		writeError(w, s.log, http.StatusBadGateway, CodeBackupFailed, failed.Reason)
		return
	case errors.Is(err, settings.ErrBackupOff):
		writeError(w, s.log, http.StatusConflict, CodeBackupOff, "No backup destination is set.")
		return
	case errors.Is(err, settings.ErrNoBackups):
		writeError(w, s.log, http.StatusNotFound, CodeBackupUnavailable, "This server has no backup to configure.")
		return
	default:
		s.writeSettingsError(w, r, err)
		return
	}

	out := backupResponse{
		Kind: b.Kind, Folder: b.Folder,
		S3: backupS3{
			backupBucket: backupBucket{Bucket: b.Bucket, Path: b.Path, Region: b.Region, Endpoint: b.Endpoint, AccessKeyID: b.AccessKeyID},
			SecretSet:    b.SecretSet,
		},
		Status:        backupStatus{State: b.State, Error: b.Error, Cause: b.Cause, SyncIntervalSeconds: int(b.SyncInterval / time.Second)},
		RestartNeeded: b.RestartNeeded,
	}
	if !b.LastSyncedAt.IsZero() {
		at := b.LastSyncedAt.UTC()
		out.Status.LastSyncedAt = &at
	}
	if o := b.Offered; o != nil {
		out.Offer = &backupOffer{
			Kind: o.Kind, Folder: o.Folder,
			S3: backupS3{
				backupBucket: backupBucket{Bucket: o.Bucket, Path: o.Path, Region: o.Region, Endpoint: o.Endpoint, AccessKeyID: o.AccessKeyID},
				SecretSet:    o.SecretSet,
			},
			RestoredAt: o.RestoredAt.UTC(),
		}
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

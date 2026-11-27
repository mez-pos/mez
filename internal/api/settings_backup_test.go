package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/backup"
	"github.com/mez-pos/mez/internal/service/settings"
)

// TestBackupSettingsOverHTTP is the owner in the Backups section, against
// a real backup: nothing set, a folder named and tried, backed up now,
// refusals with their code and field, and off again.
func TestBackupSettingsOverHTTP(t *testing.T) {
	w := newTill(t)
	dataDir := filepath.Dir(w.db.Path())
	manager, err := backup.NewManager(backup.ManagerOptions{DataDir: dataDir, DBPath: w.db.Path()})
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Registered after the till's, so it runs first: the backup is stopped
	// while the database is still open, which a test may do and a server
	// on Linux may not.
	t.Cleanup(func() { manager.Close(context.Background()) })

	svc, err := settings.New(settings.Options{DB: w.db, Backups: manager})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	call := func(method, path, body string) (int, backupResponse, Error) {
		t.Helper()
		rec := send(w.handler, method, path, body, owner)
		if rec.Code >= 400 {
			return rec.Code, backupResponse{}, errorOf(t, rec)
		}
		var out backupResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: %v: %s", method, path, err, rec.Body)
		}
		return rec.Code, out, Error{}
	}
	const at, now = "/api/v1/settings/backup", "/api/v1/settings/backup/now"
	quote := func(s string) string { b, _ := json.Marshal(s); return string(b) }

	status, out, _ := call(http.MethodGet, at, "")
	if status != http.StatusOK || out.Kind != backup.KindOff || out.Status.State != backup.StateOff || out.RestartNeeded {
		t.Fatalf("a new venue: %d %+v", status, out)
	}
	if out.Status.SyncIntervalSeconds != 0 {
		t.Errorf("with no backup, sync_interval_seconds = %d, want 0", out.Status.SyncIntervalSeconds)
	}
	if status, _, refused := call(http.MethodPost, now, ""); status != http.StatusConflict || refused.Code != CodeBackupOff {
		t.Errorf("back up now with nothing set: %d %+v", status, refused)
	}

	folder := filepath.Join(t.TempDir(), "backups")
	status, out, _ = call(http.MethodPut, at, `{"kind":"folder","folder":`+quote(folder)+`}`)
	if status != http.StatusOK || out.Kind != backup.KindFolder || out.Folder != folder {
		t.Fatalf("saving a folder: %d %+v", status, out)
	}
	// The pace it runs at, for whoever reads the screen to know what a
	// dead machine would lose (ADR-315).
	if want := int(backup.DefaultSyncInterval / time.Second); out.Status.SyncIntervalSeconds != want {
		t.Errorf("sync_interval_seconds = %d, want the default %d", out.Status.SyncIntervalSeconds, want)
	}
	if _, err := os.Stat(filepath.Join(folder, "mez-backup.txt")); err != nil {
		t.Errorf("the folder was not tried before it was kept: %v", err)
	}

	status, out, _ = call(http.MethodPost, now, "")
	if status != http.StatusOK || out.Status.State != backup.StateOK || out.Status.LastSyncedAt == nil || out.Status.Error != "" {
		t.Fatalf("back up now: %d %+v", status, out)
	}
	if out.Status.LastSyncedAt.Location().String() != "UTC" {
		t.Errorf("last_synced_at is in %s, want UTC", out.Status.LastSyncedAt.Location())
	}

	// Where a backup could go on this computer, for the owner, and not
	// for a cashier (ADR-557).
	t.Run("the places", func(t *testing.T) {
		rec := send(w.handler, http.MethodGet, "/api/v1/settings/backup/places", "", owner)
		var places backupPlacesResponse
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &places) != nil || places.Places == nil {
			t.Fatalf("the places: %d %s", rec.Code, rec.Body)
		}
		for _, p := range places.Places {
			if filepath.Base(p.Folder) != "mez-backup" || !strings.HasPrefix(p.Folder, p.Root) {
				t.Errorf("%s suggests %s", p.Root, p.Folder)
			}
		}
		cashier := w.asStaff(w.signInAs(t, "stf_ASHA0001", "2468").Token)
		if rec := send(w.handler, http.MethodGet, "/api/v1/settings/backup/places", "", cashier); rec.Code != http.StatusForbidden {
			t.Errorf("a cashier asking for the places: %d, want 403", rec.Code)
		}
	})

	// What no backup holds, for the cashier closing the day, who may not
	// read the settings above (ADR-557): nothing, with it well.
	t.Run("the risk, for any signed-in device", func(t *testing.T) {
		cashier := w.asStaff(w.signInAs(t, "stf_ASHA0001", "2468").Token)
		if rec := send(w.handler, http.MethodGet, at, "", cashier); rec.Code != http.StatusForbidden {
			t.Fatalf("the cashier reading the backup's settings: %d, want them kept from a cashier", rec.Code)
		}
		rec := send(w.handler, http.MethodGet, "/api/v1/backup/risk", "", cashier)
		var risk backupRiskResponse
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &risk) != nil {
			t.Fatalf("the cashier reading the risk: %d %s", rec.Code, rec.Body)
		}
		if risk.State != backup.StateOK || risk.DaysAtRisk != 0 || risk.InvoicesAtRisk != 0 || risk.LastWholeAt == nil || risk.LastWholeAt.Location().String() != "UTC" {
			t.Errorf("the risk with the backup well: %+v", risk)
		}
		for _, word := range []string{"folder", "bucket", "destination", folder} {
			if strings.Contains(rec.Body.String(), word) {
				t.Errorf("the risk says %q, which is the settings' to say: %s", word, rec.Body)
			}
		}
		if rec := send(w.handler, http.MethodGet, "/api/v1/backup/risk", "", nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("the risk with no device: %d, want 401", rec.Code)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		blocked := filepath.Join(t.TempDir(), "blocked")
		if err := os.WriteFile(blocked, []byte("not a folder"), 0o600); err != nil {
			t.Fatal(err)
		}
		tests := []struct {
			name   string
			body   string
			status int
			code   ErrorCode
			field  string
		}{
			{"a relative folder", `{"kind":"folder","folder":"backups"}`, http.StatusUnprocessableEntity, CodeInvalidSetting, "folder"},
			{"a folder in the data directory", `{"kind":"folder","folder":` + quote(filepath.Join(dataDir, "b")) + `}`, http.StatusUnprocessableEntity, CodeInvalidSetting, "folder"},
			{"a folder that cannot be made", `{"kind":"folder","folder":` + quote(blocked) + `}`, http.StatusUnprocessableEntity, CodeBackupUnusable, ""},
			{"a kind there is not", `{"kind":"tape"}`, http.StatusUnprocessableEntity, CodeInvalidSetting, "kind"},
			{"a bucket with no secret", `{"kind":"s3","s3":{"bucket":"corner-cafe","region":"ap-south-1","access_key_id":"AKID"}}`, http.StatusUnprocessableEntity, CodeInvalidSetting, "secret_access_key"},
			{"a bucket with a bad name", `{"kind":"s3","s3":{"bucket":"Corner Cafe","region":"ap-south-1","access_key_id":"AKID","secret_access_key":"s"}}`, http.StatusUnprocessableEntity, CodeInvalidSetting, "bucket"},
			{"not JSON", `kind=folder`, http.StatusBadRequest, CodeInvalidRequest, ""},
		}
		for _, tt := range tests {
			status, _, refused := call(http.MethodPut, at, tt.body)
			if status != tt.status || refused.Code != tt.code || refused.Field != tt.field {
				t.Errorf("%s: %d %+v, want %d %s on %q", tt.name, status, refused, tt.status, tt.code, tt.field)
			}
			if refused.Message == "" {
				t.Errorf("%s: refused with no reason", tt.name)
			}
		}
		if _, out, _ := call(http.MethodGet, at, ""); out.Kind != backup.KindFolder || out.Folder != folder {
			t.Errorf("a refused save changed the destination: %+v", out)
		}
	})

	t.Run("the other kind's boxes are ignored", func(t *testing.T) {
		// A screen that left the bucket's boxes filled in when the owner
		// chose a folder.
		body := `{"kind":"folder","folder":` + quote(folder) + `,"s3":{"bucket":"left-over","access_key_id":"AKID"}}`
		status, out, refused := call(http.MethodPut, at, body)
		if status != http.StatusOK || out.S3.Bucket != "" {
			t.Errorf("%d %+v %+v", status, out, refused)
		}
	})

	t.Run("a cashier cannot read, change or run it", func(t *testing.T) {
		cashier := w.asStaff(w.signIn(t, "2468").Token)
		for _, c := range [][2]string{{http.MethodGet, at}, {http.MethodPut, at}, {http.MethodPost, now}} {
			if rec := send(w.handler, c[0], c[1], `{"kind":""}`, cashier); rec.Code != http.StatusForbidden {
				t.Errorf("%s %s: %d", c[0], c[1], rec.Code)
			}
		}
	})
	for _, c := range [][2]string{{http.MethodDelete, at}, {http.MethodGet, now}} {
		if rec := send(w.handler, c[0], c[1], "", owner); rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s: %d", c[0], c[1], rec.Code)
		}
	}

	// Off is saved everywhere. Whether the backup stops now depends on
	// the system (ADR-276): at once on Windows, and elsewhere it runs on
	// to the old destination until the restart, and the answer says so.
	status, out, _ = call(http.MethodPut, at, `{"kind":""}`)
	if status != http.StatusOK || out.Kind != backup.KindOff || out.Folder != "" {
		t.Fatalf("turning it off: %d %+v", status, out)
	}
	if live := runtime.GOOS == "windows"; live && (out.Status.State != backup.StateOff || out.RestartNeeded) {
		t.Errorf("turned off where a backup can be stopped: %+v, want it off now", out)
	} else if !live && (out.Status.State == backup.StateOff || !out.RestartNeeded) {
		t.Errorf("turned off where a backup cannot be stopped: %+v, want it running on and a restart asked for", out)
	}
}

// fakeBackups is a backup that keeps what it is given and does nothing
// with it, for what the API does with a secret.
type fakeBackups struct {
	cfg     backup.Config
	restart bool
	// status is how it is doing; one never set is ok.
	status backup.Status
	// offer is the destination the venue was restored from (ADR-694),
	// spent as the Manager spends it: by any destination saved.
	offer *backup.Offer
}

func (f *fakeBackups) Config() backup.Config { return f.cfg }
func (f *fakeBackups) Status() backup.Status {
	if f.status.State == "" {
		return backup.Status{State: backup.StateOK}
	}
	return f.status
}
func (f *fakeBackups) RestartNeeded() bool { return f.restart }
func (f *fakeBackups) SyncInterval() time.Duration {
	return backup.DefaultSyncInterval
}
func (f *fakeBackups) BackUpNow(context.Context) error {
	return nil
}
func (f *fakeBackups) LastWhole() backup.Whole { return backup.Whole{} }
func (f *fakeBackups) DataDir() string         { return os.TempDir() }
func (f *fakeBackups) Places(context.Context) ([]backup.Place, error) {
	return nil, nil
}
func (f *fakeBackups) Set(_ context.Context, cfg backup.Config) (bool, error) {
	if err := cfg.Validate(os.TempDir()); err != nil {
		return false, err
	}
	f.cfg = cfg
	if cfg.Enabled() {
		f.offer = nil
	}
	return f.restart, nil
}
func (f *fakeBackups) Offered() (backup.Offer, bool) {
	if f.offer == nil {
		return backup.Offer{}, false
	}
	return *f.offer, true
}

// TestABucketsSecretGoesInAndNeverComesOut: the one field that is written
// and not read. A screen that has no secret to send again must still be
// able to change the path.
func TestABucketsSecretGoesInAndNeverComesOut(t *testing.T) {
	const secret = "wJalrXUtnFEMI-never-shown"
	w := newTill(t)
	fake := &fakeBackups{restart: true}
	svc, err := settings.New(settings.Options{DB: w.db, Backups: fake})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	const at = "/api/v1/settings/backup"

	put := func(body string) (int, string) {
		t.Helper()
		rec := send(w.handler, http.MethodPut, at, body, owner)
		return rec.Code, rec.Body.String()
	}

	status, body := put(`{"kind":"s3","s3":{"bucket":"corner-cafe","endpoint":"https://abc.r2.cloudflarestorage.com/","access_key_id":" AKID ","secret_access_key":"` + secret + `"}}`)
	if status != http.StatusOK {
		t.Fatalf("saving a bucket: %d %s", status, body)
	}
	if strings.Contains(body, secret) {
		t.Fatalf("the answer to a save carries the secret: %s", body)
	}
	var out backupResponse
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	if !out.S3.SecretSet || out.S3.AccessKeyID != "AKID" || out.S3.Endpoint != "https://abc.r2.cloudflarestorage.com" || !out.RestartNeeded {
		t.Errorf("saved as %+v, want the secret marked set, the key id and endpoint tidied, and the restart said", out)
	}
	if fake.cfg.S3.SecretAccessKey != secret {
		t.Fatalf("the secret that reached the backup: %q", fake.cfg.S3.SecretAccessKey)
	}
	if rec := send(w.handler, http.MethodGet, at, "", owner); strings.Contains(rec.Body.String(), secret) {
		t.Errorf("reading the settings carries the secret: %s", rec.Body)
	}

	// The path changed, and no secret sent: the saved one is kept.
	if status, body = put(`{"kind":"s3","s3":{"bucket":"corner-cafe","path":"venues/corner","endpoint":"https://abc.r2.cloudflarestorage.com","access_key_id":"AKID"}}`); status != http.StatusOK {
		t.Fatalf("changing the path with no secret: %d %s", status, body)
	}
	if fake.cfg.S3.SecretAccessKey != secret || fake.cfg.S3.Path != "venues/corner" {
		t.Errorf("after changing the path: %+v", fake.cfg)
	}

	// Another address, and no secret: the saved key is not signed for
	// wherever the box now says.
	for _, body := range []string{
		`{"kind":"s3","s3":{"bucket":"corner-cafe","endpoint":"https://elsewhere.example","access_key_id":"AKID"}}`,
		`{"kind":"s3","s3":{"bucket":"another-bucket","endpoint":"https://abc.r2.cloudflarestorage.com","access_key_id":"AKID"}}`,
	} {
		status, answer := put(body)
		if status != http.StatusUnprocessableEntity || !strings.Contains(answer, `"field":"secret_access_key"`) {
			t.Errorf("%s: %d %s, want the secret asked for again", body, status, answer)
		}
	}
	if fake.cfg.S3.Endpoint != "https://abc.r2.cloudflarestorage.com" || fake.cfg.S3.Bucket != "corner-cafe" {
		t.Errorf("a refused save moved the bucket: %+v", fake.cfg)
	}

	// A different key id and no secret: the old secret is not lent to it.
	status, body = put(`{"kind":"s3","s3":{"bucket":"corner-cafe","endpoint":"https://abc.r2.cloudflarestorage.com","access_key_id":"OTHER"}}`)
	if status != http.StatusUnprocessableEntity || !strings.Contains(body, `"field":"secret_access_key"`) {
		t.Errorf("a new key id with no secret: %d %s, want the secret asked for", status, body)
	}
	if strings.Contains(body, secret) {
		t.Errorf("the refusal carries the secret: %s", body)
	}
	if fake.cfg.S3.AccessKeyID != "AKID" {
		t.Errorf("a refused save changed the key: %+v", fake.cfg)
	}
}

// TestBackupSettingsWithNoBackup is a server built without one.
func TestBackupSettingsWithNoBackup(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	rec := send(w.handler, http.MethodGet, "/api/v1/settings/backup", "", owner)
	if rec.Code != http.StatusNotFound || errorOf(t, rec).Code != CodeBackupUnavailable {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}

// TestAFailingBackupSaysWhy (Phase 20 Task 43a, ADR-660): the cause is told
// beside the destination's own words to whoever may change the settings,
// and alone to whoever closes the day, who is told nothing of where the
// backup goes; a backup that is well names none.
func TestAFailingBackupSaysWhy(t *testing.T) {
	w := newTill(t)
	raw := `mkdir E:\mez-backup: The system cannot find the path specified.`
	fake := &fakeBackups{
		cfg:    backup.Config{Kind: backup.KindFolder, Folder: `E:\mez-backup`},
		status: backup.Status{State: backup.StateFailing, Error: raw, Cause: backup.CauseGone},
	}
	svc, err := settings.New(settings.Options{DB: w.db, Backups: fake})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	cashier := w.asStaff(w.signInAs(t, "stf_ASHA0001", "2468").Token)

	rec := send(w.handler, http.MethodGet, "/api/v1/settings/backup", "", owner)
	var got backupResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); rec.Code != http.StatusOK || err != nil {
		t.Fatalf("the settings: %d %s", rec.Code, rec.Body)
	}
	if got.Status.State != backup.StateFailing || got.Status.Cause != backup.CauseGone || got.Status.Error != raw {
		t.Errorf("status = %+v, want failing, gone, and the destination's own words", got.Status)
	}

	rec = send(w.handler, http.MethodGet, "/api/v1/backup/risk", "", cashier)
	var risk backupRiskResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &risk); rec.Code != http.StatusOK || err != nil {
		t.Fatalf("the risk: %d %s", rec.Code, rec.Body)
	}
	if risk.State != backup.StateFailing || risk.Cause != backup.CauseGone {
		t.Errorf("risk = %+v, want failing and gone", risk)
	}
	// The word, and nothing of where: not the folder, not the system's words.
	if body := rec.Body.String(); strings.Contains(body, "mez-backup") || strings.Contains(body, "cannot find") {
		t.Errorf("whoever closes the day is told where the backup goes: %s", body)
	}

	fake.status = backup.Status{State: backup.StateOK}
	rec = send(w.handler, http.MethodGet, "/api/v1/backup/risk", "", cashier)
	if body := rec.Body.String(); rec.Code != http.StatusOK || strings.Contains(body, `"cause"`) {
		t.Errorf("a backup that is well names a cause: %d %s", rec.Code, body)
	}
}

// TestTheBackupPageAsksBeforeMakingAFolder (Phase 20 Task 43b, ADR-661): a
// folder that is not there is refused, with its name, where the request
// asks first; made, as before, where it does not; and one that is there is
// saved either way.
func TestTheBackupPageAsksBeforeMakingAFolder(t *testing.T) {
	w := newTill(t)
	fake := &fakeBackups{}
	svc, err := settings.New(settings.Options{DB: w.db, Backups: fake})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	// Outside the temp folder, which the fake takes for the data directory.
	there, err := os.MkdirTemp(filepath.Dir(filepath.Clean(os.TempDir())), "mez-43b-")
	if err != nil {
		t.Skipf("no folder outside the temp folder to try: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(there) })
	missing := filepath.Join(there, "mez-bakup")
	body := func(folder string, ask bool) string {
		b, _ := json.Marshal(backupRequest{Kind: "folder", Folder: folder, AskBeforeMaking: ask})
		return string(b)
	}

	rec := send(w.handler, http.MethodPut, "/api/v1/settings/backup", body(missing, true), owner)
	var refused errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &refused); rec.Code != http.StatusConflict || err != nil ||
		refused.Error.Code != CodeBackupFolderMissing || refused.Error.Field != "folder" || refused.Error.Message != missing+" is not there." {
		t.Fatalf("a folder not there, asked first: %d %s", rec.Code, rec.Body)
	}
	if fake.cfg.Folder != "" {
		t.Errorf("a refused folder was saved: %+v", fake.cfg)
	}
	// One inside the data directory is refused for that, and not asked about.
	inside := filepath.Join(os.TempDir(), "mez-43b-inside")
	rec = send(w.handler, http.MethodPut, "/api/v1/settings/backup", body(inside, true), owner)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "inside the data directory") {
		t.Errorf("a folder inside the data directory, asked first: %d %s", rec.Code, rec.Body)
	}
	if rec := send(w.handler, http.MethodPut, "/api/v1/settings/backup", body(there, true), owner); rec.Code != http.StatusOK || fake.cfg.Folder != there {
		t.Errorf("a folder that is there, asked first: %d %s, saved %+v", rec.Code, rec.Body, fake.cfg)
	}
	if rec := send(w.handler, http.MethodPut, "/api/v1/settings/backup", body(missing, false), owner); rec.Code != http.StatusOK || fake.cfg.Folder != missing {
		t.Errorf("a folder not there, not asked: %d %s, saved %+v", rec.Code, rec.Body, fake.cfg)
	}
}

// TestTheBackupARestoreCameFromIsOffered (Phase 20 Task 42c2, ADR-694): the
// destination a venue was restored from is offered with the backup, its
// secret only as set; a save of that bucket with no secret takes the one
// kept, not lent to another key; and the offer goes once a destination is
// saved, the offered one or another, and not for saving off.
func TestTheBackupARestoreCameFromIsOffered(t *testing.T) {
	const secret = "wJalrXUtnFEMI-restored-from"
	restoredAt := time.Date(2026, 11, 27, 15, 44, 0, 0, time.UTC)
	bucket := backup.S3{Bucket: "corner-cafe", Path: "venues/corner", Endpoint: "https://abc.r2.cloudflarestorage.com", AccessKeyID: "AKID", SecretAccessKey: secret}
	// The bucket as the screen sends it back: every field it was shown, and no secret.
	const takeIt = `{"kind":"s3","s3":{"bucket":"corner-cafe","path":"venues/corner","endpoint":"https://abc.r2.cloudflarestorage.com","access_key_id":"AKID"}}`

	setUp := func(t *testing.T, offered backup.Config) (*fakeBackups, func(method, body string) (int, string)) {
		t.Helper()
		w := newTill(t)
		fake := &fakeBackups{status: backup.Status{State: backup.StateOff}, offer: &backup.Offer{Config: offered, RestoredAt: restoredAt}}
		svc, err := settings.New(settings.Options{DB: w.db, Backups: fake})
		if err != nil {
			t.Fatal(err)
		}
		w.rebuild(t, WithSettings(svc))
		owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
		return fake, func(method, body string) (int, string) {
			t.Helper()
			rec := send(w.handler, method, "/api/v1/settings/backup", body, owner)
			return rec.Code, rec.Body.String()
		}
	}
	read := func(t *testing.T, body string) backupResponse {
		t.Helper()
		var out backupResponse
		if err := json.Unmarshal([]byte(body), &out); err != nil {
			t.Fatalf("%v: %s", err, body)
		}
		return out
	}

	t.Run("a bucket, taken", func(t *testing.T) {
		fake, call := setUp(t, backup.Config{Kind: backup.KindS3, S3: bucket})
		status, body := call(http.MethodGet, "")
		if status != http.StatusOK || strings.Contains(body, secret) {
			t.Fatalf("the settings with an offer: %d %s, want it with no secret", status, body)
		}
		o := read(t, body).Offer
		if o == nil || o.Kind != backup.KindS3 || o.S3.Bucket != "corner-cafe" || o.S3.Path != "venues/corner" || o.S3.AccessKeyID != "AKID" ||
			!o.S3.SecretSet || !o.RestoredAt.Equal(restoredAt) {
			t.Fatalf("offer = %+v, want the bucket, its key id, secret_set and when", o)
		}

		// Another key id, no secret: the kept secret is not lent to it.
		status, body = call(http.MethodPut, strings.Replace(takeIt, `"AKID"`, `"OTHER"`, 1))
		if status != http.StatusUnprocessableEntity || !strings.Contains(body, `"field":"secret_access_key"`) || strings.Contains(body, secret) {
			t.Errorf("another key with no secret: %d %s, want the secret asked for", status, body)
		}
		if fake.offer == nil {
			t.Error("a refused save spent the offer")
		}

		// The offer as it was shown: one press, nothing typed.
		status, body = call(http.MethodPut, takeIt)
		if status != http.StatusOK || strings.Contains(body, secret) {
			t.Fatalf("taking the offer: %d %s", status, body)
		}
		if fake.cfg.Kind != backup.KindS3 || fake.cfg.S3 != bucket {
			t.Errorf("the backup was set to %+v, want the bucket restored from with its secret", fake.cfg.S3)
		}
		if out := read(t, body); out.Offer != nil || !out.S3.SecretSet {
			t.Errorf("after taking it: offer %+v, secret_set %v; want no offer and the secret saved", out.Offer, out.S3.SecretSet)
		}
	})

	t.Run("a folder, saved off and then another", func(t *testing.T) {
		offered := backup.Config{Kind: backup.KindFolder, Folder: filepath.Join(filepath.VolumeName(os.TempDir())+string(filepath.Separator), "mez-backup")}
		fake, call := setUp(t, offered)
		status, body := call(http.MethodGet, "")
		if o := read(t, body).Offer; status != http.StatusOK || o == nil || o.Kind != backup.KindFolder || o.Folder != offered.Folder || o.S3.SecretSet {
			t.Fatalf("the settings: %d %s, want the folder offered", status, body)
		}
		if status, body = call(http.MethodPut, `{"kind":""}`); status != http.StatusOK || read(t, body).Offer == nil {
			t.Errorf("saving off: %d %s, want the offer still made", status, body)
		}
		elsewhere, _ := json.Marshal(backupRequest{Kind: "folder", Folder: offered.Folder + "-elsewhere"})
		if status, body = call(http.MethodPut, string(elsewhere)); status != http.StatusOK || read(t, body).Offer != nil {
			t.Errorf("another folder saved: %d %s, want the offer gone", status, body)
		}
		if fake.cfg.Folder != offered.Folder+"-elsewhere" {
			t.Errorf("saved %+v", fake.cfg)
		}
	})
}

package auth

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// TestWhoTheBackOfficeIsFor (EB-2): a role opens the back office when it
// holds a permission one of its sections needs. The owner's and the
// manager's do; the cashier's, the waiter's and the kitchen's do not.
func TestWhoTheBackOfficeIsFor(t *testing.T) {
	want := map[string]bool{"owner": true, "manager": true, "cashier": false, "waiter": false, "kitchen": false}
	seen := 0
	for _, r := range DefaultRoles() {
		set := PermissionSet{}
		for _, p := range r.Permissions {
			set[p] = struct{}{}
		}
		wanted, ok := want[r.Name]
		if !ok {
			continue
		}
		seen++
		if set.OpensBackOffice() != wanted {
			t.Errorf("the %s role opens the back office: %v, want %v", r.Name, set.OpensBackOffice(), wanted)
		}
	}
	if seen != len(want) {
		t.Errorf("judged %d of the default roles %v, want all %d", seen, want, len(want))
	}
	if (PermissionSet{PermReportsView: {}}).OpensBackOffice() != true {
		t.Error("reports.view alone opens the reports, so the back office")
	}
	if (PermissionSet{PermOrderOpen: {}, PermPaymentTake: {}, PermShiftManage: {}, PermKitchenWork: {}}).OpensBackOffice() {
		t.Error("the register's permissions, the shift's included, open no section of the back office")
	}
	if (PermissionSet{}).OpensBackOffice() {
		t.Error("a role with nothing opens the back office")
	}
}

// TestTheBackOfficeListIsTheScreensOwn: the sections and what each needs
// are the back office's (nav-logic.ts); the server's list is the same
// permissions, so the lock screen it serves lists exactly who can open one.
func TestTheBackOfficeListIsTheScreensOwn(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "web", "backoffice", "src", "shell", "nav-logic.ts"))
	if err != nil {
		t.Fatal(err)
	}
	var needs []Permission
	for _, m := range regexp.MustCompile(`needs:\s*"([a-z_.]+)"`).FindAllStringSubmatch(string(src), -1) {
		if p := Permission(m[1]); !slices.Contains(needs, p) {
			needs = append(needs, p)
		}
	}
	if len(needs) < 3 {
		t.Fatalf("found %v in nav-logic.ts; the scan is broken", needs)
	}
	slices.Sort(needs)
	ours := BackOfficePermissions()
	slices.Sort(ours)
	if !slices.Equal(needs, ours) {
		t.Errorf("the back office's sections need %v, the server's list is %v: change both", needs, ours)
	}
}

package people

import (
	"context"
	"errors"
	"testing"
)

// A second active person of a name in use is asked about, and kept only at
// the owner's word (EB-4, ADR-607): the sign-in screen and the reports name
// a person, so two of one name read the same there.
func TestAPersonOfANameInUseIsAsked(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner := f.cafe.people["Priya"].id
	cashier := f.cafe.roles["cashier"]
	asked := "There is already someone called Asha. On the sign-in screen and in the reports the two would read the same."

	_, err := f.s.AddStaff(ctx, f.cafe.id, owner, StaffInput{Name: " ASHA ", RoleID: cashier, PIN: "1357"})
	refusedOnName(t, "a second Asha", err, asked)
	twin, err := f.s.AddStaff(ctx, f.cafe.id, owner, StaffInput{Name: " ASHA ", RoleID: cashier, PIN: "1357", SameName: true})
	if err != nil {
		t.Fatalf("a second Asha kept: %v", err)
	}
	if p := f.person(t, f.cafe, twin); p.Name != "ASHA" || !p.Active {
		t.Errorf("kept = %+v", p)
	}

	// Kept once, neither is asked again when saved under its own name.
	for name, id := range map[string]string{"Asha": f.cafe.people["Asha"].publicID, "ASHA": twin} {
		if err := f.s.UpdateStaff(ctx, f.cafe.id, owner, id, StaffInput{Name: name, RoleID: f.cafe.roles["waiter"]}); err != nil {
			t.Errorf("%s saved again under their own name: %v", name, err)
		}
	}

	// A rename into another's name is asked.
	meera := f.cafe.people["Meera"].publicID
	err = f.s.UpdateStaff(ctx, f.cafe.id, owner, meera, StaffInput{Name: "priya", RoleID: f.cafe.roles["manager"]})
	refusedOnName(t, "Meera renamed priya", err,
		"There is already someone called Priya. On the sign-in screen and in the reports the two would read the same.")
	if got := f.person(t, f.cafe, meera).Name; got != "Meera" {
		t.Errorf("refused, Meera is now %q", got)
	}

	// A deactivated person's name is free; another venue's is apart.
	if err := f.s.SetStaffActive(ctx, f.cafe.id, owner, meera, false); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Meera", "Ravi"} {
		if _, err := f.s.AddStaff(ctx, f.cafe.id, owner, StaffInput{Name: name, RoleID: cashier, PIN: "2468"}); err != nil {
			t.Errorf("adding %s: %v", name, err)
		}
	}
}

func refusedOnName(t *testing.T, what string, err error, message string) {
	t.Helper()
	var invalid *Invalid
	if !errors.Is(err, ErrNameInUse) || !errors.As(err, &invalid) || invalid.Field != "name" || invalid.Message != message {
		t.Errorf("%s: err = %v, want ErrNameInUse on name saying %q", what, err, message)
	}
}

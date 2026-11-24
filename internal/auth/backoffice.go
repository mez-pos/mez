package auth

import "slices"

// backOffice is what opens a section of the back office (Phase 20 Task 30d,
// EB-2, ADR-611): each section needs one of these, as the back office's
// own map says (web/backoffice/src/shell/nav-logic.ts, held to this list by
// TestTheBackOfficeListIsTheScreensOwn). Its dashboard needs none, but a
// dashboard with no section behind it shows a cashier "Nothing needs
// attention" while the owner's shows two things: the back office is for
// those who can open something in it.
var backOffice = []Permission{PermDeviceManage, PermStaffManage, PermMenuEdit, PermSettingsEdit, PermReportsView, PermStockManage}

// BackOfficePermissions is every permission that opens a section of the
// back office.
func BackOfficePermissions() []Permission { return slices.Clone(backOffice) }

// OpensBackOffice reports whether a role holding the set opens any section
// of the back office: its lock screen lists only such people.
func (s PermissionSet) OpensBackOffice() bool {
	return slices.ContainsFunc(backOffice, s.Has)
}

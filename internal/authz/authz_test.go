package authz

import "testing"

func TestPermissionMatrix(t *testing.T) {
	admin := Principal{Role: RoleAdmin}
	prof := Principal{Role: RoleProfessional}
	rec := Principal{Role: RoleReception}

	if !admin.Can(ActionSettingsManage) || !admin.Can(ActionTeamManage) || !admin.Can(ActionExport) {
		t.Fatal("admin should manage settings, team and export")
	}
	if prof.Can(ActionSettingsManage) || prof.Can(ActionTeamManage) || prof.Can(ActionServiceManage) {
		t.Fatal("professional must not manage settings/team/services")
	}
	if !prof.Can(ActionBookingCreate) || !prof.Can(ActionBlockCreate) {
		t.Fatal("professional should create bookings and blocks")
	}
	if !rec.Can(ActionBookingCreate) || !rec.Can(ActionBookingCancel) {
		t.Fatal("reception should create and cancel bookings")
	}
	if rec.Can(ActionBlockCreate) || rec.Can(ActionSettingsManage) || rec.Can(ActionAuditRead) {
		t.Fatal("reception must not block, manage settings or read audit")
	}
}

func TestProviderScope(t *testing.T) {
	id := int64(7)
	prof := Principal{Role: RoleProfessional, ProviderID: &id}
	if !prof.CanAccessProvider(7) {
		t.Fatal("professional should access own provider")
	}
	if prof.CanAccessProvider(8) {
		t.Fatal("professional must not access another provider")
	}
	if !(Principal{Role: RoleReception}).CanAccessProvider(8) {
		t.Fatal("reception should access any provider")
	}
	if (Principal{Role: RoleProfessional}).CanAccessProvider(7) {
		t.Fatal("professional without provider link must not access")
	}
}

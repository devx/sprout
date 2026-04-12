package auth

import "testing"

func TestResolveRolePrefersMostPrivilegedMatch(t *testing.T) {
	claims := Claims{
		Subject: "user-1",
		Groups:  []string{"sprout-viewers", "sprout-admins"},
	}

	role := ResolveRole(claims, map[string]Role{
		"sprout-viewers": RoleViewer,
		"sprout-admins":  RoleAdmin,
	})

	if role != RoleAdmin {
		t.Fatalf("expected admin role, got %q", role)
	}
}

func TestAllowedRejectsViewerWrite(t *testing.T) {
	if Allowed(RoleViewer, PermissionWrite) {
		t.Fatalf("expected viewer write to be denied")
	}
	if !Allowed(RoleOperator, PermissionOperate) {
		t.Fatalf("expected operator operate to be allowed")
	}
}

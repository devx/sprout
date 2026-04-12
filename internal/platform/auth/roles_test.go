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

func TestResolveRoleDefaultsToNone(t *testing.T) {
	role := ResolveRole(Claims{
		Subject: "user-1",
		Groups:  []string{"unmapped-group"},
	}, map[string]Role{
		"sprout-admins": RoleAdmin,
	})

	if role != RoleNone {
		t.Fatalf("expected none role, got %q", role)
	}
}

func TestResolveSiteRolesParsesSiteScopedGroups(t *testing.T) {
	roles := ResolveSiteRoles(Claims{
		Subject: "user-1",
		Groups: []string{
			"sprout-site:site-a:viewer",
			"sprout-site:site-a:operator",
			"sprout-site:site-b:admin",
		},
	})

	if roles["site-a"] != RoleOperator {
		t.Fatalf("expected site-a operator, got %q", roles["site-a"])
	}
	if roles["site-b"] != RoleAdmin {
		t.Fatalf("expected site-b admin, got %q", roles["site-b"])
	}
}

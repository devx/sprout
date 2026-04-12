package auth

import "strings"

type Role string

const (
	RoleNone     Role = "none"
	RoleViewer   Role = "viewer"
	RoleOperator Role = "operator"
	RoleAdmin    Role = "admin"
)

type Permission string

const (
	PermissionRead    Permission = "read"
	PermissionWrite   Permission = "write"
	PermissionOperate Permission = "operate"
	PermissionAdmin   Permission = "admin"
)

type Claims struct {
	Subject string
	Groups  []string
}

func ResolveRole(claims Claims, mapping map[string]Role) Role {
	role := RoleNone
	for _, group := range claims.Groups {
		if mapped, ok := mapping[group]; ok && roleWeight(mapped) > roleWeight(role) {
			role = mapped
		}
	}
	return role
}

func ResolveSiteRoles(claims Claims) map[string]Role {
	roles := map[string]Role{}
	for _, group := range claims.Groups {
		const prefix = "sprout-site:"
		if !strings.HasPrefix(group, prefix) {
			continue
		}
		parts := strings.Split(group, ":")
		if len(parts) != 3 {
			continue
		}
		siteID := parts[1]
		role := Role(parts[2])
		if roleWeight(role) > roleWeight(roles[siteID]) {
			roles[siteID] = role
		}
	}
	return roles
}

func Allowed(role Role, permission Permission) bool {
	switch role {
	case RoleAdmin:
		return true
	case RoleOperator:
		return permission == PermissionRead || permission == PermissionWrite || permission == PermissionOperate
	case RoleViewer:
		return permission == PermissionRead
	case RoleNone:
		return false
	default:
		return false
	}
}

func roleWeight(role Role) int {
	switch role {
	case RoleAdmin:
		return 3
	case RoleOperator:
		return 2
	case RoleViewer:
		return 1
	case RoleNone:
		return 0
	default:
		return 0
	}
}

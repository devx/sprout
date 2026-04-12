package auth

type Role string

const (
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
	role := RoleViewer
	for _, group := range claims.Groups {
		if mapped, ok := mapping[group]; ok && roleWeight(mapped) > roleWeight(role) {
			role = mapped
		}
	}
	return role
}

func Allowed(role Role, permission Permission) bool {
	switch role {
	case RoleAdmin:
		return true
	case RoleOperator:
		return permission == PermissionRead || permission == PermissionWrite || permission == PermissionOperate
	case RoleViewer:
		return permission == PermissionRead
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
	default:
		return 0
	}
}

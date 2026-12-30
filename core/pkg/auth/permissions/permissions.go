package permissions

import "fmt"

// GetPermissionsByRole returns a list of permissions for a given role
func GetPermissionsByRole(role string) ([]string, error) {
	switch role {
	case "admin":
		return []string{
			BasicPermission,
			AdminPermission,

			UserReadPermission,
			UserCreatePermission,
			UserUpdatePermission,
			UserDeletePermission,

			OperationReadPermission,
			OperationCreatePermission,
			OperationUpdatePermission,
			OperationDeletePermission,

			SessionReadPermission,
			SessionRevokePermission,

			ModuleReadPermission,
			ModuleDeletePermission,
			ModuleCredentialsManagePermission,
			ModuleConfigReadPermission,
			ModuleConfigWritePermission,
			ModuleActionInvokePermission,
			ModuleActionInvokeHighPermission,
			ModuleLogsReadPermission,

			StorageReadPermission,
			StorageManagePermission,
		}, nil
	case "user":
		return userPermissions(), nil
	case RoleModuleDeveloper:
		// A user who also manages modules: the Modules page and everything
		// on it (configuration, actions high-risk ones too, logs, removing
		// an instance), nothing else an admin holds.
		return append(userPermissions(),
			ModuleReadPermission,
			ModuleDeletePermission,
			ModuleCredentialsManagePermission,
			ModuleConfigReadPermission,
			ModuleConfigWritePermission,
			ModuleActionInvokePermission,
			ModuleActionInvokeHighPermission,
			ModuleLogsReadPermission,
		), nil
	default:
		return nil, fmt.Errorf("role '%v' does not exist", role)
	}
}

// HasPermission checks if the role has the specific permission
// RoleModuleDeveloper is the role of a user who develops modules: a user's
// permissions and module management's.
const RoleModuleDeveloper = "module_developer"

// userPermissions are a user's: their own profile and sessions, and taking
// part in operations.
func userPermissions() []string {
	return []string{
		BasicPermission,

		UserUpdateOwnPermission,

		OperationReadPermission,
		OperationMemberPermission,

		SessionReadOwnPermission,
		SessionRevokeOwnPermission,
	}
}

func HasPermission(role string, permission string) (bool, error) {
	perms, err := GetPermissionsByRole(role)
	if err != nil {
		return false, err
	}

	for _, p := range perms {
		if p == AdminPermission {
			return true, nil
		}
		if p == permission {
			return true, nil
		}
	}
	return false, nil
}

// GetPermissionsForRoles aggregates and deduplicates permissions across
// multiple roles. Unknown roles are silently skipped.
func GetPermissionsForRoles(roles []string) []string {
	seen := make(map[string]struct{})
	var perms []string
	for _, role := range roles {
		rp, err := GetPermissionsByRole(role)
		if err != nil {
			continue
		}
		for _, p := range rp {
			if _, ok := seen[p]; !ok {
				seen[p] = struct{}{}
				perms = append(perms, p)
			}
		}
	}
	return perms
}

// HasPermissionForRoles checks if any of the given roles grants the permission.
func HasPermissionForRoles(roles []string, permission string) bool {
	for _, role := range roles {
		ok, _ := HasPermission(role, permission)
		if ok {
			return true
		}
	}
	return false
}

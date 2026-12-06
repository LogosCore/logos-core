package permissions

import (
	"slices"
	"testing"
)

// A module developer: a user's permissions and every module one, none
// else of an admin's.
func TestModuleDeveloper(t *testing.T) {
	user, err := GetPermissionsByRole("user")
	if err != nil {
		t.Fatal(err)
	}
	dev, err := GetPermissionsByRole(RoleModuleDeveloper)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range user {
		if !slices.Contains(dev, p) {
			t.Errorf("a module developer lacks the user's %q", p)
		}
	}
	for _, p := range []string{ModuleReadPermission, ModuleDeletePermission, ModuleConfigReadPermission, ModuleConfigWritePermission,
		ModuleActionInvokePermission, ModuleActionInvokeHighPermission, ModuleLogsReadPermission} {
		if ok, _ := HasPermission(RoleModuleDeveloper, p); !ok {
			t.Errorf("a module developer lacks %q", p)
		}
	}
	for _, p := range []string{AdminPermission, UserReadPermission, UserCreatePermission, OperationCreatePermission, OperationDeletePermission,
		SessionReadPermission, StorageReadPermission, StorageManagePermission} {
		if ok, _ := HasPermission(RoleModuleDeveloper, p); ok {
			t.Errorf("a module developer holds the admin's %q", p)
		}
	}
	// The user role is as it was: no module permission.
	if ok, _ := HasPermission("user", ModuleReadPermission); ok {
		t.Error("a user reads modules")
	}
	// Its slice is its own: a module developer's appends do not reach the user's.
	if again, _ := GetPermissionsByRole("user"); len(again) != len(user) {
		t.Errorf("the user's permissions changed: %v", again)
	}
}

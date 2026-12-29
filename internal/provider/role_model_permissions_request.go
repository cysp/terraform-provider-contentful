package provider

import (
	"maps"
	"slices"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ToRolePermissions(path path.Path, permissions map[string][]types.String) (cm.RolePermissions, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	if permissions == nil {
		diags.AddAttributeError(
			path,
			"Unexpected null permissions",
			"Permissions are required.",
		)

		return nil, diags
	}

	rolePermissionsItems := make(cm.RolePermissions, len(permissions))

	for _, key := range slices.Sorted(maps.Keys(permissions)) {
		itemPath := path.AtMapKey(key)

		permissionsItem, permissionsItemDiags := ToRolePermissionsItem(itemPath, permissions[key])
		diags.Append(permissionsItemDiags...)

		if !permissionsItemDiags.HasError() {
			rolePermissionsItems[key] = permissionsItem
		}
	}

	if diags.HasError() {
		return nil, diags
	}

	return rolePermissionsItems, diags
}

func ToRolePermissionsItem(path path.Path, value []types.String) (cm.RolePermissionsItem, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	if value == nil {
		diags.AddAttributeError(
			path,
			"Unexpected null permission values",
			"Permission values cannot be null.",
		)

		return cm.RolePermissionsItem{}, diags
	}

	permissionValues, valueDiags := knownStringListElements(path, value)
	diags.Append(valueDiags...)

	if valueDiags.HasError() {
		return cm.RolePermissionsItem{}, diags
	}

	diags.Append(validateRolePermissionValues(path, len(permissionValues), permissionValues)...)

	if diags.HasError() {
		return cm.RolePermissionsItem{}, diags
	}

	if len(permissionValues) == 1 && permissionValues[0] == "all" {
		return cm.NewStringRolePermissionsItem("all"), diags
	}

	return cm.NewStringArrayRolePermissionsItem(permissionValues), diags
}

func validateRolePermissionValues(path path.Path, valueCount int, values []string) diag.Diagnostics {
	diags := diag.Diagnostics{}

	if valueCount != 1 && slices.Contains(values, "all") {
		diags.AddAttributeError(
			path,
			"Invalid permission values",
			`"all" must be specified by itself. Remove "all" or the other permission values from this list.`,
		)
	}

	return diags
}

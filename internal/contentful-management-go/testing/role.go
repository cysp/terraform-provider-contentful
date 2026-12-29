package cmtesting

import (
	"maps"
	"slices"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
)

func NewRoleFromFields(spaceID, roleID string, roleFields cm.RoleData) cm.Role {
	role := cm.Role{
		Sys: cm.NewRoleSys(spaceID, roleID),
	}

	UpdateRoleFromFields(&role, roleFields)

	return role
}

func UpdateRoleFromFields(role *cm.Role, roleFields cm.RoleData) {
	role.Name = roleFields.Name
	role.Description = roleFields.Description
	role.Permissions = maps.Clone(roleFields.Permissions)
	role.Policies = slices.Clone(roleFields.Policies)
}

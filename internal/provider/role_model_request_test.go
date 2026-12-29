package provider_test

import (
	"slices"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

func TestRoleModelRoundTripToRoleData(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	entryConstraint := testJSON(map[string]any{
		"and": []map[string]any{
			{"equals": []any{map[string]string{"doc": "sys.type"}, "Entry"}},
		},
	})
	stagingConstraint := testJSON(map[string]any{
		"and": []map[string]any{
			{"equals": []any{map[string]string{"doc": "sys.type"}, "Environment"}},
			{"equals": []any{map[string]string{"doc": "sys.id"}, "staging"}},
		},
	})

	model := DiagsNoErrorsMust(NewRoleResourceModelFromResponse(ctx, cm.Role{
		Sys:         cm.NewRoleSys("space", "abcdef"),
		Name:        "Staging editor",
		Description: cm.NewOptNilString("Edit staging Entries and manage API keys"),
		Permissions: map[string]cm.RolePermissionsItem{
			"ContentDelivery": cm.NewStringRolePermissionsItem("all"),
			"ContentModel":    cm.NewStringArrayRolePermissionsItem([]string{"read"}),
			"Environments":    cm.NewStringArrayRolePermissionsItem([]string{}),
		},
		Policies: []cm.RolePolicy{
			{
				Effect:     "allow",
				Actions:    cm.NewStringRolePolicyActions("all"),
				Constraint: []byte(entryConstraint),
			},
			{
				Effect:     "deny",
				Actions:    cm.NewStringArrayRolePolicyActions([]string{"delete"}),
				Constraint: []byte(entryConstraint),
			},
			{
				Effect:     "allow",
				Actions:    cm.NewStringArrayRolePolicyActions([]string{"access"}),
				Constraint: []byte(stagingConstraint),
			},
		},
	}))

	assert.Equal(t, "Staging editor", model.Name.ValueString())
	assert.Equal(t, "Edit staging Entries and manage API keys", model.Description.ValueString())
	assert.Equal(t, "abcdef", model.RoleID.ValueString())

	req, diags := model.ToRoleData()

	require.Empty(t, diags)

	wantEntry := map[string]any{
		"and": []map[string]any{
			{"equals": []any{map[string]string{"doc": "sys.type"}, "Entry"}},
		},
	}
	wantStaging := map[string]any{
		"and": []map[string]any{
			{"equals": []any{map[string]string{"doc": "sys.type"}, "Environment"}},
			{"equals": []any{map[string]string{"doc": "sys.id"}, "staging"}},
		},
	}
	assert.JSONEq(t, testJSON(map[string]any{
		"name":        "Staging editor",
		"description": "Edit staging Entries and manage API keys",
		"permissions": map[string]any{
			"ContentDelivery": "all",
			"ContentModel":    []string{"read"},
			"Environments":    []string{},
		},
		"policies": []map[string]any{
			{"effect": "allow", "actions": "all", "constraint": wantEntry},
			{"effect": "deny", "actions": []string{"delete"}, "constraint": wantEntry},
			{"effect": "allow", "actions": []string{"access"}, "constraint": wantStaging},
		},
	}), testJSON(&req))
}

func TestRoleRequestRejectsUnresolvedValues(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		mutate        func(*RoleModel)
		expectedPaths []string
	}{
		"null name": {
			mutate: func(model *RoleModel) {
				model.Name = types.StringNull()
			},
			expectedPaths: []string{"name"},
		},
		"unknown name": {
			mutate: func(model *RoleModel) {
				model.Name = types.StringUnknown()
			},
			expectedPaths: []string{"name"},
		},
		"unknown description": {
			mutate: func(model *RoleModel) {
				model.Description = types.StringUnknown()
			},
			expectedPaths: []string{"description"},
		},
		"null permissions": {
			mutate: func(model *RoleModel) {
				model.Permissions = nil
			},
			expectedPaths: []string{"permissions"},
		},
		"null permission values": {
			mutate: func(model *RoleModel) {
				model.Permissions = map[string][]types.String{
					"ContentModel": nil,
				}
			},
			expectedPaths: []string{`permissions["ContentModel"]`},
		},
		"null permission value": {
			mutate: func(model *RoleModel) {
				model.Permissions = map[string][]types.String{
					"ContentModel": {types.StringValue("read"), types.StringNull()},
				}
			},
			expectedPaths: []string{`permissions["ContentModel"][1]`},
		},
		"unknown permission value": {
			mutate: func(model *RoleModel) {
				model.Permissions = map[string][]types.String{
					"ContentModel": {types.StringValue("read"), types.StringUnknown()},
				}
			},
			expectedPaths: []string{`permissions["ContentModel"][1]`},
		},
		"null policies": {
			mutate: func(model *RoleModel) {
				model.Policies = nil
			},
			expectedPaths: []string{"policies"},
		},
		"null policy": {
			mutate: func(model *RoleModel) {
				model.Policies = []*RolePolicyValue{nil}
			},
			expectedPaths: []string{"policies[0]"},
		},
		"null policy effect": {
			mutate: func(model *RoleModel) {
				model.Policies = rolePoliciesWith(RolePolicyValue{
					Actions:    []types.String{types.StringValue("read")},
					Constraint: jsontypes.NewNormalizedNull(),
					Effect:     types.StringNull(),
				})
			},
			expectedPaths: []string{"policies[0].effect"},
		},
		"unknown policy effect": {
			mutate: func(model *RoleModel) {
				model.Policies = rolePoliciesWith(RolePolicyValue{
					Actions:    []types.String{types.StringValue("read")},
					Constraint: jsontypes.NewNormalizedNull(),
					Effect:     types.StringUnknown(),
				})
			},
			expectedPaths: []string{"policies[0].effect"},
		},
		"null policy actions": {
			mutate: func(model *RoleModel) {
				model.Policies = rolePoliciesWith(RolePolicyValue{
					Actions:    nil,
					Constraint: jsontypes.NewNormalizedNull(),
					Effect:     types.StringValue("allow"),
				})
			},
			expectedPaths: []string{"policies[0].actions"},
		},
		"null policy action": {
			mutate: func(model *RoleModel) {
				model.Policies = rolePoliciesWith(RolePolicyValue{
					Actions:    []types.String{types.StringValue("read"), types.StringNull()},
					Constraint: jsontypes.NewNormalizedNull(),
					Effect:     types.StringValue("allow"),
				})
			},
			expectedPaths: []string{"policies[0].actions[1]"},
		},
		"unknown policy action": {
			mutate: func(model *RoleModel) {
				model.Policies = rolePoliciesWith(RolePolicyValue{
					Actions:    []types.String{types.StringValue("read"), types.StringUnknown()},
					Constraint: jsontypes.NewNormalizedNull(),
					Effect:     types.StringValue("allow"),
				})
			},
			expectedPaths: []string{"policies[0].actions[1]"},
		},
		"unknown policy constraint": {
			mutate: func(model *RoleModel) {
				model.Policies = rolePoliciesWith(RolePolicyValue{
					Actions:    []types.String{types.StringValue("read")},
					Constraint: jsontypes.NewNormalizedUnknown(),
					Effect:     types.StringValue("allow"),
				})
			},
			expectedPaths: []string{"policies[0].constraint"},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model := validRoleRequestModel()
			test.mutate(&model)

			request, diags := model.ToRoleData()

			assert.Equal(t, cm.RoleData{}, request)
			require.True(t, diags.HasError())
			assert.Equal(t, test.expectedPaths, attributeDiagnosticPaths(t, diags))
		})
	}
}

func TestRoleRequestRejectsInvalidPolicyEffect(t *testing.T) {
	t.Parallel()

	model := validRoleRequestModel()
	model.Policies = append(model.Policies, &RolePolicyValue{
		Effect:  types.StringValue("read"),
		Actions: []types.String{types.StringValue("read")},
	})

	request, diags := model.ToRoleData()

	require.True(t, diags.HasError())
	assert.Equal(t, []string{"policies[1].effect"}, attributeDiagnosticPaths(t, diags))
	assert.Zero(t, request)
}

func TestRoleRequestAggregatesParentDiagnostics(t *testing.T) {
	t.Parallel()

	model := validRoleRequestModel()
	model.Name = types.StringUnknown()
	model.Description = types.StringUnknown()
	model.Permissions = nil
	model.Policies = nil

	request, diags := model.ToRoleData()

	assert.Equal(t, cm.RoleData{}, request)
	require.True(t, diags.HasError())
	assert.Equal(t, []string{"name", "description", "permissions", "policies"}, attributeDiagnosticPaths(t, diags))
}

// Permissions and policy actions share the same wire rule. Only a singleton
// "all" is scalar. Every other valid list preserves order and duplicates.
func TestRoleRequestActionLists(t *testing.T) {
	t.Parallel()

	ordinary := rapid.SampledFrom([]string{"read", "create", "future-value"})
	valid := rapid.OneOf(rapid.Just([]string{"all"}), rapid.SliceOfN(ordinary, 0, 6))
	wire := func(values []string) string {
		if slices.Equal(values, []string{"all"}) {
			return `"all"`
		}

		return testJSON(values)
	}

	rapid.Check(t, func(t *rapid.T) {
		permissions := valid.Draw(t, "permissions")
		actions := valid.Draw(t, "actions")
		model := validRoleRequestModel()
		model.Permissions["ContentModel"] = roleStringValues(permissions)
		model.Policies[0].Actions = roleStringValues(actions)

		request, diags := model.ToRoleData()
		require.Empty(t, diags)
		require.JSONEq(t, wire(permissions), testJSON(request.Permissions["ContentModel"]))
		require.Len(t, request.Policies, 1)
		require.JSONEq(t, wire(actions), testJSON(request.Policies[0].Actions))
		require.Nil(t, request.Policies[0].Constraint)

		// Put "all" anywhere, including after an otherwise valid prefix
		// or next to another "all". Neither failure may leak a partial write.
		siblings := rapid.SliceOfN(rapid.SampledFrom([]string{"all", "read", "create"}), 1, 5).Draw(t, "siblings")
		index := rapid.IntRange(0, len(siblings)).Draw(t, "all index")
		mixed := slices.Insert(siblings, index, "all")
		model.Permissions["ContentModel"] = roleStringValues(mixed)

		request, diags = model.ToRoleData()
		require.Zero(t, request)
		require.Equal(t, []string{`permissions["ContentModel"]`}, attributeDiagnosticPaths(t, diags))
		require.Equal(t, "Invalid permission values", diags.Errors()[0].Summary())
		require.Equal(t, `"all" must be specified by itself. Remove "all" or the other permission values from this list.`, diags.Errors()[0].Detail())

		model.Permissions["ContentModel"] = roleStringValues(permissions)
		model.Policies[0].Actions = roleStringValues(mixed)

		request, diags = model.ToRoleData()
		require.Zero(t, request)
		require.Equal(t, []string{"policies[0].actions"}, attributeDiagnosticPaths(t, diags))
		require.Equal(t, "Invalid policy actions", diags.Errors()[0].Summary())
		require.Equal(t, `"all" must be specified by itself. Remove "all" or the other policy actions from this list.`, diags.Errors()[0].Detail())
	})
}

func TestRoleRequestDescriptionStates(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		description types.String
		expected    cm.OptNilString
	}{
		"null": {
			description: types.StringNull(),
			expected:    cm.NewOptNilStringNull(),
		},
		"empty": {
			description: types.StringValue(""),
			expected:    cm.NewOptNilString(""),
		},
		"non-empty": {
			description: types.StringValue("description"),
			expected:    cm.NewOptNilString("description"),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model := validRoleRequestModel()
			model.Description = test.description

			request, diags := model.ToRoleData()

			require.False(t, diags.HasError(), diags.Errors())
			assert.Equal(t, test.expected, request.Description)
		})
	}
}

func validRoleRequestModel() RoleModel {
	return RoleModel{
		Name: types.StringValue("role"),
		Permissions: map[string][]types.String{
			"ContentModel": {types.StringValue("read")},
		},
		Policies: rolePoliciesWith(RolePolicyValue{
			Actions:    []types.String{types.StringValue("read")},
			Constraint: jsontypes.NewNormalizedNull(),
			Effect:     types.StringValue("allow"),
		}),
	}
}

func rolePoliciesWith(policy RolePolicyValue) []*RolePolicyValue {
	return []*RolePolicyValue{&policy}
}

func roleStringValues(values []string) []types.String {
	result := make([]types.String, len(values))
	for index, value := range values {
		result[index] = types.StringValue(value)
	}

	return result
}

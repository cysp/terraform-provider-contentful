package provider

import (
	"slices"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ToRolePolicies(path path.Path, policies []*RolePolicyValue) ([]cm.RolePolicy, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	if policies == nil {
		diags.AddAttributeError(
			path,
			"Unexpected null policies",
			"Policies are required.",
		)

		return nil, diags
	}

	rolePolicies := make([]cm.RolePolicy, 0, len(policies))

	for index, value := range policies {
		itemPath := path.AtListIndex(index)

		policy, policyDiags := ToRolePolicy(itemPath, value)
		diags.Append(policyDiags...)

		if !policyDiags.HasError() {
			rolePolicies = append(rolePolicies, policy)
		}
	}

	if diags.HasError() {
		return nil, diags
	}

	return rolePolicies, diags
}

func ToRolePolicy(path path.Path, policy *RolePolicyValue) (cm.RolePolicy, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	if policy == nil {
		diags.AddAttributeError(
			path,
			"Unexpected null policy",
			"Null policies cannot be sent to Contentful.",
		)

		return cm.RolePolicy{}, diags
	}

	effect, effectDiags := toRolePolicyEffect(path.AtName("effect"), policy.Effect)
	diags.Append(effectDiags...)

	actions, actionsDiags := ToRolePolicyActions(path.AtName("actions"), policy.Actions)
	diags.Append(actionsDiags...)

	constraint, constraintDiags := ToOptRolePolicyConstraint(path.AtName("constraint"), policy.Constraint)
	diags.Append(constraintDiags...)

	if diags.HasError() {
		return cm.RolePolicy{}, diags
	}

	return cm.RolePolicy{
		Effect:     effect,
		Actions:    actions,
		Constraint: constraint,
	}, diags
}

func toRolePolicyEffect(valuePath path.Path, value types.String) (cm.RolePolicyEffect, diag.Diagnostics) {
	raw, diags := requestRequiredString(value, valuePath)
	if diags.HasError() {
		return "", diags
	}

	effect := cm.RolePolicyEffect(raw)
	if effect.Validate() != nil {
		diags.AddAttributeError(valuePath, "Invalid policy effect", `Set the policy effect to "allow" or "deny".`)

		return "", diags
	}

	return effect, diags
}

func ToRolePolicyActions(path path.Path, actions []types.String) (cm.RolePolicyActions, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	if actions == nil {
		diags.AddAttributeError(
			path,
			"Unexpected null policy actions",
			"Policy actions are required.",
		)

		return cm.RolePolicyActions{}, diags
	}

	actionsStrings, actionDiags := knownStringListElements(path, actions)
	diags.Append(actionDiags...)

	if actionDiags.HasError() {
		return cm.RolePolicyActions{}, diags
	}

	diags.Append(validateRolePolicyActions(path, len(actionsStrings), actionsStrings)...)

	if diags.HasError() {
		return cm.RolePolicyActions{}, diags
	}

	if len(actionsStrings) == 1 && actionsStrings[0] == "all" {
		return cm.NewStringRolePolicyActions("all"), diags
	}

	return cm.NewStringArrayRolePolicyActions(actionsStrings), diags
}

func validateRolePolicyActions(path path.Path, actionCount int, actions []string) diag.Diagnostics {
	diags := diag.Diagnostics{}

	if actionCount != 1 && slices.Contains(actions, "all") {
		diags.AddAttributeError(
			path,
			"Invalid policy actions",
			`"all" must be specified by itself. Remove "all" or the other policy actions from this list.`,
		)
	}

	return diags
}

func ToOptRolePolicyConstraint(path path.Path, constraint jsontypes.Normalized) (jx.Raw, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	if constraint.IsNull() {
		return nil, diags
	}

	if constraint.IsUnknown() {
		diags.AddAttributeError(
			path,
			"Unexpected unknown policy constraint",
			"The policy constraint must be known before it can be sent to Contentful.",
		)

		return nil, diags
	}

	constraintValue := []byte(constraint.ValueString())

	return constraintValue, diags
}

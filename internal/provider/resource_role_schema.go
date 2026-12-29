package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Check the planned value so an update can keep an ignored policy while
// a replacement checks the configured effect before deleting the old Role.
type rolePolicyEffectPlanModifier struct{}

func (rolePolicyEffectPlanModifier) Description(context.Context) string {
	return "Check known policy effects when planning a Role write."
}

func (m rolePolicyEffectPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (rolePolicyEffectPlanModifier) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}

	_, diags := toRolePolicyEffect(req.Path, req.PlanValue)
	resp.Diagnostics.Append(diags...)
}

type rolePermissionValuesValidator struct{}

func (rolePermissionValuesValidator) Description(context.Context) string {
	return `"all" must be the only value in a permission value list`
}

func (v rolePermissionValuesValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (rolePermissionValuesValidator) ValidateList(_ context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	values, valueCount, ok := knownStringListValuesForValidation(req.ConfigValue)
	if !ok {
		return
	}

	resp.Diagnostics.Append(validateRolePermissionValues(req.Path, valueCount, values)...)
}

type rolePolicyActionsValidator struct{}

func (rolePolicyActionsValidator) Description(context.Context) string {
	return `"all" must be the only action in a policy action list`
}

func (v rolePolicyActionsValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (rolePolicyActionsValidator) ValidateList(_ context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	actions, actionCount, ok := knownStringListValuesForValidation(req.ConfigValue)
	if !ok {
		return
	}

	resp.Diagnostics.Append(validateRolePolicyActions(req.Path, actionCount, actions)...)
}

func knownStringListValuesForValidation(value types.List) ([]string, int, bool) {
	if value.IsNull() || value.IsUnknown() {
		return nil, 0, false
	}

	elements := value.Elements()
	values := make([]string, 0, len(elements))

	for _, element := range elements {
		stringValue, ok := element.(types.String)
		if !ok || stringValue.IsNull() {
			return nil, 0, false
		}

		if stringValue.IsUnknown() {
			continue
		}

		values = append(values, stringValue.ValueString())
	}

	return values, len(elements), true
}

func RoleResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Description: "Manages a Contentful Role in a space, including permissions and policies that allow or deny access to content and settings.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Composite Terraform resource identifier in `space_id/role_id` form.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"space_id": schema.StringAttribute{
				Description: "ID of the space where the role exists. Changing this value replaces the resource.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"role_id": schema.StringAttribute{
				Description: "System ID of the role.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the role.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "Description of the role.",
				Optional:    true,
			},
			"permissions": schema.MapAttribute{
				Description: "Map of Contentful permission names to their values. Use `[]` to disable a permission and `[\"read\"]` for read-only access. `Settings` and `Environments` do not support `[\"read\"]`. Both `[\"manage\"]` and `[\"all\"]` grant read and write access. Specify `\"all\"` alone in its list. The provider sends it as the scalar `\"all\"`.",
				ElementType: types.ListType{ElemType: types.StringType},
				Required:    true,
				Validators: []validator.Map{
					mapvalidator.NoNullValues(),
					mapvalidator.ValueListsAre(
						listvalidator.NoNullValues(),
						rolePermissionValuesValidator{},
					),
				},
			},
			"policies": schema.ListNestedAttribute{
				Description: "Policies that allow or deny actions on selected resources. For [selected environments](https://www.contentful.com/developers/docs/tutorials/general/managing-access-to-environments/), set `Environments = []` in `permissions`. Use an `allow` policy with `actions = [\"access\"]` and a `constraint` matching the environment or alias IDs. `Environments = [\"all\"]` in [any assigned role](https://www.contentful.com/help/environments/environments-permissions/) overrides that selection and grants full access to sandbox content.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: RolePolicyValue{}.SchemaAttributes(),
				},
				Required: true,
				Validators: []validator.List{
					listvalidator.NoNullValues(),
				},
			},
			"timeouts": timeouts.Attributes(ctx, crudTimeoutOptions()),
		},
	}
}

func (v RolePolicyValue) SchemaAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"actions": schema.ListAttribute{
			Description: "Actions that the policy allows or denies. Terraform `[\"all\"]` sends Contentful’s scalar `\"all\"`, which aliases the content actions `read`, `create`, `update`, `delete`, `archive`, `unarchive`, `publish`, and `unpublish`; use `[\"access\"]` for environment access. `\"all\"` must be the only action in the list.",
			ElementType: types.StringType,
			Required:    true,
			Validators: []validator.List{
				listvalidator.NoNullValues(),
				rolePolicyActionsValidator{},
			},
		},
		"constraint": schema.StringAttribute{
			Description: "Contentful policy constraint encoded as a JSON object with `jsonencode(...)`. Defines which resources or parts of a resource the policy applies to.",
			CustomType:  jsontypes.NormalizedType{},
			Optional:    true,
		},
		"effect": schema.StringAttribute{
			Description:   "Policy effect: `allow` or `deny` for the specified actions.",
			PlanModifiers: []planmodifier.String{rolePolicyEffectPlanModifier{}},
			Required:      true,
		},
	}
}

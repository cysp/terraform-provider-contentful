package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func (*contentTypeResource) UpgradeState(context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{0: {StateUpgrader: upgradeContentTypeValidations}}
}

// Rewrite only the two schema-v0 validation lists. Older v0 releases can
// lack optional or computed fields introduced before this schema version bump.
func upgradeContentTypeValidations(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
	if req.RawState == nil || len(req.RawState.JSON) == 0 {
		resp.Diagnostics.AddError("Cannot upgrade Content Type state", "Expected JSON state from the previous Content Type resource.")

		return
	}

	prior, err := readValidationJSON(string(req.RawState.JSON))
	if err != nil {
		resp.Diagnostics.AddError("Cannot read prior Content Type state", err.Error())

		return
	}

	root, _ := prior.(map[string]any)

	fields, _ := root["fields"].([]any)
	for i, field := range fields {
		obj, _ := field.(map[string]any)
		valuePath := path.Root("fields").AtListIndex(i)
		upgradeContentTypeRuleList(obj, valuePath.AtName("validations"), &resp.Diagnostics)
		items, _ := obj["items"].(map[string]any)
		upgradeContentTypeRuleList(items, valuePath.AtName("items").AtName("validations"), &resp.Diagnostics)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	upgraded, err := json.Marshal(prior)
	if err != nil {
		resp.Diagnostics.AddError("Cannot encode upgraded Content Type state", err.Error())

		return
	}

	raw, err := tftypes.ValueFromJSONWithOpts(upgraded, resp.State.Schema.Type().TerraformType(ctx), tftypes.ValueFromJSONOpts{})
	if err != nil {
		resp.Diagnostics.AddError("Cannot upgrade Content Type state", err.Error())

		return
	}

	resp.State.Raw = raw
}

func upgradeContentTypeRuleList(parent map[string]any, listPath path.Path, diags *diag.Diagnostics) {
	if parent["validations"] == nil {
		return
	}

	list, ok := parent["validations"].([]any)
	if !ok {
		diags.AddAttributeError(listPath, "Cannot upgrade validation list", "Expected an ordered list of JSON strings in prior state.")

		return
	}

	for i, item := range list {
		valuePath := listPath.AtListIndex(i)

		str, ok := item.(string)
		if !ok {
			diags.AddAttributeError(valuePath, "Cannot upgrade validation rule", "Expected one JSON object string in prior state.")

			continue
		}

		value, err := readValidationJSON(str)
		if err != nil {
			diags.AddAttributeError(valuePath, "Cannot upgrade validation rule", fmt.Sprintf("Invalid prior validation: %s.", err))

			continue
		}

		list[i] = ruleShape.fromWire(value, valuePath, diags)
	}
}

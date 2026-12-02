package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// saveTimeoutOnlyUpdate handles edits confined to Terraform timeouts. Callers
// with pending lifecycle work or write-only inputs must decide those separately.
func saveTimeoutOnlyUpdate(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse, identityNames []string) bool {
	timeoutPath := path.Root("timeouts")

	var plannedTimeouts, priorTimeouts timeouts.Value
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, timeoutPath, &plannedTimeouts)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, timeoutPath, &priorTimeouts)...)

	if resp.Diagnostics.HasError() {
		return true
	}

	if plannedTimeouts.Equal(priorTimeouts) {
		return false
	}

	var planned, prior, config types.Object
	resp.Diagnostics.Append(req.Plan.Get(ctx, &planned)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return true
	}

	plan, state, configured := planned.Attributes(), prior.Attributes(), config.Attributes()

	for name, attribute := range req.Plan.Schema.GetAttributes() {
		if name == "timeouts" || plan[name].Equal(state[name]) {
			continue
		}

		// Terraform can leave computed observations unknown on any update.
		// An omitted Optional+Computed field can also remain unknown when
		// there was no prior value for UseStateForUnknown to preserve.
		if attribute.IsComputed() && plan[name].IsUnknown() &&
			(!attribute.IsOptional() || (state[name].IsNull() && configured[name].IsNull())) {
			continue
		}

		return false
	}

	_, timeoutDiags := plannedTimeouts.Update(ctx, defaultResourceOperationTimeout)
	resp.Diagnostics.Append(timeoutDiags...)

	if resp.Diagnostics.HasError() {
		return true
	}

	encoded := req.State
	resp.Diagnostics.Append(encoded.SetAttribute(ctx, timeoutPath, plannedTimeouts)...)

	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(setEncodedResourceState(ctx, resp.Identity, &resp.State, identityNames, encoded)...)
	}

	return true
}

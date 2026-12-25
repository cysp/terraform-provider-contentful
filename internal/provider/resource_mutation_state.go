package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func addMissingGeneratedIDError(diags *diag.Diagnostics, attribute string) {
	diags.AddAttributeError(path.Root(attribute), "Missing generated resource ID",
		"Contentful returned an empty ID. Terraform cannot track the new resource. Check Contentful for the resource before retrying creation.")
}

// setResourceMutationState sets representable response values while retaining
// the endpoint actually mutated. endpoint contains addressed path components and
// supplied creation IDs; generated IDs and related-resource references remain
// response-owned.
// Publication diagnostics are separate so versioned callers can clear their lock
// token after local publication succeeds and before reporting a contradiction.
func setResourceMutationState(
	ctx context.Context,
	identity *tfsdk.ResourceIdentity,
	state *tfsdk.State,
	identityAttributeNames []string,
	stateModel any,
	resourceName string,
	endpoint map[string]string,
) (diag.Diagnostics, diag.Diagnostics) {
	encoded := *state

	diags := encoded.Set(ctx, stateModel)
	if diags.HasError() {
		return diags, nil
	}

	reconciler := mutationResponseReconciler{resourceName: resourceName}

	components := make([]string, 0, len(identityAttributeNames))
	for _, attributeName := range identityAttributeNames {
		attributePath := path.Root(attributeName)

		var value types.String
		diags.Append(encoded.GetAttribute(ctx, attributePath, &value)...)

		if diags.HasError() {
			return diags, nil
		}

		if requested, owned := endpoint[attributeName]; owned {
			reconciler.pinIdentity(attributePath, types.StringValue(requested), value, &value)
			diags.Append(encoded.SetAttribute(ctx, attributePath, value)...)

			if diags.HasError() {
				return diags, nil
			}
		} else if value.ValueString() == "" {
			addMissingGeneratedIDError(&diags, attributeName)

			return diags, nil
		}

		components = append(components, value.ValueString())
	}

	diags.Append(encoded.SetAttribute(ctx, path.Root("id"), NewIDIdentityModelFromMultipartID(components...).ID)...)

	if diags.HasError() {
		return diags, nil
	}

	diags.Append(setEncodedResourceState(ctx, identity, state, identityAttributeNames, encoded)...)

	return diags, reconciler.diagnostics
}

// setResourceMutationStateAndVersion sets recovery state and identity before
// recording or revoking the version. Encoding errors leave private data unchanged;
// private-write errors do not suppress the response's identity contradictions.
func setResourceMutationStateAndVersion(
	ctx context.Context,
	identity *tfsdk.ResourceIdentity,
	state *tfsdk.State,
	private PrivateProviderData,
	identityAttributeNames []string,
	stateModel any,
	resourceName string,
	endpoint map[string]string,
	version int,
) diag.Diagnostics {
	diags, identityDiags := setResourceMutationState(ctx, identity, state, identityAttributeNames, stateModel, resourceName, endpoint)
	if diags.HasError() {
		return diags
	}

	diags.Append(setResourceMutationVersion(ctx, private, version, !identityDiags.HasError())...)
	diags.Append(identityDiags...)

	return diags
}

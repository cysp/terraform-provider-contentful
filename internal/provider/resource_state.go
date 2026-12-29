package provider

import (
	"context"
	"maps"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// An older Create could save an empty generated ID. A 404 on a path
// missing that ID cannot establish that the managed object is gone.
func checkResourceID(diags *diag.Diagnostics, attribute string, id types.String) {
	if !diags.HasError() && id.ValueString() == "" {
		diags.AddAttributeError(path.Root(attribute), "Missing resource ID",
			"Terraform cannot address this resource without its Contentful ID. Identify the object in Contentful before repairing the state binding.")
	}
}

// Set the response state and identity together after both encodings succeed.
func setResourceIdentityAndState(
	ctx context.Context,
	identity *tfsdk.ResourceIdentity,
	state *tfsdk.State,
	identityAttributeNames []string,
	stateModel any,
) diag.Diagnostics {
	encoded := *state

	diags := encoded.Set(ctx, stateModel)
	if diags.HasError() {
		return diags
	}

	diags.Append(setEncodedResourceState(ctx, identity, state, identityAttributeNames, encoded)...)

	return diags
}

func setEncodedResourceState(
	ctx context.Context,
	identity *tfsdk.ResourceIdentity,
	state *tfsdk.State,
	identityAttributeNames []string,
	encoded tfsdk.State,
) diag.Diagnostics {
	newIdentity, diags := resourceIdentityFromState(ctx, identity, encoded, identityAttributeNames)
	if !diags.HasError() {
		*identity, *state = newIdentity, encoded
	}

	return diags
}

func resourceIdentityFromState(
	ctx context.Context,
	identity *tfsdk.ResourceIdentity,
	state tfsdk.State,
	identityAttributeNames []string,
) (tfsdk.ResourceIdentity, diag.Diagnostics) {
	if identity == nil {
		return tfsdk.ResourceIdentity{}, diag.Diagnostics{
			diag.NewErrorDiagnostic(
				"Missing resource identity",
				"The provider could not set resource identity because the response has no identity object.",
			),
		}
	}

	result := *identity

	var diags diag.Diagnostics

	for _, attributeName := range identityAttributeNames {
		attributePath := path.Root(attributeName)

		var value types.String

		diags.Append(state.GetAttribute(ctx, attributePath, &value)...)

		if diags.HasError() {
			return tfsdk.ResourceIdentity{}, diags
		}

		diags.Append(result.SetAttribute(ctx, attributePath, value)...)

		if diags.HasError() {
			return tfsdk.ResourceIdentity{}, diags
		}
	}

	return result, diags
}

// Framework requires an identity even when Read returns null state. Preserve a
// supplied identity, or reconstruct it from state before removing the resource.
func removeResourceFromStateWithIdentity(
	ctx context.Context,
	state *tfsdk.State,
	identity *tfsdk.ResourceIdentity,
	diags *diag.Diagnostics,
) {
	if identity != nil && identity.Raw.IsFullyNull() {
		names := slices.Sorted(maps.Keys(identity.Schema.GetAttributes()))
		newIdentity, identityDiags := resourceIdentityFromState(ctx, identity, *state, names)
		diags.Append(identityDiags...)

		if !identityDiags.HasError() {
			*identity = newIdentity
		}
	}

	if !diags.HasError() {
		state.RemoveResource(ctx)
	}
}

// Set state and identity first so the response retains them if the version write fails.
func setEncodedResourceStateAndVersion(
	ctx context.Context,
	identity *tfsdk.ResourceIdentity,
	state *tfsdk.State,
	private PrivateProviderData,
	identityAttributeNames []string,
	encoded tfsdk.State,
	version int,
) diag.Diagnostics {
	diags := setEncodedResourceState(ctx, identity, state, identityAttributeNames, encoded)
	if diags.HasError() {
		return diags
	}

	diags.Append(SetPrivateProviderData(ctx, private, "version", version)...)

	return diags
}

// setResourceIdentityStateAndMutationVersion sets representable recovery
// state, then records a version only when the response identified the endpoint.
// A contradiction clears the previous lock token: neither a response from another
// object nor the stale pre-mutation version may authorize the next write.
func setResourceIdentityStateAndMutationVersion(
	ctx context.Context,
	identity *tfsdk.ResourceIdentity,
	state *tfsdk.State,
	private PrivateProviderData,
	identityAttributeNames []string,
	stateModel any,
	version int,
	identityConfirmed bool,
) diag.Diagnostics {
	diags := setResourceIdentityAndState(ctx, identity, state, identityAttributeNames, stateModel)
	if diags.HasError() {
		return diags
	}

	diags.Append(setResourceMutationVersion(ctx, private, version, identityConfirmed)...)

	return diags
}

func setResourceMutationVersion(ctx context.Context, private PrivateProviderData, version int, identityConfirmed bool) diag.Diagnostics {
	if !identityConfirmed {
		return private.SetKey(ctx, "version", nil)
	}

	return SetPrivateProviderData(ctx, private, "version", version)
}

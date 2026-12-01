package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Check the attributes used to address the GET before changing response or private
// state. These attributes are available even on import or refresh of legacy state.
func encodeAndCheckReadState(ctx context.Context, prior tfsdk.State, identityAttributeNames []string, model any) (tfsdk.State, diag.Diagnostics) {
	encoded := prior

	diags := encoded.Set(ctx, model)
	if diags.HasError() {
		return encoded, diags
	}

	for _, name := range identityAttributeNames {
		attributePath := path.Root(name)

		var expected, actual types.String

		valueDiags := prior.GetAttribute(ctx, attributePath, &expected)
		valueDiags.Append(encoded.GetAttribute(ctx, attributePath, &actual)...)
		diags.Append(valueDiags...)

		if valueDiags.HasError() {
			return encoded, diags
		}

		if !actual.Equal(expected) {
			diags.AddAttributeError(attributePath, "Unexpected Contentful read identity", "The response identity differs from the requested Contentful endpoint. Prior state was retained.")
		}
	}

	return encoded, diags
}

func setResourceReadState(
	ctx context.Context,
	prior tfsdk.State,
	identity *tfsdk.ResourceIdentity,
	state *tfsdk.State,
	identityAttributeNames []string,
	model any,
) diag.Diagnostics {
	encoded, diags := encodeAndCheckReadState(ctx, prior, identityAttributeNames, model)
	if !diags.HasError() {
		diags.Append(setEncodedResourceState(ctx, identity, state, identityAttributeNames, encoded)...)
	}

	return diags
}

func setResourceReadStateAndVersion(
	ctx context.Context,
	prior tfsdk.State,
	identity *tfsdk.ResourceIdentity,
	state *tfsdk.State,
	private PrivateProviderData,
	identityAttributeNames []string,
	model any,
	version int,
) diag.Diagnostics {
	encoded, diags := encodeAndCheckReadState(ctx, prior, identityAttributeNames, model)
	if !diags.HasError() {
		diags.Append(setEncodedResourceStateAndVersion(ctx, identity, state, private, identityAttributeNames, encoded, version)...)
	}

	return diags
}

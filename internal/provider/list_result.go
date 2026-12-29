package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
)

// newListResultFromResponse sets the identity and any requested resource
// together. Warnings accompany the result. Conversion or encoding errors
// leave both values unset.
func newListResultFromResponse[T any](
	ctx context.Context,
	req list.ListRequest,
	displayName string,
	identity any,
	projectResource func() (T, diag.Diagnostics),
) list.ListResult {
	result := req.NewListResult(ctx)
	result.DisplayName = displayName

	var resourceModel T

	if req.IncludeResource {
		var resourceModelDiags diag.Diagnostics

		resourceModel, resourceModelDiags = projectResource()
		result.Diagnostics.Append(resourceModelDiags...)

		if result.Diagnostics.HasError() {
			return result
		}
	}

	encodedIdentity, encodedResource := *result.Identity, *result.Resource
	result.Diagnostics.Append(encodedIdentity.Set(ctx, identity)...)

	if req.IncludeResource && !result.Diagnostics.HasError() {
		result.Diagnostics.Append(encodedResource.Set(ctx, resourceModel)...)
	}

	if !result.Diagnostics.HasError() {
		*result.Identity, *result.Resource = encodedIdentity, encodedResource
	}

	return result
}

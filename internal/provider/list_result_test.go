//nolint:testpackage // List result publication is intentionally tested through its package-private seam.
package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func contentTypeListRequest(ctx context.Context) list.ListRequest {
	implementation := contentTypeResource{}

	schemaResponse := resource.SchemaResponse{}
	implementation.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)

	identityResponse := resource.IdentitySchemaResponse{}
	implementation.IdentitySchema(ctx, resource.IdentitySchemaRequest{}, &identityResponse)

	return list.ListRequest{
		IncludeResource:        true,
		ResourceSchema:         schemaResponse.Schema,
		ResourceIdentitySchema: identityResponse.IdentitySchema,
	}
}

func TestListResultProjectionErrorLeavesIdentityAndResourceUnset(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	conversionDiags := diag.Diagnostics{diag.NewErrorDiagnostic("Malformed Contentful response", "conversion failed")}
	result := newListResultFromResponse(
		ctx,
		contentTypeListRequest(ctx),
		"malformed",
		ContentTypeIdentityModel{
			SpaceID:       types.StringValue("space"),
			EnvironmentID: types.StringValue("environment"),
			ContentTypeID: types.StringValue("content-type"),
		},
		func() (ContentTypeModel, diag.Diagnostics) {
			return ContentTypeModel{}, conversionDiags
		},
	)

	require.Equal(t, conversionDiags, result.Diagnostics)
	assert.True(t, result.Resource.Raw.IsNull())
	assert.True(t, result.Identity.Raw.IsNull())
}

func TestListResultProjectionWarningSetsIdentityAndResource(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	conversionDiags := diag.Diagnostics{
		diag.NewWarningDiagnostic("Incomplete Contentful response", "conversion warning"),
	}
	result := newListResultFromResponse(
		ctx,
		contentTypeListRequest(ctx),
		"content-type",
		ContentTypeIdentityModel{
			SpaceID:       types.StringValue("space"),
			EnvironmentID: types.StringValue("environment"),
			ContentTypeID: types.StringValue("content-type"),
		},
		func() (ContentTypeModel, diag.Diagnostics) {
			return ContentTypeModel{
				IDIdentityModel:          NewIDIdentityModelFromMultipartID("space", "environment", "content-type"),
				ContentTypeIdentityModel: NewContentTypeIdentityModel("space", "environment", "content-type"),
				Name:                     types.StringValue("Content type"),
				Description:              types.StringNull(),
				DisplayField:             types.StringNull(),
				Fields:                   NewTypedList([]TypedObject[ContentTypeFieldValue]{}),
				Metadata:                 NewTypedObjectNull[ContentTypeMetadataValue](),
				Timeouts:                 TimeoutsNull(),
			}, conversionDiags
		},
	)

	require.False(t, result.Diagnostics.HasError())
	assert.Equal(t, conversionDiags, result.Diagnostics)

	var identity ContentTypeIdentityModel
	require.Empty(t, result.Identity.Get(ctx, &identity))
	assert.Equal(t, NewContentTypeIdentityModel("space", "environment", "content-type"), identity)

	var model ContentTypeModel
	require.Empty(t, result.Resource.Get(ctx, &model))
	assert.Equal(t, types.StringValue("space/environment/content-type"), model.ID)
	assert.Equal(t, types.StringValue("Content type"), model.Name)
}

func TestListResultEncodingErrorLeavesIdentityAndResourceUnset(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	for name, test := range map[string]struct {
		identity        any
		projectResource func() (any, diag.Diagnostics)
	}{
		"identity": {
			identity: struct{}{},
			projectResource: func() (any, diag.Diagnostics) {
				return ContentTypeModel{}, nil
			},
		},
		"resource": {
			identity: ContentTypeIdentityModel{
				SpaceID:       types.StringValue("space"),
				EnvironmentID: types.StringValue("environment"),
				ContentTypeID: types.StringValue("content-type"),
			},
			projectResource: func() (any, diag.Diagnostics) {
				return struct{}{}, nil
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			result := newListResultFromResponse(ctx, contentTypeListRequest(ctx), "malformed", test.identity, test.projectResource)

			require.True(t, result.Diagnostics.HasError())
			assert.True(t, result.Identity.Raw.IsNull())
			assert.True(t, result.Resource.Raw.IsNull())
		})
	}
}

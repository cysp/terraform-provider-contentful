package provider_test

import (
	"testing"

	"github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	importStatePassthroughIdentityAttributeNames = []string{"space_id", "entry_id"}
	importStatePassthroughResourceSchema         = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"space_id": schema.StringAttribute{Optional: true},
			"entry_id": schema.StringAttribute{Optional: true},
		},
	}
	importStatePassthroughIdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"space_id": identityschema.StringAttribute{RequiredForImport: true},
			"entry_id": identityschema.StringAttribute{RequiredForImport: true},
		},
	}
	importStatePassthroughRawType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"space_id": tftypes.String,
		"entry_id": tftypes.String,
	}}
)

func TestImportStatePassthroughMultipartID(t *testing.T) {
	t.Parallel()

	assertValues := func(t *testing.T, resp *resource.ImportStateResponse, expectIdentity bool) {
		t.Helper()

		var stateSpaceID, stateEntryID types.String
		resp.Diagnostics.Append(resp.State.GetAttribute(t.Context(), path.Root("space_id"), &stateSpaceID)...)
		resp.Diagnostics.Append(resp.State.GetAttribute(t.Context(), path.Root("entry_id"), &stateEntryID)...)
		require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics.Errors())
		assert.Equal(t, types.StringValue("space"), stateSpaceID)
		assert.Equal(t, types.StringValue("entry"), stateEntryID)

		if !expectIdentity {
			assert.Nil(t, resp.Identity)

			return
		}

		var identitySpaceID, identityEntryID types.String
		resp.Diagnostics.Append(resp.Identity.GetAttribute(t.Context(), path.Root("space_id"), &identitySpaceID)...)
		resp.Diagnostics.Append(resp.Identity.GetAttribute(t.Context(), path.Root("entry_id"), &identityEntryID)...)
		require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics.Errors())
		assert.Equal(t, types.StringValue("space"), identitySpaceID)
		assert.Equal(t, types.StringValue("entry"), identityEntryID)
	}

	tests := map[string]struct {
		request        resource.ImportStateRequest
		expectIdentity bool
	}{
		"identity": {
			request: resource.ImportStateRequest{
				Identity: importStatePassthroughIdentity(importStateRawValues("space", "entry")),
			},
			expectIdentity: true,
		},
		"identity without response identity": {
			request: resource.ImportStateRequest{
				Identity: importStatePassthroughIdentity(importStateRawValues("space", "entry")),
			},
		},
		"import by ID": {
			request:        resource.ImportStateRequest{ID: "space/entry"},
			expectIdentity: true,
		},
		"import by ID without response identity": {
			request: resource.ImportStateRequest{ID: "space/entry"},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp := importStatePassthroughResponse()
			if !test.expectIdentity {
				resp.Identity = nil
			}

			provider.ImportStatePassthroughMultipartID(t.Context(), importStatePassthroughIdentityAttributeNames, test.request, resp)

			require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics.Errors())
			assertValues(t, resp, test.expectIdentity)
		})
	}
}

func TestImportStatePassthroughMultipartIDFromIdentityRejectsInvalidComponent(t *testing.T) {
	t.Parallel()

	tests := map[string]any{
		"null":    nil,
		"unknown": tftypes.UnknownValue,
		"empty":   "",
	}

	for name, component := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			reqIdentity := importStatePassthroughIdentity(importStateRawValues("space", component))
			resp := importStatePassthroughResponse()

			provider.ImportStatePassthroughMultipartID(t.Context(), importStatePassthroughIdentityAttributeNames, resource.ImportStateRequest{
				Identity: reqIdentity,
			}, resp)

			assertImportDiagnostic(t, resp.Diagnostics, "Invalid import identity", "Import identity components must be known, non-null, and non-empty.")
			assert.Equal(t, []string{"entry_id"}, attributeDiagnosticPaths(t, resp.Diagnostics))
			assertImportStatePassthroughUntouched(t, resp)
		})
	}
}

func TestImportStatePassthroughMultipartIDFromIDRejectsWrongComponentCount(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		id     string
		detail string
	}{
		"too few":  {id: "space", detail: "Expected 2 slash-separated import ID components, but received 1."},
		"too many": {id: "space/entry/extra", detail: "Expected 2 slash-separated import ID components, but received 3."},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp := importStatePassthroughResponse()

			provider.ImportStatePassthroughMultipartID(
				t.Context(),
				importStatePassthroughIdentityAttributeNames,
				resource.ImportStateRequest{ID: test.id},
				resp,
			)

			assertImportDiagnostic(t, resp.Diagnostics, "Invalid import ID", test.detail)
			assertImportStatePassthroughUntouched(t, resp)
		})
	}
}

func TestImportStatePassthroughMultipartIDFromIDRejectsEmptyComponent(t *testing.T) {
	t.Parallel()

	resp := importStatePassthroughResponse()

	provider.ImportStatePassthroughMultipartID(
		t.Context(),
		importStatePassthroughIdentityAttributeNames,
		resource.ImportStateRequest{ID: "space/"},
		resp,
	)

	assertImportDiagnostic(t, resp.Diagnostics, "Invalid import ID", "Import ID components must not be empty.")
	assert.Equal(t, []string{"entry_id"}, attributeDiagnosticPaths(t, resp.Diagnostics))
	assertImportStatePassthroughUntouched(t, resp)
}

func TestImportStatePassthroughMultipartIDRejectsMissingIdentity(t *testing.T) {
	t.Parallel()

	resp := importStatePassthroughResponse()
	resp.Identity = nil

	provider.ImportStatePassthroughMultipartID(
		t.Context(),
		importStatePassthroughIdentityAttributeNames,
		resource.ImportStateRequest{},
		resp,
	)

	assertImportDiagnostic(t, resp.Diagnostics, "Missing import identity", "No import identity was provided.")
}

func TestImportStatePassthroughMultipartIDFromIdentityRejectsDecodeError(t *testing.T) {
	t.Parallel()

	rawType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"space_id": tftypes.String,
		"entry_id": tftypes.Bool,
	}}
	reqIdentity := &tfsdk.ResourceIdentity{
		Schema: importStatePassthroughIdentitySchema,
		Raw: tftypes.NewValue(rawType, map[string]tftypes.Value{
			"space_id": tftypes.NewValue(tftypes.String, "space"),
			"entry_id": tftypes.NewValue(tftypes.Bool, true),
		}),
	}
	resp := importStatePassthroughResponse()

	provider.ImportStatePassthroughMultipartID(t.Context(), importStatePassthroughIdentityAttributeNames, resource.ImportStateRequest{
		Identity: reqIdentity,
	}, resp)

	assert.True(t, resp.Diagnostics.HasError())
	assert.Equal(t, []string{"entry_id"}, attributeDiagnosticPaths(t, resp.Diagnostics))
	assertImportStatePassthroughUntouched(t, resp)
}

func TestImportStatePassthroughMultipartIDIsAtomicAfterLateSetterError(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		request         resource.ImportStateRequest
		withoutIdentity bool
		failIdentity    bool
		wantSummary     string
	}{
		"state via ID without response identity": {
			request:         resource.ImportStateRequest{ID: "space/entry"},
			withoutIdentity: true,
			wantSummary:     "State Write Error",
		},
		"state via identity": {
			request: resource.ImportStateRequest{
				Identity: importStatePassthroughIdentity(importStateRawValues("space", "entry")),
			},
			wantSummary: "State Write Error",
		},
		"identity via ID": {
			request:      resource.ImportStateRequest{ID: "space/entry"},
			failIdentity: true,
			wantSummary:  "Resource Identity Write Error",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp := importStatePassthroughResponse()
			if test.withoutIdentity {
				resp.Identity = nil
			}

			// Only the failing output lacks the second component.
			raw := tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{
				"space_id": tftypes.String,
			}}, map[string]tftypes.Value{"space_id": tftypes.NewValue(tftypes.String, nil)})

			if test.failIdentity {
				resp.Identity.Schema = identityschema.Schema{Attributes: map[string]identityschema.Attribute{
					"space_id": identityschema.StringAttribute{RequiredForImport: true},
				}}
				resp.Identity.Raw = raw
			} else {
				resp.State.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
					"space_id": schema.StringAttribute{Optional: true},
				}}
				resp.State.Raw = raw
			}

			state := resp.State.Raw.Copy()

			var identity tftypes.Value

			if resp.Identity != nil {
				identity = resp.Identity.Raw.Copy()
			}

			provider.ImportStatePassthroughMultipartID(t.Context(), importStatePassthroughIdentityAttributeNames, test.request, resp)

			require.Len(t, resp.Diagnostics.Errors(), 1)
			assert.Equal(t, test.wantSummary, resp.Diagnostics.Errors()[0].Summary())
			assert.Equal(t, []string{"entry_id"}, attributeDiagnosticPaths(t, resp.Diagnostics))
			assert.Equal(t, state, resp.State.Raw)

			if test.withoutIdentity {
				assert.Nil(t, resp.Identity)
			} else {
				require.NotNil(t, resp.Identity)
				assert.Equal(t, identity, resp.Identity.Raw)
			}
		})
	}
}

func importStatePassthroughIdentity(rawValues map[string]tftypes.Value) *tfsdk.ResourceIdentity {
	return &tfsdk.ResourceIdentity{
		Schema: importStatePassthroughIdentitySchema,
		Raw:    tftypes.NewValue(importStatePassthroughRawType, rawValues),
	}
}

func importStatePassthroughResponse() *resource.ImportStateResponse {
	return &resource.ImportStateResponse{
		State:    tfsdk.State{Schema: importStatePassthroughResourceSchema, Raw: tftypes.NewValue(importStatePassthroughRawType, importStateRawValues(nil, nil))},
		Identity: importStatePassthroughIdentity(importStateRawValues(nil, nil)),
	}
}

func importStateRawValues(spaceID, entryID any) map[string]tftypes.Value {
	return map[string]tftypes.Value{
		"space_id": tftypes.NewValue(tftypes.String, spaceID),
		"entry_id": tftypes.NewValue(tftypes.String, entryID),
	}
}

func assertImportStatePassthroughUntouched(t *testing.T, resp *resource.ImportStateResponse) {
	t.Helper()

	var stateSpaceID, stateEntryID types.String
	require.False(t, resp.State.GetAttribute(t.Context(), path.Root("space_id"), &stateSpaceID).HasError())
	require.False(t, resp.State.GetAttribute(t.Context(), path.Root("entry_id"), &stateEntryID).HasError())
	assert.True(t, stateSpaceID.IsNull())
	assert.True(t, stateEntryID.IsNull())

	var identitySpaceID, identityEntryID types.String
	require.False(t, resp.Identity.GetAttribute(t.Context(), path.Root("space_id"), &identitySpaceID).HasError())
	require.False(t, resp.Identity.GetAttribute(t.Context(), path.Root("entry_id"), &identityEntryID).HasError())
	assert.True(t, identitySpaceID.IsNull())
	assert.True(t, identityEntryID.IsNull())
}

func assertImportDiagnostic(t *testing.T, diags diag.Diagnostics, summary, detail string) {
	t.Helper()

	errors := diags.Errors()
	require.Len(t, errors, 1)
	assert.Equal(t, summary, errors[0].Summary())
	assert.Equal(t, detail, errors[0].Detail())
}

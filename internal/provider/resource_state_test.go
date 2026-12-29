//nolint:testpackage // Exercise state and identity encoding errors through package-private helpers.
package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stringIDModel struct {
	ID types.String `tfsdk:"id"`
}

type publicationModel struct {
	ID      types.String `tfsdk:"id"`
	Other   types.String `tfsdk:"other"`
	Enabled types.Bool   `tfsdk:"enabled"`
}

type missingAttributeModel struct {
	Missing types.String `tfsdk:"missing"`
}

type testPrivateData struct {
	data  map[string][]byte
	write func(string, []byte) diag.Diagnostics
}

func (p *testPrivateData) GetKey(_ context.Context, key string) ([]byte, diag.Diagnostics) {
	return p.data[key], nil
}

func (p *testPrivateData) SetKey(_ context.Context, key string, value []byte) diag.Diagnostics {
	if p.write != nil {
		if diags := p.write(key, value); diags.HasError() {
			return diags
		}
	}

	p.data[key] = value

	return nil
}

func TestSetResourceReadStateAndVersionStopsBeforePrivateWriteOnEncodingError(t *testing.T) {
	t.Parallel()

	model := publicationModel{ID: types.StringValue("target"), Other: types.StringValue("returned")}

	for name, test := range map[string]struct {
		attributeNames []string
		model          any
	}{
		"state encoding": {
			attributeNames: []string{"id"},
			model:          &missingAttributeModel{Missing: types.StringValue("invalid")},
		},
		"identity extraction": {
			attributeNames: []string{"missing"},
			model:          &model,
		},
		"identity encoding": {
			attributeNames: []string{"other"},
			model:          &model,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			identity, state := publicationTargets(t)
			require.Empty(t, state.Set(t.Context(), &publicationModel{ID: types.StringValue("prior"), Other: types.StringValue("returned")}))
			require.Empty(t, identity.Set(t.Context(), &stringIDModel{ID: types.StringValue("prior")}))

			prior := *state
			priorIdentity := identity.Raw.Copy()
			private := &testPrivateData{
				data: map[string][]byte{"version": []byte("17")},
				write: func(key string, _ []byte) diag.Diagnostics {
					t.Errorf("unexpected private write to %q after encoding failed", key)

					return nil
				},
			}
			diags := setResourceReadStateAndVersion(t.Context(), prior, identity, state, private, test.attributeNames, test.model, 42)

			require.True(t, diags.HasError())
			assert.True(t, priorIdentity.Equal(identity.Raw))
			assert.True(t, prior.Raw.Equal(state.Raw))
			assert.Equal(t, map[string][]byte{"version": []byte("17")}, private.data)
		})
	}
}

func TestSetResourceReadStateAndVersionSetsStateAndIdentityBeforePrivateWrite(t *testing.T) {
	t.Parallel()

	for _, privateWriteFails := range []bool{false, true} {
		name := "successful private write"
		if privateWriteFails {
			name = "failed private write retains state and identity"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			identity, state := publicationTargets(t)
			privateWrites := 0
			private := &testPrivateData{
				data: map[string][]byte{"version": []byte("17"), "pending_publication_version": []byte("17")},
				write: func(key string, value []byte) diag.Diagnostics {
					privateWrites++

					var identityModel stringIDModel

					var stateModel publicationModel

					require.Empty(t, identity.Get(t.Context(), &identityModel))
					require.Empty(t, state.Get(t.Context(), &stateModel))
					assert.Equal(t, types.StringValue("target"), identityModel.ID)
					assert.Equal(t, types.StringValue("target"), stateModel.ID)
					assert.Equal(t, types.StringValue("returned"), stateModel.Other)
					assert.Equal(t, "version", key)
					assert.Equal(t, []byte("42"), value)

					if privateWriteFails {
						return diag.Diagnostics{diag.NewErrorDiagnostic("Private write failed", "The version could not be stored.")}
					}

					return nil
				},
			}

			require.Empty(t, state.Set(t.Context(), &publicationModel{ID: types.StringValue("target"), Other: types.StringValue("prior")}))
			model := publicationModel{ID: types.StringValue("target"), Other: types.StringValue("returned")}
			diags := setResourceReadStateAndVersion(t.Context(), *state, identity, state, private, []string{"id"}, &model, 42)

			assert.Equal(t, 1, privateWrites)

			var identityModel stringIDModel

			var stateModel publicationModel

			require.Empty(t, identity.Get(t.Context(), &identityModel))
			require.Empty(t, state.Get(t.Context(), &stateModel))
			assert.Equal(t, types.StringValue("target"), identityModel.ID)
			assert.Equal(t, types.StringValue("target"), stateModel.ID)
			assert.Equal(t, types.StringValue("returned"), stateModel.Other)
			assert.Equal(t, []byte("17"), private.data["pending_publication_version"])

			if privateWriteFails {
				require.Len(t, diags, 1)
				assert.Equal(t, "Private write failed", diags[0].Summary())
				assert.Equal(t, []byte("17"), private.data["version"])
			} else {
				require.Empty(t, diags)
				assert.Equal(t, []byte("42"), private.data["version"])
			}
		})
	}
}

func TestResourcePublicationPreservesPriorIdentityAndStateOnFailure(t *testing.T) {
	t.Parallel()

	next := &publicationModel{ID: types.StringValue("new"), Other: types.StringValue("returned"), Enabled: types.BoolValue(true)}

	for name, test := range map[string]struct {
		attributes []string
		model      any
	}{
		"state encoding":                            {attributes: []string{"id"}, model: &missingAttributeModel{Missing: types.StringValue("invalid")}},
		"missing identity attribute":                {attributes: []string{"missing"}, model: next},
		"non-string identity attribute":             {attributes: []string{"enabled"}, model: next},
		"second identity attribute fails to encode": {attributes: []string{"id", "other"}, model: next},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			identity, state := publicationTargets(t)
			require.Empty(t, identity.Set(ctx, &stringIDModel{ID: types.StringValue("existing")}))
			require.Empty(t, state.Set(ctx, &publicationModel{ID: types.StringValue("existing"), Other: types.StringValue("prior"), Enabled: types.BoolValue(false)}))
			beforeIdentity, beforeState := identity.Raw.Copy(), state.Raw.Copy()

			diags := setResourceIdentityAndState(ctx, identity, state, test.attributes, test.model)

			require.True(t, diags.HasError())
			assert.True(t, beforeIdentity.Equal(identity.Raw), "identity changed to %s", identity.Raw)
			assert.True(t, beforeState.Equal(state.Raw), "state changed to %s", state.Raw)
		})
	}
}

func TestSetResourceIdentityAndStatePublishesMatchingValues(t *testing.T) {
	t.Parallel()

	for name, value := range map[string]types.String{
		"known":   types.StringValue("state"),
		"null":    types.StringNull(),
		"unknown": types.StringUnknown(),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			identity, state := emptyIdentityAndState()
			diags := setResourceIdentityAndState(
				t.Context(),
				identity,
				state,
				[]string{"id"},
				&stringIDModel{ID: value},
			)

			require.False(t, diags.HasError(), diags.Errors())

			var identityModel stringIDModel

			var stateModel stringIDModel

			require.False(t, identity.Get(t.Context(), &identityModel).HasError())
			require.False(t, state.Get(t.Context(), &stateModel).HasError())
			assert.Equal(t, value, identityModel.ID)
			assert.Equal(t, value, stateModel.ID)
		})
	}
}

func TestSetResourceIdentityAndStateRejectsMissingIdentity(t *testing.T) {
	t.Parallel()

	_, state := emptyIdentityAndState()
	require.Empty(t, state.Set(t.Context(), &stringIDModel{ID: types.StringValue("existing")}))
	priorState := state.Raw.Copy()

	diags := setResourceIdentityAndState(
		t.Context(),
		nil,
		state,
		[]string{"id"},
		&stringIDModel{ID: types.StringValue("state")},
	)

	require.Len(t, diags.Errors(), 1)
	assert.Equal(t, "Missing resource identity", diags[0].Summary())
	assert.True(t, priorState.Equal(state.Raw))
}

func TestRemoveResourceFromStateWithIdentityKeepsStateOnIdentityError(t *testing.T) {
	t.Parallel()

	_, state := emptyIdentityAndState()
	require.Empty(t, state.Set(t.Context(), &stringIDModel{ID: types.StringValue("existing")}))
	priorState := state.Raw.Copy()

	// The first attribute can be copied. The second is missing from state.
	schema := resourceIdentitySchema([]string{"id", "other"})
	identity := &tfsdk.ResourceIdentity{
		Schema: schema,
		Raw:    tftypes.NewValue(schema.Type().TerraformType(t.Context()), nil),
	}

	var diags diag.Diagnostics

	removeResourceFromStateWithIdentity(t.Context(), state, identity, &diags)

	require.True(t, diags.HasError())
	assert.True(t, priorState.Equal(state.Raw))
	assert.True(t, identity.Raw.IsNull())
}

func publicationTargets(t *testing.T) (*tfsdk.ResourceIdentity, *tfsdk.State) {
	t.Helper()

	identity := resourceIdentitySchema([]string{"id"})
	state := schema.Schema{Attributes: map[string]schema.Attribute{
		"id":      schema.StringAttribute{Computed: true},
		"other":   schema.StringAttribute{Computed: true},
		"enabled": schema.BoolAttribute{Computed: true},
	}}

	return &tfsdk.ResourceIdentity{Schema: identity, Raw: tftypes.NewValue(identity.Type().TerraformType(t.Context()), nil)},
		&tfsdk.State{Schema: state, Raw: tftypes.NewValue(state.Type().TerraformType(t.Context()), nil)}
}

func emptyIdentityAndState() (*tfsdk.ResourceIdentity, *tfsdk.State) {
	rawType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"id": tftypes.String}}
	raw := tftypes.NewValue(rawType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, nil),
	})

	return &tfsdk.ResourceIdentity{
		Schema: identityschema.Schema{Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{RequiredForImport: true},
		}},
		Raw: raw,
	}, &tfsdk.State{
		Schema: schema.Schema{Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true},
		}},
		Raw: raw,
	}
}

func assertIdentityAndStateNull(t *testing.T, identity *tfsdk.ResourceIdentity, state *tfsdk.State) {
	t.Helper()

	var identityModel stringIDModel

	var stateModel stringIDModel

	require.False(t, identity.Get(t.Context(), &identityModel).HasError())
	require.False(t, state.Get(t.Context(), &stateModel).HasError())
	assert.True(t, identityModel.ID.IsNull())
	assert.True(t, stateModel.ID.IsNull())
}

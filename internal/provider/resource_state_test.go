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

type boolIDModel struct {
	ID types.Bool `tfsdk:"id"`
}

type twoAttributeStateModel struct {
	ID    types.String `tfsdk:"id"`
	Other types.String `tfsdk:"other"`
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

type countedReadString struct {
	value     string
	encodings int
}

func (s *countedReadString) ToTerraform5Value() (any, error) {
	s.encodings++

	return s.value, nil
}

func TestResourceReadEncodesModelOnce(t *testing.T) {
	t.Parallel()

	for name, versioned := range map[string]bool{"unversioned": false, "versioned": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			identity, state := emptyIdentityAndState()
			require.Empty(t, state.Set(ctx, &stringIDModel{ID: types.StringValue("target")}))

			model := struct {
				ID *countedReadString `tfsdk:"id"`
			}{ID: &countedReadString{value: "target"}}

			if versioned {
				private := &testPrivateData{data: map[string][]byte{}}
				require.Empty(t, setResourceReadStateAndVersion(ctx, *state, identity, state, private, []string{"id"}, &model, 42))
			} else {
				require.Empty(t, setResourceReadState(ctx, *state, identity, state, []string{"id"}, &model))
			}

			require.Equal(t, 1, model.ID.encodings)
		})
	}
}

func TestSetResourceReadStateAndVersionStopsBeforePrivateWriteOnEncodingError(t *testing.T) {
	t.Parallel()

	model := twoAttributeStateModel{ID: types.StringValue("target"), Other: types.StringValue("returned")}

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

			identity, state := identityAndTwoAttributeState()
			require.Empty(t, state.Set(t.Context(), &twoAttributeStateModel{ID: types.StringValue("prior"), Other: types.StringValue("returned")}))
			prior := *state
			priorIdentity := identity.Raw.Copy()
			private := &testPrivateData{data: map[string][]byte{"version": []byte("17")}}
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

			identity, state := identityAndTwoAttributeState()
			privateWrites := 0
			private := &testPrivateData{
				data: map[string][]byte{"version": []byte("17"), "pending_publication_version": []byte("17")},
				write: func(key string, value []byte) diag.Diagnostics {
					privateWrites++

					var identityModel stringIDModel

					var stateModel twoAttributeStateModel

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

			require.Empty(t, state.Set(t.Context(), &twoAttributeStateModel{ID: types.StringValue("target"), Other: types.StringValue("prior")}))
			model := twoAttributeStateModel{ID: types.StringValue("target"), Other: types.StringValue("returned")}
			diags := setResourceReadStateAndVersion(t.Context(), *state, identity, state, private, []string{"id"}, &model, 42)

			assert.Equal(t, 1, privateWrites)

			var identityModel stringIDModel

			var stateModel twoAttributeStateModel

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

func TestSetResourceIdentityAndStateLeavesBothTargetsUnchangedAfterIdentityExtractionError(t *testing.T) {
	t.Parallel()

	identity, state := emptyIdentityAndState()
	diags := setResourceIdentityAndState(
		t.Context(),
		identity,
		state,
		[]string{"missing"},
		&stringIDModel{ID: types.StringValue("state")},
	)

	require.True(t, diags.HasError())
	assertIdentityAndStateNull(t, identity, state)
}

func TestSetResourceIdentityAndStateLeavesBothTargetsUnchangedAfterStateEncodingError(t *testing.T) {
	t.Parallel()

	identity, state := emptyIdentityAndState()
	diags := setResourceIdentityAndState(
		t.Context(),
		identity,
		state,
		[]string{"id"},
		&missingAttributeModel{Missing: types.StringValue("invalid")},
	)

	require.True(t, diags.HasError())
	assertIdentityAndStateNull(t, identity, state)
}

func TestSetResourceIdentityAndStateSetsBothTargets(t *testing.T) {
	t.Parallel()

	identity, state := emptyIdentityAndState()
	diags := setResourceIdentityAndState(
		t.Context(),
		identity,
		state,
		[]string{"id"},
		&stringIDModel{ID: types.StringValue("state")},
	)

	require.False(t, diags.HasError(), diags.Errors())

	var identityModel stringIDModel

	var stateModel stringIDModel

	require.False(t, identity.Get(t.Context(), &identityModel).HasError())
	require.False(t, state.Get(t.Context(), &stateModel).HasError())
	assert.Equal(t, types.StringValue("state"), identityModel.ID)
	assert.Equal(t, types.StringValue("state"), stateModel.ID)
}

func TestSetResourceIdentityAndStatePreservesNullAndUnknownIdentityValues(t *testing.T) {
	t.Parallel()

	for name, value := range map[string]types.String{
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

func TestSetResourceIdentityAndStateLeavesBothTargetsUnchangedForNonStringIdentityAttribute(t *testing.T) {
	t.Parallel()

	identity, state := identityAndStateWithBoolID()
	diags := setResourceIdentityAndState(
		t.Context(),
		identity,
		state,
		[]string{"id"},
		&boolIDModel{ID: types.BoolValue(true)},
	)

	require.True(t, diags.HasError())

	var identityModel stringIDModel

	var stateModel boolIDModel

	require.False(t, identity.Get(t.Context(), &identityModel).HasError())
	require.False(t, state.Get(t.Context(), &stateModel).HasError())
	assert.True(t, identityModel.ID.IsNull())
	assert.True(t, stateModel.ID.IsNull())
}

func TestSetResourceIdentityAndStateLeavesBothTargetsUnchangedAfterLateIdentityEncodingError(t *testing.T) {
	t.Parallel()

	identity, state := identityAndTwoAttributeState()
	diags := setResourceIdentityAndState(
		t.Context(),
		identity,
		state,
		[]string{"id", "other"},
		&twoAttributeStateModel{
			ID:    types.StringValue("id"),
			Other: types.StringValue("other"),
		},
	)

	require.True(t, diags.HasError())

	var identityModel stringIDModel

	var stateModel twoAttributeStateModel

	require.False(t, identity.Get(t.Context(), &identityModel).HasError())
	require.False(t, state.Get(t.Context(), &stateModel).HasError())
	assert.True(t, identityModel.ID.IsNull())
	assert.True(t, stateModel.ID.IsNull())
	assert.True(t, stateModel.Other.IsNull())
}

func TestSetResourceIdentityAndStateRejectsMissingIdentity(t *testing.T) {
	t.Parallel()

	_, state := emptyIdentityAndState()

	diags := setResourceIdentityAndState(
		t.Context(),
		nil,
		state,
		[]string{"id"},
		&stringIDModel{ID: types.StringValue("state")},
	)

	assert.True(t, diags.HasError())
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

func identityAndStateWithBoolID() (*tfsdk.ResourceIdentity, *tfsdk.State) {
	identityRawType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"id": tftypes.String}}
	stateRawType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"id": tftypes.Bool}}

	return &tfsdk.ResourceIdentity{
		Schema: identityschema.Schema{Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{RequiredForImport: true},
		}},
		Raw: tftypes.NewValue(identityRawType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, nil),
		}),
	}, &tfsdk.State{
		Schema: schema.Schema{Attributes: map[string]schema.Attribute{
			"id": schema.BoolAttribute{Computed: true},
		}},
		Raw: tftypes.NewValue(stateRawType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.Bool, nil),
		}),
	}
}

func identityAndTwoAttributeState() (*tfsdk.ResourceIdentity, *tfsdk.State) {
	identityRawType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"id": tftypes.String}}
	stateRawType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"id":    tftypes.String,
		"other": tftypes.String,
	}}

	return &tfsdk.ResourceIdentity{
		Schema: identityschema.Schema{Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{RequiredForImport: true},
		}},
		Raw: tftypes.NewValue(identityRawType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, nil),
		}),
	}, &tfsdk.State{
		Schema: schema.Schema{Attributes: map[string]schema.Attribute{
			"id":    schema.StringAttribute{Computed: true},
			"other": schema.StringAttribute{Computed: true},
		}},
		Raw: tftypes.NewValue(stateRawType, map[string]tftypes.Value{
			"id":    tftypes.NewValue(tftypes.String, nil),
			"other": tftypes.NewValue(tftypes.String, nil),
		}),
	}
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

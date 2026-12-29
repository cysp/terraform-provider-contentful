package provider

import (
	"encoding/json"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaxonomyLabelMapRequestStates(t *testing.T) {
	t.Parallel()

	listType := types.ListType{ElemType: types.StringType}
	states := map[string]struct {
		value       types.Map
		expected    cm.OptLocalizedStringList
		expectError bool
	}{
		"null":    {value: types.MapNull(listType)},
		"unknown": {value: types.MapUnknown(listType), expectError: true},
		"known empty": {
			value:    types.MapValueMust(listType, map[string]attr.Value{}),
			expected: cm.NewOptLocalizedStringList(cm.LocalizedStringList{"en-US": {}}),
		},
		"known populated": {
			value: types.MapValueMust(listType, map[string]attr.Value{
				"en-US": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("Label")}),
			}),
			expected: cm.NewOptLocalizedStringList(cm.LocalizedStringList{"en-US": {"Label"}}),
		},
	}

	attributes := map[string]struct {
		set func(*TaxonomyConceptModel, types.Map)
		get func(cm.TaxonomyConceptRequest) cm.OptLocalizedStringList
	}{
		"alt_labels": {
			set: func(model *TaxonomyConceptModel, value types.Map) { model.AltLabels = value },
			get: func(request cm.TaxonomyConceptRequest) cm.OptLocalizedStringList { return request.AltLabels },
		},
		"hidden_labels": {
			set: func(model *TaxonomyConceptModel, value types.Map) { model.HiddenLabels = value },
			get: func(request cm.TaxonomyConceptRequest) cm.OptLocalizedStringList { return request.HiddenLabels },
		},
	}

	for attributeName, attribute := range attributes {
		for stateName, state := range states {
			t.Run(attributeName+"/"+stateName, func(t *testing.T) {
				t.Parallel()

				model := taxonomyConceptUpdatePlan()
				attribute.set(&model, state.value)

				prepared, diags := prepareTaxonomyConceptMutation(model, model)
				if state.expectError {
					require.True(t, diags.HasError())
					assertTaxonomyDiagnosticPath(t, diags, path.Root(attributeName))

					return
				}

				require.False(t, diags.HasError(), diags)
				request, requestDiags := prepared.planRequest(t.Context())
				require.False(t, requestDiags.HasError(), requestDiags)

				assert.Equal(t, state.expected, attribute.get(request))
			})
		}
	}
}

func TestTaxonomyConceptListRequestStates(t *testing.T) {
	t.Parallel()

	attributes := map[string]struct {
		set   func(*TaxonomyConceptModel, types.List)
		check func(*testing.T, cm.TaxonomyConceptRequest, taxonomyStringListTestCase)
	}{
		"notations": {
			set: func(model *TaxonomyConceptModel, value types.List) { model.Notations = value },
			check: func(t *testing.T, request cm.TaxonomyConceptRequest, state taxonomyStringListTestCase) {
				t.Helper()

				assert.Equal(t, state.expectedStrings, request.Notations)
			},
		},
		"broader_concept_ids": {
			set: func(model *TaxonomyConceptModel, value types.List) { model.BroaderConceptIDs = value },
			check: func(t *testing.T, request cm.TaxonomyConceptRequest, state taxonomyStringListTestCase) {
				t.Helper()

				assert.Equal(t, state.expectedLinks, request.Broader)
			},
		},
		"related_concept_ids": {
			set: func(model *TaxonomyConceptModel, value types.List) { model.RelatedConceptIDs = value },
			check: func(t *testing.T, request cm.TaxonomyConceptRequest, state taxonomyStringListTestCase) {
				t.Helper()

				assert.Equal(t, state.expectedLinks, request.Related)
			},
		},
	}

	for attributeName, attribute := range attributes {
		for stateName, state := range taxonomyStringListStates() {
			t.Run(attributeName+"/"+stateName, func(t *testing.T) {
				t.Parallel()

				model := taxonomyConceptUpdatePlan()
				attribute.set(&model, state.value)

				prepared, diags := prepareTaxonomyConceptMutation(model, model)
				if state.expectError {
					require.True(t, diags.HasError())
					assertTaxonomyDiagnosticPath(t, diags, path.Root(attributeName))

					return
				}

				require.False(t, diags.HasError(), diags)
				request, requestDiags := prepared.planRequest(t.Context())
				require.False(t, requestDiags.HasError(), requestDiags)

				attribute.check(t, request, state)
			})
		}
	}
}

func TestTaxonomyConceptSchemeListRequestStates(t *testing.T) {
	t.Parallel()

	attributes := map[string]struct {
		set func(*TaxonomyConceptSchemeModel, types.List)
		get func(cm.TaxonomyConceptSchemeRequest) []cm.TaxonomyConceptLink
	}{
		"top_concept_ids": {
			set: func(model *TaxonomyConceptSchemeModel, value types.List) { model.TopConceptIDs = value },
			get: func(request cm.TaxonomyConceptSchemeRequest) []cm.TaxonomyConceptLink { return request.TopConcepts },
		},
		"concept_ids": {
			set: func(model *TaxonomyConceptSchemeModel, value types.List) { model.ConceptIDs = value },
			get: func(request cm.TaxonomyConceptSchemeRequest) []cm.TaxonomyConceptLink { return request.Concepts },
		},
	}

	for attributeName, attribute := range attributes {
		for stateName, state := range taxonomyStringListStates() {
			t.Run(attributeName+"/"+stateName, func(t *testing.T) {
				t.Parallel()

				model := taxonomyConceptSchemeUpdatePlan()
				attribute.set(&model, state.value)

				prepared, diags := prepareTaxonomyConceptSchemeMutation(model, model)
				if state.expectError {
					require.True(t, diags.HasError())
					assertTaxonomyDiagnosticPath(t, diags, path.Root(attributeName))

					return
				}

				require.False(t, diags.HasError(), diags)
				request, requestDiags := prepared.planRequest(t.Context())
				require.False(t, requestDiags.HasError(), requestDiags)

				assert.Equal(t, state.expectedLinks, attribute.get(request))
			})
		}
	}
}

type taxonomyStringListTestCase struct {
	value           types.List
	expectedStrings []string
	expectedLinks   []cm.TaxonomyConceptLink
	expectError     bool
}

func taxonomyStringListStates() map[string]taxonomyStringListTestCase {
	return map[string]taxonomyStringListTestCase{
		"null":    {value: types.ListNull(types.StringType)},
		"unknown": {value: types.ListUnknown(types.StringType), expectError: true},
		"known empty": {
			value:           types.ListValueMust(types.StringType, []attr.Value{}),
			expectedStrings: []string{},
			expectedLinks:   []cm.TaxonomyConceptLink{},
		},
		"known populated": {
			value:           types.ListValueMust(types.StringType, []attr.Value{types.StringValue("value")}),
			expectedStrings: []string{"value"},
			expectedLinks: []cm.TaxonomyConceptLink{{
				Sys: cm.TaxonomyConceptLinkSys{
					Type:     cm.TaxonomyConceptLinkSysTypeLink,
					LinkType: cm.TaxonomyConceptLinkSysLinkTypeTaxonomyConcept,
					ID:       "value",
				},
			}},
		},
	}
}

func TestTaxonomyConceptRequestRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	model := taxonomyConceptUpdatePlan()
	model.PrefLabel = types.MapValueMust(types.StringType, map[string]attr.Value{"en-US": types.StringUnknown()})
	model.AltLabels = types.MapValueMust(types.ListType{ElemType: types.StringType}, map[string]attr.Value{"fr-FR": types.ListUnknown(types.StringType)})
	model.Notations = types.ListValueMust(types.StringType, []attr.Value{types.StringValue("known"), types.StringNull(), types.StringUnknown()})
	model.BroaderConceptIDs = types.ListValueMust(types.StringType, []attr.Value{types.StringValue("parent"), types.StringNull()})
	model.URI = types.StringUnknown()
	model.Note = types.MapUnknown(types.StringType)

	request, diags := model.ToRequest(t.Context())
	assert.Zero(t, request)
	assert.ElementsMatch(t, []string{`pref_label["en-US"]`, `alt_labels["fr-FR"]`, "notations[1]", "notations[2]", "broader_concept_ids[1]", "uri", "note"}, attributeDiagnosticPaths(t, diags))
}

func TestTaxonomyConceptSchemeRequestRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	model := taxonomyConceptSchemeUpdatePlan()
	model.PrefLabel = types.MapValueMust(types.StringType, map[string]attr.Value{"en-US": types.StringUnknown()})
	model.TopConceptIDs = types.ListValueMust(types.StringType, []attr.Value{types.StringUnknown()})
	model.ConceptIDs = types.ListValueMust(types.StringType, []attr.Value{types.StringValue("member"), types.StringNull()})

	request, diags := model.ToRequest(t.Context())
	assert.Zero(t, request)
	assert.ElementsMatch(t, []string{`pref_label["en-US"]`, "top_concept_ids[0]", "concept_ids[1]"}, attributeDiagnosticPaths(t, diags))
}

func TestTaxonomyConceptToRequestAddsPreferredLocalesToLabelMaps(t *testing.T) {
	t.Parallel()

	model := TaxonomyConceptModel{
		PrefLabel:         types.MapValueMust(types.StringType, map[string]attr.Value{"en-US": types.StringValue("Chair")}),
		AltLabels:         types.MapValueMust(types.ListType{ElemType: types.StringType}, map[string]attr.Value{"en-GB": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("Seat")})}),
		HiddenLabels:      types.MapValueMust(types.ListType{ElemType: types.StringType}, map[string]attr.Value{}),
		Notations:         types.ListNull(types.StringType),
		BroaderConceptIDs: types.ListNull(types.StringType),
		RelatedConceptIDs: types.ListNull(types.StringType),
	}

	request, diags := model.ToRequest(t.Context())
	require.False(t, diags.HasError())

	altLabels, ok := request.AltLabels.Get()
	require.True(t, ok)
	assert.Equal(t, cm.LocalizedStringList{"en-GB": {"Seat"}, "en-US": {}}, altLabels)

	hiddenLabels, ok := request.HiddenLabels.Get()
	require.True(t, ok)
	assert.Equal(t, cm.LocalizedStringList{"en-US": {}}, hiddenLabels)
}

func TestTaxonomyConceptToRequestOmitsUnconfiguredLabelMaps(t *testing.T) {
	t.Parallel()

	model := TaxonomyConceptModel{
		PrefLabel:         types.MapValueMust(types.StringType, map[string]attr.Value{"en-US": types.StringValue("Chair")}),
		AltLabels:         types.MapNull(types.ListType{ElemType: types.StringType}),
		HiddenLabels:      types.MapNull(types.ListType{ElemType: types.StringType}),
		Notations:         types.ListNull(types.StringType),
		BroaderConceptIDs: types.ListNull(types.StringType),
		RelatedConceptIDs: types.ListNull(types.StringType),
	}

	request, diags := model.ToRequest(t.Context())
	require.False(t, diags.HasError())
	assert.False(t, request.AltLabels.IsSet())
	assert.False(t, request.HiddenLabels.IsSet())
}

func TestTaxonomyConceptToRequestRejectsInvalidLabelChildren(t *testing.T) {
	t.Parallel()

	listType := types.ListType{ElemType: types.StringType}

	for _, attributeName := range []string{"alt_labels", "hidden_labels"} {
		for valueName, invalidValue := range map[string]attr.Value{
			"null":    types.StringNull(),
			"unknown": types.StringUnknown(),
		} {
			t.Run(attributeName+" "+valueName, func(t *testing.T) {
				t.Parallel()

				invalidLabels := types.MapValueMust(listType, map[string]attr.Value{
					"en-US": types.ListValueMust(types.StringType, []attr.Value{
						types.StringValue("known"),
						invalidValue,
					}),
				})
				model := taxonomyConceptUpdatePlan()

				switch attributeName {
				case "alt_labels":
					model.AltLabels = invalidLabels
				case "hidden_labels":
					model.HiddenLabels = invalidLabels
				}

				request, diags := model.ToRequest(t.Context())

				assert.Equal(t, cm.TaxonomyConceptRequest{}, request)
				assert.Equal(t, []string{attributeName + `["en-US"][1]`}, attributeDiagnosticPaths(t, diags))
			})
		}
	}
}

func TestTaxonomyConceptLocalizedValues(t *testing.T) {
	t.Parallel()

	model := taxonomyConceptUpdatePlan()
	model.Note = types.MapNull(types.StringType)
	model.Example = types.MapValueMust(types.StringType, map[string]attr.Value{})
	model.Definition = types.MapValueMust(types.StringType, map[string]attr.Value{"en-US": types.StringValue("Seat")})

	request, diags := model.ToRequest(t.Context())
	require.Empty(t, diags)

	encoded, err := request.MarshalJSON()
	require.NoError(t, err)

	body := testJSONObject(string(encoded))
	require.Contains(t, body, "note")
	assert.Nil(t, body["note"])
	assert.Equal(t, map[string]any{}, body["example"])
	assert.Equal(t, map[string]any{"en-US": "Seat"}, body["definition"])

	// The server may return null for an empty localized map. The raw
	// projection must preserve that difference for reconciliation.
	response := cm.TaxonomyConcept{
		Note:       cm.NewOptNilNullableLocalizedString(cm.NullableLocalizedString{"de-DE": "Stuhl"}),
		Definition: cm.NewOptNilNullableLocalizedString(cm.NullableLocalizedString{"en-US": "Chair"}),
	}
	response.Example.SetToNull()
	projected, diags := NewTaxonomyConceptModelFromResponse(t.Context(), response)
	require.Empty(t, diags)
	assert.True(t, projected.Example.IsNull())
	assert.Equal(t, types.MapValueMust(types.StringType, map[string]attr.Value{"de-DE": types.StringValue("Stuhl")}), projected.Note)
	assert.Equal(t, types.MapValueMust(types.StringType, map[string]attr.Value{"en-US": types.StringValue("Chair")}), projected.Definition)
}

func TestTaxonomyConceptRejectsInvalidLabelsInLocaleOrder(t *testing.T) {
	t.Parallel()

	model := taxonomyConceptUpdatePlan()
	model.PrefLabel = types.MapValueMust(types.StringType, map[string]attr.Value{
		"fr-FR": types.StringUnknown(), "de-DE": types.StringNull(), "en-US": types.StringValue("Chair"),
	})

	request, diags := model.ToRequest(t.Context())
	assert.Zero(t, request)
	assert.Equal(t, []string{`pref_label["de-DE"]`, `pref_label["fr-FR"]`}, attributeDiagnosticPaths(t, diags))
}

func TestTaxonomyURIRequestValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		value         types.String
		expected      cm.OptNilString
		expectedJSON  string
		expectedError bool
	}{
		{
			name:         "null sends explicit null",
			value:        types.StringNull(),
			expected:     cm.NewOptNilStringNull(),
			expectedJSON: "null",
		},
		{
			name:         "known empty sends empty string",
			value:        types.StringValue(""),
			expected:     cm.NewOptNilString(""),
			expectedJSON: testJSON(""),
		},
		{
			name:         "known sends string",
			value:        types.StringValue("https://example.com/taxonomy"),
			expected:     cm.NewOptNilString("https://example.com/taxonomy"),
			expectedJSON: testJSON("https://example.com/taxonomy"),
		},
		{
			name:          "unknown fails closed",
			value:         types.StringUnknown(),
			expectedError: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			t.Run("concept", func(t *testing.T) {
				t.Parallel()

				model := taxonomyConceptUpdatePlan()
				model.URI = test.value
				request, diags := model.ToRequest(t.Context())

				if test.expectedError {
					assert.Equal(t, cm.TaxonomyConceptRequest{}, request)
					require.True(t, diags.HasError())
					require.Len(t, diags.Errors(), 1)
					assertTaxonomyDiagnosticPath(t, diags, path.Root("uri"))

					return
				}

				require.False(t, diags.HasError(), diags.Errors())
				assertTaxonomyURIWireValue(t, request.URI, test.expected, test.expectedJSON)
			})

			t.Run("concept scheme", func(t *testing.T) {
				t.Parallel()

				model := taxonomyConceptSchemeUpdatePlan()
				model.URI = test.value
				request, diags := model.ToRequest(t.Context())

				if test.expectedError {
					assert.Equal(t, cm.TaxonomyConceptSchemeRequest{}, request)
					require.True(t, diags.HasError())
					require.Len(t, diags.Errors(), 1)
					assertTaxonomyDiagnosticPath(t, diags, path.Root("uri"))

					return
				}

				require.False(t, diags.HasError(), diags.Errors())
				assertTaxonomyURIWireValue(t, request.URI, test.expected, test.expectedJSON)
			})
		})
	}
}

func assertTaxonomyURIWireValue(
	t *testing.T,
	actual cm.OptNilString,
	expected cm.OptNilString,
	expectedJSON string,
) {
	t.Helper()

	assert.Equal(t, expected, actual)

	payload, err := json.Marshal(actual)
	require.NoError(t, err)
	assert.JSONEq(t, expectedJSON, string(payload))
}

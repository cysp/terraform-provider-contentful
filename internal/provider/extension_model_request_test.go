package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validExtensionRequestModel() ExtensionModel {
	return ExtensionModel{
		Extension: &ExtensionConfiguration{
			Name:   types.StringValue("Extension"),
			Src:    types.StringValue("https://example.com/extension.js"),
			SrcDoc: types.StringNull(),
			FieldTypes: []SupportedFieldType{
				{
					Type:     types.StringValue("Array"),
					LinkType: types.StringNull(),
					Items: &SupportedFieldTypeItems{
						Type:     types.StringValue("Link"),
						LinkType: types.StringValue("Entry"),
					},
				},
			},
			Sidebar: types.BoolValue(false),
		},
		Parameters: jsontypes.NewNormalizedUnknown(),
	}
}

func TestExtensionRequestRejectsUnresolvedScalars(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		mutate       func(*ExtensionModel)
		expectedPath string
	}{
		"unknown name": {
			mutate:       func(model *ExtensionModel) { model.Extension.Name = types.StringUnknown() },
			expectedPath: "extension.name",
		},
		"null name": {
			mutate:       func(model *ExtensionModel) { model.Extension.Name = types.StringNull() },
			expectedPath: "extension.name",
		},
		"unknown field type": {
			mutate:       func(model *ExtensionModel) { model.Extension.FieldTypes[0].Type = types.StringUnknown() },
			expectedPath: "extension.field_types[0].type",
		},
		"null field type": {
			mutate:       func(model *ExtensionModel) { model.Extension.FieldTypes[0].Type = types.StringNull() },
			expectedPath: "extension.field_types[0].type",
		},
		"unknown field link type": {
			mutate:       func(model *ExtensionModel) { model.Extension.FieldTypes[0].LinkType = types.StringUnknown() },
			expectedPath: "extension.field_types[0].link_type",
		},
		"unknown item type": {
			mutate:       func(model *ExtensionModel) { model.Extension.FieldTypes[0].Items.Type = types.StringUnknown() },
			expectedPath: "extension.field_types[0].items.type",
		},
		"null item type": {
			mutate:       func(model *ExtensionModel) { model.Extension.FieldTypes[0].Items.Type = types.StringNull() },
			expectedPath: "extension.field_types[0].items.type",
		},
		"unknown item link type": {
			mutate:       func(model *ExtensionModel) { model.Extension.FieldTypes[0].Items.LinkType = types.StringUnknown() },
			expectedPath: "extension.field_types[0].items.link_type",
		},
		"unknown sidebar": {
			mutate:       func(model *ExtensionModel) { model.Extension.Sidebar = types.BoolUnknown() },
			expectedPath: "extension.sidebar",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model := validExtensionRequestModel()
			test.mutate(&model)

			actual, diags := model.ToExtensionData(ExtensionModel{}, path.Empty())

			assert.Equal(t, cm.ExtensionData{}, actual)
			require.True(t, diags.HasError())
			assert.Equal(t, []string{test.expectedPath}, attributeDiagnosticPaths(t, diags))
		})
	}
}

func TestExtensionRequestFailsAtomically(t *testing.T) {
	t.Parallel()

	model := validExtensionRequestModel()
	model.Extension.Name = types.StringUnknown()
	model.Extension.FieldTypes[0].LinkType = types.StringUnknown()
	model.Extension.FieldTypes[0].Items.Type = types.StringNull()
	model.Extension.Sidebar = types.BoolUnknown()

	actual, diags := model.ToExtensionData(ExtensionModel{}, path.Empty())

	assert.Equal(t, cm.ExtensionData{}, actual)
	require.True(t, diags.HasError())
	assert.Equal(t, []string{
		"extension.name",
		"extension.sidebar",
		"extension.field_types[0].link_type",
		"extension.field_types[0].items.type",
	}, attributeDiagnosticPaths(t, diags))
}

func TestExtensionRequestPreservesOptionalScalarPresence(t *testing.T) {
	t.Parallel()

	model := validExtensionRequestModel()
	model.Extension.Name = types.StringValue("")
	model.Extension.Src = types.StringNull()
	model.Extension.SrcDoc = types.StringValue("")
	model.Extension.FieldTypes[0].LinkType = types.StringValue("")
	model.Extension.FieldTypes[0].Items.LinkType = types.StringValue("")
	model.Extension.Sidebar = types.BoolValue(false)

	actual, diags := model.ToExtensionData(ExtensionModel{
		Extension: &ExtensionConfiguration{
			SrcDoc: types.StringValue(""),
		},
	}, path.Empty())

	require.False(t, diags.HasError(), diags.Errors())
	assert.Empty(t, actual.Extension.Name)
	assert.False(t, actual.Extension.Src.IsSet())
	assert.Equal(t, cm.NewOptString(""), actual.Extension.Srcdoc)
	require.Len(t, actual.Extension.FieldTypes, 1)
	assert.Equal(t, cm.NewOptString(""), actual.Extension.FieldTypes[0].LinkType)
	items, ok := actual.Extension.FieldTypes[0].Items.Get()
	require.True(t, ok)
	assert.Equal(t, cm.NewOptString(""), items.LinkType)

	sidebar, ok := actual.Extension.Sidebar.Get()
	require.True(t, ok)
	assert.False(t, sidebar)
}

func TestExtensionRequestSourceSelection(t *testing.T) {
	t.Parallel()

	src := types.StringValue("https://example.com/extension.js")
	doc := types.StringValue("<html></html>")

	for name, test := range map[string]struct {
		src, srcdoc             types.String
		config                  ExtensionConfiguration
		wantSrc, wantDoc        cm.OptString
		errorPath, errorSummary string
	}{
		"retained URL":            {src: src, wantSrc: cm.NewOptString("https://example.com/extension.js")},
		"retained empty document": {srcdoc: types.StringValue(""), wantDoc: cm.NewOptString("")},
		"neither source":          {errorPath: "extension.src", errorSummary: "Missing extension source"},
		"conflicting sources": {
			src: src, srcdoc: doc, config: ExtensionConfiguration{Src: src, SrcDoc: doc},
			errorPath: "extension.srcdoc", errorSummary: "Conflicting extension sources",
		},
		"both unknown and omitted": {
			src: types.StringUnknown(), srcdoc: types.StringUnknown(),
			errorPath: "extension.srcdoc", errorSummary: "Missing extension source",
		},
		"configured URL unresolved": {
			src: types.StringUnknown(), config: ExtensionConfiguration{Src: src},
			errorPath: "extension.src", errorSummary: "Unknown planned value for configured attribute",
		},
		"configured document unresolved": {
			srcdoc: types.StringUnknown(), config: ExtensionConfiguration{SrcDoc: doc},
			errorPath: "extension.srcdoc", errorSummary: "Unknown planned value for configured attribute",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model := validExtensionRequestModel()
			model.Extension.Src, model.Extension.SrcDoc = test.src, test.srcdoc
			model.Parameters = jsontypes.NewNormalizedValue(testJSON(map[string]any{"known": true}))

			request, diags := model.ToExtensionData(ExtensionModel{Extension: &test.config}, path.Empty())
			if test.errorPath != "" {
				require.Equal(t, []string{test.errorPath}, attributeDiagnosticPaths(t, diags))
				assert.Equal(t, test.errorSummary, diags.Errors()[0].Summary())
				assert.Equal(t, cm.ExtensionData{}, request)

				return
			}

			require.Empty(t, diags)
			assert.Equal(t, test.wantSrc, request.Extension.Src)
			assert.Equal(t, test.wantDoc, request.Extension.Srcdoc)
		})
	}
}

func TestExtensionRequestParameters(t *testing.T) {
	t.Parallel()

	empty := jsontypes.NewNormalizedValue(testJSON(map[string]any{}))
	for name, test := range map[string]struct {
		planned, configured jsontypes.Normalized
		reject              bool
		want                map[string]any
	}{
		"unconfigured unknown is omitted": {planned: jsontypes.NewNormalizedUnknown()},
		"configured unknown fails closed": {planned: jsontypes.NewNormalizedUnknown(), configured: empty, reject: true},
		"retained empty object":           {planned: empty, want: map[string]any{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model := validExtensionRequestModel()
			model.Parameters = test.planned

			request, diags := model.ToExtensionData(ExtensionModel{Parameters: test.configured}, path.Empty())
			if test.reject {
				assert.Equal(t, []string{"parameters"}, attributeDiagnosticPaths(t, diags))
				assert.Equal(t, cm.ExtensionData{}, request)

				return
			}

			require.Empty(t, diags)

			encoded, err := request.MarshalJSON()
			require.NoError(t, err)

			body := testJSONObject(string(encoded))
			if test.want == nil {
				assert.NotContains(t, body, "parameters")

				return
			}

			assert.Equal(t, test.want, body["parameters"])
		})
	}
}

func TestExtensionRequestRejectsNullExtensionWithoutPanic(t *testing.T) {
	t.Parallel()

	model := validExtensionRequestModel()
	model.Extension = nil

	actual, diags := model.ToExtensionData(ExtensionModel{}, path.Empty())

	assert.Equal(t, cm.ExtensionData{}, actual)
	require.True(t, diags.HasError())
	assert.Equal(t, []string{"extension"}, attributeDiagnosticPaths(t, diags))
}

func TestExtensionParameterListsFailClosed(t *testing.T) {
	t.Parallel()

	model := ExtensionModel{
		Extension: &ExtensionConfiguration{
			Name:   types.StringValue("Extension"),
			SrcDoc: types.StringValue(""),
			Parameters: &AppDefinitionParameters{
				Installation: []AppDefinitionParameter{
					{
						ID:      "known",
						Default: jsontypes.NewNormalizedNull(),
						Options: NewTypedListNull[jsontypes.Normalized](),
					},
				},
				Instance: []AppDefinitionParameter{
					{
						ID:      "unresolved",
						Default: jsontypes.NewNormalizedNull(),
						Options: NewTypedList([]jsontypes.Normalized{jsontypes.NewNormalizedUnknown()}),
					},
				},
			},
		},
		Parameters: jsontypes.NewNormalizedNull(),
	}

	actual, diags := model.ToExtensionData(ExtensionModel{}, path.Empty())

	assert.Equal(t, cm.ExtensionData{}, actual)
	require.True(t, diags.HasError())
	assert.Equal(t, []string{"extension.parameters.instance[0].options[0]"}, attributeDiagnosticPaths(t, diags))
}

func TestExtensionParameterListsPreserveNilAndEmpty(t *testing.T) {
	t.Parallel()

	model := ExtensionModel{
		Extension: &ExtensionConfiguration{
			Name:   types.StringValue("Extension"),
			SrcDoc: types.StringValue(""),
			Parameters: &AppDefinitionParameters{
				Installation: []AppDefinitionParameter{},
				Instance:     nil,
			},
		},
		Parameters: jsontypes.NewNormalizedNull(),
	}

	actual, diags := model.ToExtensionData(ExtensionModel{}, path.Empty())

	require.False(t, diags.HasError(), diags.Errors())

	parameters, ok := actual.Extension.Parameters.Get()
	require.True(t, ok)
	require.NotNil(t, parameters.Installation)
	assert.Empty(t, parameters.Installation)
	assert.Nil(t, parameters.Instance)
}

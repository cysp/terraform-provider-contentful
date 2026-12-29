package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validAppDefinitionRequestModel() AppDefinitionBaseModel {
	return AppDefinitionBaseModel{
		Name:     types.StringValue("App"),
		BundleID: types.StringUnknown(),
		Locations: []AppDefinitionLocation{
			{
				Location: types.StringValue("entry-field"),
				FieldTypes: []SupportedFieldType{
					{
						Type:     types.StringValue("Array"),
						LinkType: types.StringNull(),
						Items: &SupportedFieldTypeItems{
							Type:     types.StringValue("Link"),
							LinkType: types.StringNull(),
						},
					},
				},
				NavigationItem: &AppDefinitionLocationNavigationItem{
					Name: types.StringValue("Entry"),
					Path: types.StringValue("/entry"),
				},
			},
		},
	}
}

func TestAppDefinitionRequestRejectsUnresolvedScalars(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		mutate       func(*AppDefinitionBaseModel)
		expectedPath string
	}{
		"unknown name": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Name = types.StringUnknown() },
			expectedPath: "name",
		},
		"null name": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Name = types.StringNull() },
			expectedPath: "name",
		},
		"unknown src": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Src = types.StringUnknown() },
			expectedPath: "src",
		},
		"unknown location": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Locations[0].Location = types.StringUnknown() },
			expectedPath: "locations[0].location",
		},
		"null location": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Locations[0].Location = types.StringNull() },
			expectedPath: "locations[0].location",
		},
		"unknown field type": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Locations[0].FieldTypes[0].Type = types.StringUnknown() },
			expectedPath: "locations[0].field_types[0].type",
		},
		"null field type": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Locations[0].FieldTypes[0].Type = types.StringNull() },
			expectedPath: "locations[0].field_types[0].type",
		},
		"unknown field link type": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Locations[0].FieldTypes[0].LinkType = types.StringUnknown() },
			expectedPath: "locations[0].field_types[0].link_type",
		},
		"unknown item type": {
			mutate: func(model *AppDefinitionBaseModel) {
				model.Locations[0].FieldTypes[0].Items.Type = types.StringUnknown()
			},
			expectedPath: "locations[0].field_types[0].items.type",
		},
		"null item type": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Locations[0].FieldTypes[0].Items.Type = types.StringNull() },
			expectedPath: "locations[0].field_types[0].items.type",
		},
		"unknown item link type": {
			mutate: func(model *AppDefinitionBaseModel) {
				model.Locations[0].FieldTypes[0].Items.LinkType = types.StringUnknown()
			},
			expectedPath: "locations[0].field_types[0].items.link_type",
		},
		"unknown navigation name": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Locations[0].NavigationItem.Name = types.StringUnknown() },
			expectedPath: "locations[0].navigation_item.name",
		},
		"null navigation name": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Locations[0].NavigationItem.Name = types.StringNull() },
			expectedPath: "locations[0].navigation_item.name",
		},
		"unknown navigation path": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Locations[0].NavigationItem.Path = types.StringUnknown() },
			expectedPath: "locations[0].navigation_item.path",
		},
		"null navigation path": {
			mutate:       func(model *AppDefinitionBaseModel) { model.Locations[0].NavigationItem.Path = types.StringNull() },
			expectedPath: "locations[0].navigation_item.path",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model := validAppDefinitionRequestModel()
			test.mutate(&model)

			actual, diags := model.ToAppDefinitionData(AppDefinitionBaseModel{}, path.Empty())

			assert.Equal(t, cm.AppDefinitionData{}, actual)
			require.True(t, diags.HasError())
			assert.Equal(t, []string{test.expectedPath}, attributeDiagnosticPaths(t, diags))
		})
	}
}

func TestAppDefinitionRequestFailsAtomically(t *testing.T) {
	t.Parallel()

	model := validAppDefinitionRequestModel()
	model.Name = types.StringUnknown()
	model.Locations[0].Location = types.StringNull()
	model.Locations[0].FieldTypes[0].Items.LinkType = types.StringUnknown()
	model.Locations[0].NavigationItem.Path = types.StringUnknown()

	actual, diags := model.ToAppDefinitionData(AppDefinitionBaseModel{}, path.Empty())

	assert.Equal(t, cm.AppDefinitionData{}, actual)
	require.True(t, diags.HasError())
	assert.Equal(t, []string{
		"name",
		"locations[0].location",
		"locations[0].field_types[0].items.link_type",
		"locations[0].navigation_item.path",
	}, attributeDiagnosticPaths(t, diags))
}

func TestAppDefinitionRequestBundle(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		planned, configured types.String
		wantID              *string
		reject              bool
	}{
		"null is omitted":                        {planned: types.StringNull()},
		"unconfigured unknown is omitted":        {planned: types.StringUnknown()},
		"configured unknown fails closed":        {planned: types.StringUnknown(), configured: types.StringValue("configured"), reject: true},
		"empty is present":                       {planned: types.StringValue(""), wantID: new("")},
		"retained without configuration":         {planned: types.StringValue("retained"), wantID: new("retained")},
		"effective plan overrides configuration": {planned: types.StringValue("prior"), configured: types.StringValue("configured"), wantID: new("prior")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model := validAppDefinitionRequestModel()
			model.BundleID = test.planned

			request, diags := model.ToAppDefinitionData(AppDefinitionBaseModel{BundleID: test.configured}, path.Empty())
			if test.reject {
				assert.Equal(t, []string{"bundle_id"}, attributeDiagnosticPaths(t, diags))
				assert.Equal(t, cm.AppDefinitionData{}, request)

				return
			}

			require.Empty(t, diags)

			encoded, err := request.MarshalJSON()
			require.NoError(t, err)

			body := testJSONObject(string(encoded))
			if test.wantID == nil {
				assert.NotContains(t, body, "bundle")

				return
			}

			assert.Equal(t, map[string]any{"sys": map[string]any{"type": "Link", "linkType": "AppBundle", "id": *test.wantID}}, body["bundle"])
		})
	}
}

func TestAppDefinitionRequestPreservesOptionalScalarPresence(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		src, link, itemLink             types.String
		wantSrc, wantLink, wantItemLink cm.OptString
	}{
		"omitted": {},
		"explicit empty": {
			src: types.StringValue(""), link: types.StringValue(""), itemLink: types.StringValue(""),
			wantSrc: cm.NewOptString(""), wantLink: cm.NewOptString(""), wantItemLink: cm.NewOptString(""),
		},
		"item link only": {itemLink: types.StringValue("Entry"), wantItemLink: cm.NewOptString("Entry")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model := validAppDefinitionRequestModel()
			model.Name = types.StringValue("")
			model.Src = test.src
			model.Locations[0].FieldTypes[0].LinkType = test.link
			model.Locations[0].FieldTypes[0].Items.LinkType = test.itemLink

			request, diags := model.ToAppDefinitionData(AppDefinitionBaseModel{}, path.Empty())
			require.Empty(t, diags)
			assert.Empty(t, request.Name)
			assert.Equal(t, test.wantSrc, request.Src)
			require.Len(t, request.Locations, 1)
			require.Len(t, request.Locations[0].FieldTypes, 1)
			field := request.Locations[0].FieldTypes[0]
			assert.Equal(t, test.wantLink, field.LinkType)
			items, ok := field.Items.Get()
			require.True(t, ok)
			assert.Equal(t, test.wantItemLink, items.LinkType)
		})
	}
}

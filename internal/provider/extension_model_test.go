package provider_test

import (
	"context"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/cysp/terraform-provider-contentful/internal/provider/testdata"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

func FuzzExtensionModelRoundTrip(f *testing.F) {
	corpus := []cm.Extension{
		{
			Sys:       cm.NewExtensionSys("space-id", "environment-id", "extension-id"),
			Extension: cm.ExtensionExtension{Name: "Extension", FieldTypes: []cm.ExtensionExtensionFieldTypesItem{}},
		},
		{
			Sys: cm.NewExtensionSys("space-id", "environment-id", "extension-id"),
			Extension: cm.ExtensionExtension{
				Name:       "Extension Name",
				Srcdoc:     cm.NewOptString(""),
				FieldTypes: []cm.ExtensionExtensionFieldTypesItem{},
			},
		},
		{
			Sys: cm.NewExtensionSys("space-id", "environment-id", "extension-id"),
			Extension: cm.ExtensionExtension{
				Name: "Extension Name",
				Src:  cm.NewOptString("https://example.com/extension.js"),
				FieldTypes: []cm.ExtensionExtensionFieldTypesItem{
					{
						Type: "Symbol",
					},
					{
						Type: "Link", LinkType: cm.NewOptString("Entry"),
					},
					{
						Type: "Array",
						Items: cm.NewOptExtensionExtensionFieldTypesItemItems(
							cm.ExtensionExtensionFieldTypesItemItems{Type: "Symbol"},
						),
					},
					{
						Type: "Array",
						Items: cm.NewOptExtensionExtensionFieldTypesItemItems(
							cm.ExtensionExtensionFieldTypesItemItems{Type: "Link", LinkType: cm.NewOptString("Entry")},
						),
					},
				},
				Sidebar: cm.NewOptBool(true),
				Parameters: cm.NewOptAppDefinitionParameters(cm.AppDefinitionParameters{
					Installation: []cm.AppDefinitionParameter{
						{
							ID: "parameter-a",
						},
					},
					Instance: []cm.AppDefinitionParameter{
						{
							ID:      "parameter-b",
							Options: []jx.Raw{[]byte(testJSON("option-a"))},
						},
					},
				}),
			},
		},
	}

	seed := []byte(`{"extension":{"name":"Extension Name","srcdoc":"","fieldTypes":[]},
		"parameters":{ "b": [null, {}, [], 9007199254740993, 1.234567890123456789, -0, 1e+30], "a": 1 },
		"sys":{"id":"extension-id","type":"Extension","version":1,"space":{"sys":{"type":"Link","linkType":"Space","id":"space-id"}},"environment":{"sys":{"type":"Link","linkType":"Environment","id":"environment-id"}}}}`)

	fuzzModelRoundTrip(f, corpus, seed, checkExtensionRoundTrip)
}

func TestExtensionModelRoundTrip(t *testing.T) {
	t.Parallel()

	text := rapid.StringN(0, 12, 48)
	source := testdata.RandomZeroable(rapid.Map(text, cm.NewOptString))
	fieldType := rapid.Map(appFieldType(), func(field cm.AppDefinitionLocationsItemFieldTypesItem) cm.ExtensionExtensionFieldTypesItem {
		result := cm.ExtensionExtensionFieldTypesItem{Type: field.Type, LinkType: field.LinkType}
		if items, ok := field.Items.Get(); ok {
			result.Items.SetTo(cm.ExtensionExtensionFieldTypesItemItems(items))
		}

		return result
	})
	fieldTypes := testdata.RandomZeroable(rapid.SliceOfN(fieldType, 0, 4))

	rapid.Check(t, func(t *rapid.T) {
		input := cm.Extension{
			Sys: cm.NewExtensionSys(text.Draw(t, "space"), text.Draw(t, "environment"), text.Draw(t, "id")),
			Extension: cm.ExtensionExtension{
				Name:       text.Draw(t, "name"),
				Src:        source.Draw(t, "src"),
				Srcdoc:     source.Draw(t, "srcdoc"),
				Sidebar:    testdata.RandomZeroable(rapid.Map(rapid.Bool(), cm.NewOptBool)).Draw(t, "sidebar"),
				FieldTypes: fieldTypes.Draw(t, "fieldTypes"),
				Parameters: drawAppDefinitionParameters(t),
			},
			Parameters: testdata.RandomZeroable(appParameterJSON()).Draw(t, "installation values"),
		}

		checkExtensionRoundTrip(t.Context(), t, input)
	})
}

func checkExtensionRoundTrip(ctx context.Context, t rapid.TB, input cm.Extension) {
	t.Helper()

	model, diags := NewExtensionModelFromResponse(ctx, input)
	require.Empty(t, diags)
	require.Equal(t, types.StringValue(input.Sys.Space.Sys.ID), model.SpaceID)
	require.Equal(t, types.StringValue(input.Sys.Environment.Sys.ID), model.EnvironmentID)
	require.Equal(t, types.StringValue(input.Sys.ID), model.ExtensionID)
	require.Equal(t, types.StringValue(input.Sys.Space.Sys.ID+"/"+input.Sys.Environment.Sys.ID+"/"+input.Sys.ID), model.ID)
	require.NotNil(t, model.Extension)

	wantSource := func(source cm.OptString) types.String {
		if source.Set {
			return types.StringValue(source.Value)
		}

		return types.StringNull()
	}
	require.Equal(t, wantSource(input.Extension.Src), model.Extension.Src)
	require.Equal(t, wantSource(input.Extension.Srcdoc), model.Extension.SrcDoc)

	// Read preserves both sources independently. Only a request needs exactly one.
	actual, diags := model.ToExtensionData(model, path.Empty())

	if input.Extension.Src.IsSet() == input.Extension.Srcdoc.IsSet() {
		wantPath := "extension.src"
		if input.Extension.Src.IsSet() {
			wantPath = "extension.srcdoc"
		}

		require.Len(t, diags, 1)
		require.Equal(t, []string{wantPath}, attributeDiagnosticPaths(t, diags))
		require.Zero(t, actual)

		return
	}

	require.Empty(t, diags)
	want := cm.ExtensionData{Extension: input.Extension, Parameters: canonicalModelJSON(t, input.Parameters)}
	want.Extension.Parameters = canonicalAppDefinitionParameters(t, input.Extension.Parameters)
	actual.Parameters = canonicalModelJSON(t, actual.Parameters)
	actual.Extension.Parameters = canonicalAppDefinitionParameters(t, actual.Extension.Parameters)
	require.Equal(t, want, actual)
}

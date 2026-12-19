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

func FuzzAppDefinitionResourceModelRoundTrip(f *testing.F) {
	corpus := []cm.AppDefinition{
		{
			Sys:  cm.NewAppDefinitionSys("organization-id", "app-definition-id"),
			Name: "App Definition Name",
		},
		{
			Sys:    cm.NewAppDefinitionSys("organization-id", "app-definition-id"),
			Name:   "App Definition Name",
			Src:    cm.NewOptString("https://example.com/app-definition.js"),
			Bundle: cm.NewOptAppBundleLink(cm.NewAppBundleLink("app-bundle-id")),
			Locations: []cm.AppDefinitionLocationsItem{
				{
					Location: "app-config",
				},
				{
					Location: "entry-field",
					FieldTypes: []cm.AppDefinitionLocationsItemFieldTypesItem{
						{
							Type: "Symbol",
						},
						{
							Type: "Link", LinkType: cm.NewOptString("Entry"),
						},
						{
							Type: "Array",
							Items: cm.NewOptAppDefinitionLocationsItemFieldTypesItemItems(
								cm.AppDefinitionLocationsItemFieldTypesItemItems{Type: "Symbol"},
							),
						},
						{
							Type: "Array",
							Items: cm.NewOptAppDefinitionLocationsItemFieldTypesItemItems(
								cm.AppDefinitionLocationsItemFieldTypesItemItems{Type: "Link", LinkType: cm.NewOptString("Entry")},
							),
						},
					},
				},
				{
					Location: "page",
					NavigationItem: cm.NewOptAppDefinitionLocationsItemNavigationItem(cm.AppDefinitionLocationsItemNavigationItem{
						Name: "Page",
						Path: "/page",
					}),
				},
			},
			Parameters: cm.NewOptAppDefinitionParameters(cm.AppDefinitionParameters{
				Installation: []cm.AppDefinitionParameter{
					{
						ID: "parameter-a",
						Labels: cm.NewOptAppDefinitionParameterLabels(cm.AppDefinitionParameterLabels{
							Empty: cm.NewOptString("empty"),
						}),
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
	}

	seed := []byte(`{"name":"App Definition Name",
		"parameters":{"installation":[{"id":"parameter-a","type":"Symbol","name":"Parameter A","default":{ "b": [null, {}, [], 9007199254740993, 1.234567890123456789, -0, 1e+30], "a": 1 },"options":[{ "b":2, "a":1 },null,{},[]]}],"instance":[]},
		"sys":{"id":"app-definition-id","type":"AppDefinition","organization":{"sys":{"type":"Link","linkType":"Organization","id":"organization-id"}}}}`)

	fuzzModelRoundTrip(f, corpus, seed, checkAppDefinitionRoundTrip)
}

func TestAppDefinitionModelRoundTrip(t *testing.T) {
	t.Parallel()

	text := rapid.StringN(0, 12, 48)
	fieldTypes := testdata.RandomZeroable(rapid.SliceOfN(appFieldType(), 0, 4))
	locations := rapid.Custom(func(t *rapid.T) cm.AppDefinitionLocationsItem {
		location := cm.AppDefinitionLocationsItem{
			Location:   rapid.OneOf(rapid.Just("entry-field"), text).Draw(t, "location"),
			FieldTypes: fieldTypes.Draw(t, "fieldTypes"),
		}
		if rapid.Bool().Draw(t, "navigation") {
			location.NavigationItem.SetTo(cm.AppDefinitionLocationsItemNavigationItem{
				Name: text.Draw(t, "name"), Path: text.Draw(t, "path"),
			})
		}

		return location
	})

	rapid.Check(t, func(t *rapid.T) {
		input := cm.AppDefinition{
			Sys:        cm.NewAppDefinitionSys(text.Draw(t, "organization"), text.Draw(t, "id")),
			Name:       text.Draw(t, "name"),
			Src:        testdata.RandomZeroable(rapid.Map(text, cm.NewOptString)).Draw(t, "src"),
			Locations:  testdata.RandomZeroable(rapid.SliceOfN(locations, 0, 4)).Draw(t, "locations"),
			Parameters: drawAppDefinitionParameters(t),
		}
		if rapid.Bool().Draw(t, "bundle") {
			input.Bundle.SetTo(cm.NewAppBundleLink(text.Draw(t, "bundle ID")))
		}

		checkAppDefinitionRoundTrip(t.Context(), t, input)
	})
}

func checkAppDefinitionRoundTrip(ctx context.Context, t rapid.TB, input cm.AppDefinition) {
	t.Helper()

	model, diags := NewAppDefinitionResourceModelFromResponse(ctx, input)
	require.Empty(t, diags)
	require.Equal(t, types.StringValue(input.Sys.Organization.Sys.ID), model.OrganizationID)
	require.Equal(t, types.StringValue(input.Sys.ID), model.AppDefinitionID)
	require.Equal(t, types.StringValue(input.Sys.Organization.Sys.ID+"/"+input.Sys.ID), model.ID)

	actual, diags := model.ToAppDefinitionData(AppDefinitionBaseModel{}, path.Empty())
	require.Empty(t, diags)

	want := cm.AppDefinitionData{
		Name: input.Name, Src: input.Src, Bundle: input.Bundle, Locations: input.Locations,
		Parameters: canonicalAppDefinitionParameters(t, input.Parameters),
	}
	// The model retains only the bundle ID. The request must supply the
	// AppBundle discriminator even for an irregular response.
	if want.Bundle.IsSet() {
		want.Bundle.Value.Sys.Type = "Link"
		want.Bundle.Value.Sys.LinkType = "AppBundle"
	}

	actual.Parameters = canonicalAppDefinitionParameters(t, actual.Parameters)
	require.Equal(t, want, actual)
}

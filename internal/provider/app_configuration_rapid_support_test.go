package provider_test

import (
	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/testdata"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"pgregory.net/rapid"
)

// Both resources expose the same field types under different generated Go
// types. Include ordinary arrays of links and opaque, irregular responses.
func appFieldType() *rapid.Generator[cm.AppDefinitionLocationsItemFieldTypesItem] {
	text := rapid.StringN(0, 12, 48)
	link := rapid.SampledFrom([]string{"Entry", "Asset"})
	optional := testdata.RandomZeroable(rapid.Map(text, cm.NewOptString))

	return rapid.Custom(func(t *rapid.T) cm.AppDefinitionLocationsItemFieldTypesItem {
		var field cm.AppDefinitionLocationsItemFieldTypesItem

		switch rapid.IntRange(0, 3).Draw(t, "shape") {
		case 0:
			field.Type = "Symbol"
		case 1:
			field.Type = "Link"
			field.LinkType.SetTo(link.Draw(t, "linkType"))
		case 2:
			field.Type = "Array"

			items := cm.AppDefinitionLocationsItemFieldTypesItemItems{Type: "Symbol"}
			if rapid.Bool().Draw(t, "array of links") {
				items.Type = "Link"
				items.LinkType.SetTo(link.Draw(t, "items.linkType"))
			}

			field.Items.SetTo(items)
		case 3:
			field.Type = text.Draw(t, "type")
			field.LinkType = optional.Draw(t, "linkType")

			if rapid.Bool().Draw(t, "items") {
				field.Items.SetTo(cm.AppDefinitionLocationsItemFieldTypesItemItems{
					Type: text.Draw(t, "items.type"), LinkType: optional.Draw(t, "items.linkType"),
				})
			}
		}

		return field
	})
}

func appParameterJSON() *rapid.Generator[jx.Raw] {
	return rapid.Map(testdata.NormalizedJSONValue(), func(value jsontypes.Normalized) jx.Raw {
		return jx.Raw(value.ValueString())
	})
}

// The same parameter definitions occur on App Definitions and Extensions.
// Generate representable response values without imposing write validation.
func drawAppDefinitionParameters(t *rapid.T) cm.OptAppDefinitionParameters {
	t.Helper()

	if !rapid.Bool().Draw(t, "parameters present") {
		return cm.OptAppDefinitionParameters{}
	}

	text := rapid.StringN(0, 12, 48)
	optional := testdata.RandomZeroable(rapid.Map(text, cm.NewOptString))
	raw := appParameterJSON()
	parameter := rapid.Custom(func(t *rapid.T) cm.AppDefinitionParameter {
		value := cm.AppDefinitionParameter{
			ID: text.Draw(t, "id"), Name: text.Draw(t, "name"), Type: text.Draw(t, "type"),
			Description: optional.Draw(t, "description"),
			Required:    testdata.RandomZeroable(rapid.Map(rapid.Bool(), cm.NewOptBool)).Draw(t, "required"),
			Default:     testdata.RandomZeroable(raw).Draw(t, "default"),
			Options:     testdata.RandomZeroable(rapid.SliceOfN(raw, 0, 3)).Draw(t, "options"),
		}
		if rapid.Bool().Draw(t, "labels") {
			value.Labels.SetTo(cm.AppDefinitionParameterLabels{
				Empty: optional.Draw(t, "empty"), True: optional.Draw(t, "true"), False: optional.Draw(t, "false"),
			})
		}

		return value
	})

	list := testdata.RandomZeroable(rapid.SliceOfN(parameter, 0, 3))

	return cm.NewOptAppDefinitionParameters(cm.AppDefinitionParameters{
		Installation: list.Draw(t, "installation"), Instance: list.Draw(t, "instance"),
	})
}

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fieldValidationCase struct {
	name, field, link string
	raw               string
	problems          []string
}

func TestContentTypeFieldValidationRules(t *testing.T) {
	t.Parallel()

	checkFieldValidations(t, []fieldValidationCase{
		{
			name: "object field size", field: "Object",
			raw: `{"size":{"max":20}}`,
		},
		{
			name: "size bound with extension", field: "Symbol",
			raw:      `{"size":{"future":0,"min":"banana"},"future":true}`,
			problems: []string{"future is an unsupported member of this validation schema.", "size.future is an unsupported member of this validation schema.", "size.min requires number or null, got string."},
		},
		{
			name: "whole array count", field: "Array",
			raw: `{"size":{"min":0.0,"max":1.20e2}}`,
		},
		{
			name: "fractional array count", field: "Array",
			raw:      `{"size":{"max":9007199254740993.1}}`,
			problems: []string{"size.max requires a nonnegative whole number, got 9007199254740993.1."},
		},
		{
			name: "array rule", field: "Array",
			raw:      `{"linkContentType":["post"]}`,
			problems: []string{"linkContentType requires a field of type Link, got Array."},
		},
		{
			name: "numeric range", field: "Number",
			raw: `{"range":{"min":-2.5,"max":0}}`,
		},
		{
			name: "unique on wrong type", field: "Date",
			raw:      `{"unique":true}`,
			problems: []string{"unique requires a field of type Symbol or Integer or Number, got Date."},
		},
		{
			name: "entry rule on asset", field: "Link", link: "Asset",
			raw:      `{"linkContentType":["post"]}`,
			problems: []string{"linkContentType requires a Link to Entry, got a Link to Asset."},
		},
		{
			name: "asset rule on entry", field: "Link", link: "Entry",
			raw:      `{"assetFileSize":{}}`,
			problems: []string{"assetFileSize requires a Link to Asset, got a Link to Entry."},
		},
		{
			name: "unfamiliar link target", field: "Link", link: "Future",
			raw: `{"linkContentType":""}`,
		},
		{
			name: "new field type", field: "Future",
			raw: `{"enabledMarks":["future-mark"]}`,
		},
		{
			name:     "unknown field type known constraint",
			raw:      `{"unique":[]}`,
			problems: []string{"unique requires boolean, got array."},
		},
		{
			name: "legacy Compose Entry link", field: "Link", link: "Entry",
			raw:      `{"relationshipType":["Composition"]}`,
			problems: []string{"relationshipType is an unsupported member of this validation schema. Legacy Compose composition relationships require the assembly-types header."},
		},
		{
			name: "impossible calendar date", field: "Date",
			raw:      `{"dateRange":{"min":"2026-02-30"}}`,
			problems: []string{"dateRange.min requires a valid calendar date, got 2026-02-30."},
		},
		{
			name: "inverted calendar dates", field: "Date",
			raw:      `{"dateRange":{"min":"2026-02-10","max":"2026-02-08"}}`,
			problems: []string{"dateRange.max requires a date on or after min, got 2026-02-08."},
		},
		{
			name: "both size bounds null", field: "Text",
			raw:      `{"size":{"min":null,"max":null}}`,
			problems: []string{"size requires a non-null min or max, got neither bound."},
		},
		{
			name: "negative character count", field: "RichText",
			raw:      `{"size":{"min":-1}}`,
			problems: []string{"size.min requires a nonnegative whole number, got -1."},
		},
		{
			name: "fractional range on Integer", field: "Integer",
			raw: `{"range":{"min":-1.5}}`,
		},
		{
			name: "inverted range", field: "Number",
			raw:      `{"range":{"min":10,"max":2}}`,
			problems: []string{"range.max requires a value at least as large as min, got 2."},
		},
		{
			name: "numeric date with alias", field: "Date",
			raw: `{"dateRange":{"min":1660000000.5,"before":"bad"}}`,
		},
		{
			name: "offsetless date", field: "Date",
			raw: `{"dateRange":{"max":"2026-03-18T14:30"}}`,
		},
		{
			name: "aliases alone", field: "Date",
			raw:      `{"dateRange":{"after":"2020","before":null}}`,
			problems: []string{"dateRange requires a non-null min or max, got neither bound."},
		},
		{
			name: "fractional file size", field: "Link", link: "Asset",
			raw: `{"assetFileSize":{"min":-1.5}}`,
		},
		{
			name: "empty second axis", field: "Link", link: "Asset",
			raw: `{"assetImageDimensions":{"width":{"min":0},"height":{"min":null,"max":null}}}`,
		},
		{
			name: "no image bound", field: "Link", link: "Asset",
			raw:      `{"assetImageDimensions":{"width":{},"height":{"min":null}}}`,
			problems: []string{"assetImageDimensions requires a non-null width or height bound, got none."},
		},
		{
			name: "fractional pixel", field: "Link", link: "Asset",
			raw:      `{"assetImageDimensions":{"width":{"max":0.5}}}`,
			problems: []string{"assetImageDimensions.width.max requires a nonnegative whole number, got 0.5."},
		},
		{
			name: "asset hyperlink accepts content type rule", field: "RichText",
			raw: `{"nodes":{"asset-hyperlink":[{"linkContentType":["a"],"message":{"custom":true}}]}}`,
		},
		{
			name: "duplicate resource sources", field: "RichText",
			raw: `{
  "nodes": {
    "resource-hyperlink": {
      "allowedResources": [
        {
          "type": "Contentful:Entry",
          "source": "crn:contentful:::content:spaces/a",
          "contentTypes": [
            "foo"
          ]
        },
        {
          "type": "Contentful:Entry",
          "source": "crn:contentful:::content:spaces/a",
          "contentTypes": [
            "bar"
          ]
        }
      ]
    }
  }
}`,
			problems: []string{"nodes.resource-hyperlink.allowedResources[1].source requires a distinct source, got a repeated source."},
		},
		{
			name: "ordinary node occurrence bounds", field: "RichText",
			raw:      `{"nodes":{"paragraph":[{"size":{"min":4,"max":2}}]}}`,
			problems: []string{"nodes.paragraph[0].size.max requires a value at least as large as min, got 2."},
		},
		{
			name: "member name containing a dot", field: "Symbol",
			raw:      `{"size":{"min":1,"max.value":2}}`,
			problems: []string{`size["max.value"] is an unsupported member of this validation schema.`},
		},
		{
			name: "unknown member alongside inverted range", field: "Integer",
			raw:      `{"range":{"min":8,"max":4,"mx":3}}`,
			problems: []string{"range.mx is an unsupported member of this validation schema.", "range.max requires a value at least as large as min, got 4."},
		},
	})
}

func TestContentTypeRichTextResourceNodeDependencies(t *testing.T) {
	t.Parallel()

	for _, node := range []string{"embedded-resource-inline", "embedded-resource-block", "resource-hyperlink"} {
		t.Run(node, func(t *testing.T) {
			t.Parallel()

			target := validationTarget{fieldType: "RichText"}
			listPath := path.Root("fields").AtListIndex(1).AtName("validations")
			enabled := jsontypes.NewNormalizedValue(`{"enabledNodeTypes":["` + node + `"]}`)
			definition := jsontypes.NewNormalizedValue(`{"nodes":{"` + node + `":{"validations":[{"size":{"max":2}},{"linkContentType":"post"}],"allowedResources":[{"type":"Contentful:Entry","source":"crn:contentful:::content:spaces/foreign","contentTypes":["post"]}]}}}`)
			oneRule := NewTypedList([]jsontypes.Normalized{enabled})
			diags := target.validateList(listPath, oneRule, false)
			require.Equal(t, []string{listPath.AtListIndex(0).String()}, mutationDiagnosticPaths(t, diags))
			require.Contains(t, diags[0].Detail(), "enabledNodeTypes[0] requires a matching nodes."+node)
			_, diags = target.requestValidations(listPath, oneRule)
			require.Equal(t, []string{listPath.AtListIndex(0).String()}, mutationDiagnosticPaths(t, diags))

			withExtension := jsontypes.NewNormalizedValue(`{"enabledNodeTypes":["` + node + `"],"extension":true}`)
			diags = target.validateList(listPath, NewTypedList([]jsontypes.Normalized{withExtension}), false)
			require.Len(t, diags, 2)
			require.Contains(t, diags[0].Detail(), "extension is an unsupported member")
			require.Contains(t, diags[1].Detail(), "enabledNodeTypes[0] requires a matching nodes."+node)

			rules := NewTypedList([]jsontypes.Normalized{enabled, jsontypes.NewNormalizedUnknown()})
			require.Empty(t, target.validateList(listPath, rules, false))

			rules = NewTypedList([]jsontypes.Normalized{enabled, definition, definition})
			values, diags := target.requestValidations(listPath, rules)
			require.Empty(t, diags)
			require.Len(t, values, 3)
			require.Equal(t, definition.ValueString(), string(values[1]))
			require.Equal(t, values[1], values[2])

			disabled := jsontypes.NewNormalizedValue(`{"enabledNodeTypes":[]}`)
			rules = NewTypedList([]jsontypes.Normalized{definition, disabled})
			require.Empty(t, target.validateList(listPath, rules, false))
		})
	}
}

func checkFieldValidations(t *testing.T, cases []fieldValidationCase) {
	t.Helper()

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			listPath := path.Root("fields").AtListIndex(1).AtName("validations")
			elementPath := listPath.AtListIndex(0)
			rules := NewTypedList([]jsontypes.Normalized{jsontypes.NewNormalizedValue(test.raw)})
			diags := (validationTarget{fieldType: test.field, linkType: test.link}).validateList(listPath, rules, false)
			require.Len(t, diags, len(test.problems))

			paths := mutationDiagnosticPaths(t, diags)
			for index, problem := range test.problems {
				assert.Equal(t, problem, diags[index].Detail())
				assert.Equal(t, elementPath.String(), paths[index])
			}
		})
	}
}

func TestContentTypeFieldValidationItemPath(t *testing.T) {
	t.Parallel()

	server, err := providerserver.NewProtocol6WithError(New("test"))()
	require.NoError(t, err)

	field := contentTypeValidationField()
	field["id"] = "links"
	field["type"] = "Array"
	field["validations"] = []string{`{"size":{"min":0}}`}
	field["items"] = map[string]any{"type": "Link", "link_type": "Asset", "validations": []string{`{"linkContentType":["post"]}`}}
	plan := contentTypeValidationPlan(t, []any{contentTypeValidationField(), field})
	dynamic, err := tfprotov6.NewDynamicValue(plan.Schema.Type().TerraformType(t.Context()), plan.Raw)
	require.NoError(t, err)
	response, err := server.ValidateResourceConfig(t.Context(), &tfprotov6.ValidateResourceConfigRequest{TypeName: "contentful_content_type", Config: &dynamic})
	require.NoError(t, err)
	require.Len(t, response.Diagnostics, 1)
	assert.Equal(t, tftypes.NewAttributePath().WithAttributeName("fields").WithElementKeyInt(1).WithAttributeName("items").WithAttributeName("validations").WithElementKeyInt(0), response.Diagnostics[0].Attribute)
	assert.Contains(t, response.Diagnostics[0].Detail, "linkContentType requires a Link to Entry")

	var model ContentTypeModel
	require.Empty(t, plan.Get(t.Context(), &model))
	request, diags := model.ToContentTypeRequestData(t.Context(), model)
	require.Empty(t, request.Fields)
	require.Equal(t, []string{"fields[1].items.validations[0]"}, mutationDiagnosticPaths(t, diags))
	require.Contains(t, diags[0].Detail(), "linkContentType requires a Link to Entry")
}

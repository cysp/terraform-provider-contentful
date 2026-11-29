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
			name: "unknown rule", field: "Symbol",
			raw: `{"future":{"nested":null,"number":9007199254740993}}`,
		},
		{
			name: "nullable size bound", field: "Symbol",
			raw: `{"size":{"min":null,"max":0,"future":"yes"},"future":true,"message":null}`,
		},
		{
			name: "object field size", field: "Object",
			raw: `{"size":{"max":20}}`,
		},
		{
			name: "size bound with extension", field: "Symbol",
			raw:      `{"size":{"future":0,"min":"banana"},"future":true}`,
			problems: []string{"size.min requires number or null, got string."},
		},
		{
			name: "CMA PUT example placeholders", field: "Text",
			raw: `{"size":"","regexp":""}`,
			problems: []string{
				"The validation object requires one validation rule per object, got regexp and size.",
				"regexp requires object, got string.",
				"size requires object, got string.",
			},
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
			name: "malformed range", field: "Integer",
			raw:      `{"range":false}`,
			problems: []string{"range requires object, got boolean."},
		},
		{
			name: "numeric choices", field: "Number",
			raw: `{"in":[-2.5,0,1e30,"1",null]}`,
		},
		{
			name: "text choices", field: "Text",
			raw: `{"in":["red","blue"]}`,
		},
		{
			name: "malformed choice", field: "Integer",
			raw:      `{"in":[1,false]}`,
			problems: []string{"in[1] requires string or number or null, got boolean."},
		},
		{
			name: "unique", field: "Integer",
			raw: `{"unique":true}`,
		},
		{
			name: "unique on wrong type", field: "Date",
			raw:      `{"unique":true}`,
			problems: []string{"unique requires a field of type Symbol or Integer or Number, got Date."},
		},
		{
			name: "independent siblings", field: "Symbol",
			raw: `{"unique":"true","future":true,"message":false}`,
			problems: []string{
				"message requires string or null, got boolean.",
				"unique requires boolean, got string.",
			},
		},
		{
			name: "portal regexp", field: "Text",
			raw: `{"regexp":{"pattern":"^abc$","flags":null},"message":"Explain"}`,
		},
		{
			name: "missing pattern", field: "Symbol",
			raw:      `{"regexp":{"flags":"i"}}`,
			problems: []string{"regexp.pattern requires string, got missing member."},
		},
		{
			name: "inverse regexp", field: "Symbol",
			raw: `{"prohibitRegexp":{"pattern":"(bad)","flags":"iu"}}`,
		},
		{
			name: "non-wire regexp", field: "Text",
			raw: `{"prohibitRegexp":{"pattern":{},"flags":true}}`,
			problems: []string{
				"prohibitRegexp.pattern requires string, got object.",
				"prohibitRegexp.flags requires string or null, got boolean.",
			},
		},
		{
			name: "current date bounds", field: "Date",
			raw: `{"dateRange":{"min":"2019-01-01","max":null}}`,
		},
		{
			name: "legacy date bounds", field: "Date",
			raw: `{"dateRange":{"after":null,"before":null,"min":"2026-03-18T14:30+05:30"}}`,
		},
		{
			name: "malformed date bounds", field: "Date",
			raw: `{"dateRange":{"max":false,"min":{}}}`,
			problems: []string{
				"dateRange.min requires string or number or null, got object.",
				"dateRange.max requires string or number or null, got boolean.",
			},
		},
		{
			name: "entry link", field: "Link", link: "Entry",
			raw: `{"linkContentType":["post"],"message":null}`,
		},
		{
			name: "entry rule on asset", field: "Link", link: "Asset",
			raw:      `{"linkContentType":["post"]}`,
			problems: []string{"linkContentType requires a Link to Entry, got a Link to Asset."},
		},
		{
			name: "open MIME groups", field: "Link", link: "Asset",
			raw: `{"linkMimetypeGroup":["image","future-group"]}`,
		},
		{
			name: "malformed MIME group", field: "Link", link: "Asset",
			raw:      `{"linkMimetypeGroup":[{}]}`,
			problems: []string{"linkMimetypeGroup[0] requires string or number or null, got object."},
		},
		{
			name: "byte bounds", field: "Link", link: "Asset",
			raw: `{"assetFileSize":{"min":0,"max":1048576}}`,
		},
		{
			name: "SDK units are not wire values", field: "Link", link: "Asset",
			raw:      `{"assetFileSize":{"max":"1 MB"}}`,
			problems: []string{"assetFileSize.max requires number or null, got string."},
		},
		{
			name: "one image dimension", field: "Link", link: "Asset",
			raw: `{"assetImageDimensions":{"width":{"min":100,"max":null}}}`,
		},
		{
			name: "image dimension shapes", field: "Link", link: "Asset",
			raw: `{"assetImageDimensions":{"width":10,"height":{"max":[]}}}`,
			problems: []string{
				"assetImageDimensions.width requires object, got number.",
				"assetImageDimensions.height.max requires number or null, got array.",
			},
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
			name: "open marks", field: "RichText",
			raw: `{"enabledMarks":["future-mark",2,null]}`,
		},
		{
			name: "invalid Rich Text lists", field: "RichText",
			raw: `{"enabledMarks":[false],"enabledNodeTypes":"heading-2"}`,
			problems: []string{
				"The validation object requires one validation rule per object, got enabledMarks and enabledNodeTypes.",
				"enabledMarks[0] requires string or number or null, got boolean.",
				"enabledNodeTypes requires array, got string.",
			},
		},
	})
}

func TestContentTypeFieldValidationBoundaries(t *testing.T) {
	t.Parallel()

	checkFieldValidations(t, []fieldValidationCase{
		{
			name: "legacy Compose Entry link", field: "Link", link: "Entry",
			raw:      `{"relationshipType":["Composition"]}`,
			problems: []string{"relationshipType requires the legacy Compose assembly-types header, got an ordinary Contentful draft write."},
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
			name: "message alone", field: "Text",
			raw:      `{"message":null}`,
			problems: []string{"The validation object requires a validation rule, got no rule."},
		},
		{
			name: "compatibility with legacy selector", field: "Symbol",
			raw: `{"present":true}`,
		},
		{
			name: "unrecognized bound", field: "Symbol",
			raw: `{"size":{"exact":4}}`,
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
			name: "empty enumeration", field: "Symbol",
			raw:      `{"in":[]}`,
			problems: []string{"in requires a nonempty array, got an empty array."},
		},
		{
			name: "empty pattern", field: "Symbol",
			raw:      `{"prohibitRegexp":{"pattern":""}}`,
			problems: []string{"prohibitRegexp.pattern requires a nonempty string, got an empty string."},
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
			name: "empty Entry ID list", field: "Link", link: "Entry",
			raw:      `{"linkContentType":[]}`,
			problems: []string{"linkContentType requires a nonempty array, got an empty array."},
		},
		{
			name: "scalar MIME group", field: "Link", link: "Asset",
			raw: `{"linkMimetypeGroup":"message"}`,
		},
		{
			name: "mixed MIME groups", field: "Link", link: "Asset",
			raw: `{"linkMimetypeGroup":[null,2,"image"]}`,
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
			name: "empty marks", field: "RichText",
			raw: `{"enabledMarks":[]}`,
		},
		{
			name: "future node name", field: "RichText",
			raw: `{"enabledNodeTypes":["future-node",null,2]}`,
		},
		{
			name: "cleared Rich Text restrictions", field: "RichText",
			raw: `{"nodes":{}}`,
		},
	})
}

func TestRichTextNodeValidations(t *testing.T) {
	t.Parallel()

	checkFieldValidations(t, []fieldValidationCase{
		{
			name: "entry and asset nodes", field: "RichText",
			raw: `{
  "nodes": {
    "entry-hyperlink": [
      {
        "size": {
          "min": 0,
          "max": null
        }
      },
      {
        "linkContentType": [
          "entry"
        ],
        "message": null
      }
    ],
    "embedded-asset-block": [
      {
        "size": {
          "max": 0
        }
      }
    ]
  }
}`,
		},
		{
			name: "open node and rule", field: "RichText",
			raw: `{"nodes":{"future-node":[{"linkContentType":["a"]}],"embedded-asset-block":[{"future":{"value":false}}]}}`,
		},
		{
			name: "node type error", field: "RichText",
			raw: `{"nodes":{"embedded-entry-block":{},"entry-hyperlink":[false]}}`,
			problems: []string{
				"nodes.embedded-entry-block requires array, got object.",
				"nodes.entry-hyperlink[0] requires object, got boolean.",
			},
		},
		{
			name: "asset hyperlink accepts content type rule", field: "RichText",
			raw: `{"nodes":{"asset-hyperlink":[{"linkContentType":["a"],"message":{"custom":true}}]}}`,
		},
		{
			name: "asset field rule on rich text asset node", field: "RichText",
			raw:      `{"nodes":{"embedded-asset-block":[{"linkMimetypeGroup":["image"]}]}}`,
			problems: []string{"nodes.embedded-asset-block[0].linkMimetypeGroup requires a field validation, got a validation on embedded-asset-block."},
		},
		{
			name: "cross-space node", field: "RichText",
			raw: `{
  "nodes": {
    "embedded-resource-inline": {
      "validations": [
        {
          "size": {
            "min": 0
          },
          "message": null
        }
      ],
      "allowedResources": [
        {
          "type": "Contentful:Entry",
          "source": "crn:contentful:::content:spaces/space",
          "contentTypes": [
            "post"
          ]
        },
        {
          "type": "Future:Resource",
          "custom": 42
        }
      ]
    }
  }
}`,
		},
		{
			name: "empty resource sources", field: "RichText",
			raw:      `{"nodes":{"embedded-resource-inline":{"validations":[],"allowedResources":[]}}}`,
			problems: []string{"nodes.embedded-resource-inline.allowedResources requires at least one allowed resource, got an empty array."},
		},
		{
			name: "missing resource sources", field: "RichText",
			raw:      `{"nodes":{"embedded-resource-block":{"validations":[{"size":{"max":1}}]}}}`,
			problems: []string{"nodes.embedded-resource-block.allowedResources requires an array of allowed resources, got missing member."},
		},
		{
			name: "multiple node selectors", field: "RichText",
			raw:      `{"nodes":{"embedded-entry-inline":[{"size":{"min":1},"linkContentType":"entry"}]}}`,
			problems: []string{"nodes.embedded-entry-inline[0] requires one validation rule per object, got linkContentType and size."},
		},
		{
			name: "future node envelope", field: "RichText",
			raw: `{"nodes":{"future":{"format":42},"secondFuture":[{"unique":true,"future":false}]}}`,
		},
		{
			name: "known malformed rule on future node", field: "RichText",
			raw:      `{"nodes":{"future":[{"future":true,"size":{"min":"bad"}}]}}`,
			problems: []string{"nodes.future[0].size.min requires number or null, got string."},
		},
		{
			name: "resource node envelope", field: "RichText",
			raw:      `{"nodes":{"resource-hyperlink":[]}}`,
			problems: []string{"nodes.resource-hyperlink requires object, got array."},
		},
		{
			name: "resource rule uses node context", field: "RichText",
			raw: `{"nodes":{"embedded-resource-block":{"allowedResources":[{"type":"Contentful:Entry","source":"crn:contentful:::content:spaces/foreign","contentTypes":["a"]}],"validations":[{"linkContentType":["a"]}]}}}`,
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
			name: "resource members", field: "RichText",
			raw: `{"nodes":{"resource-hyperlink":{"allowedResources":[{"type":"Contentful:Entry","contentTypes":[false]}]}}}`,
			problems: []string{
				"nodes.resource-hyperlink.allowedResources[0].source requires string, got missing member.",
				"nodes.resource-hyperlink.allowedResources[0].contentTypes[0] requires string, got boolean.",
			},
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
			require.Equal(t, []string{listPath.AtListIndex(0).String()}, mutationDiagnosticPaths(t, diags))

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

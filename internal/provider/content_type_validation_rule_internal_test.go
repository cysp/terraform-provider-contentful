package provider

import (
	"testing"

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
		},
		{
			name: "whole array count", field: "Array",
			raw: `{"size":{"min":0.0,"max":1.20e2}}`,
		},
		{
			name: "fractional array count", field: "Array",
			raw:      `{"size":{"max":9007199254740993.1}}`,
			problems: []string{"size.max requires a whole number of items, got 9007199254740993.1."},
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
			raw: `{"in":[-2.5,0,1e30]}`,
		},
		{
			name: "text choices", field: "Text",
			raw: `{"in":["red","blue"]}`,
		},
		{
			name: "malformed choice", field: "Integer",
			raw:      `{"in":[1,false]}`,
			problems: []string{"in[1] requires string or number, got boolean."},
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
			name: "JS regexp", field: "Text",
			raw: `{"regexp":{"pattern":"(?<=a)b","flags":null},"message":"Explain"}`,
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
			raw: `{"dateRange":{"after":null,"before":"2020-02-29T00:00:00Z"}}`,
		},
		{
			name: "malformed date bounds", field: "Date",
			raw: `{"dateRange":{"max":2,"after":false}}`,
			problems: []string{
				"dateRange.max requires string or null, got number.",
				"dateRange.after requires string or null, got boolean.",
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
			problems: []string{"linkMimetypeGroup[0] requires string, got object."},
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
			raw: `{"linkContentType":[]}`,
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
			name: "open marks and node names", field: "RichText",
			raw: `{"enabledMarks":["future-mark"],"enabledNodeTypes":["future-node"]}`,
		},
		{
			name: "invalid Rich Text lists", field: "RichText",
			raw: `{"enabledMarks":[false],"enabledNodeTypes":"heading-2"}`,
			problems: []string{
				"enabledMarks[0] requires string, got boolean.",
				"enabledNodeTypes requires array, got string.",
			},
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
			name: "wrong node for entry rule", field: "RichText",
			raw:      `{"nodes":{"asset-hyperlink":[{"linkContentType":["a"]}]}}`,
			problems: []string{"nodes.asset-hyperlink[0].linkContentType requires an Entry node, got asset-hyperlink."},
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
			name: "resource node envelope", field: "RichText",
			raw:      `{"nodes":{"resource-hyperlink":[]}}`,
			problems: []string{"nodes.resource-hyperlink requires object, got array."},
		},
		{
			name: "resource rule uses node context", field: "RichText",
			raw:      `{"nodes":{"embedded-resource-block":{"validations":[{"linkContentType":["a"]}]}}}`,
			problems: []string{"nodes.embedded-resource-block.validations[0].linkContentType requires an Entry node, got embedded-resource-block."},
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

func checkFieldValidations(t *testing.T, cases []fieldValidationCase) {
	t.Helper()

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			elementPath := path.Root("fields").AtListIndex(1).AtName("validations").AtListIndex(2)
			diags := (validationTarget{fieldType: test.field, linkType: test.link}).validateObject(elementPath, test.raw)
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

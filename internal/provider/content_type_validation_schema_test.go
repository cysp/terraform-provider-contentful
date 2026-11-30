package provider_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	"github.com/stretchr/testify/require"
)

func TestAccContentTypeResourceExportsValidationSchema(t *testing.T) {
	t.Parallel()
	runtime := newTerraformTestRuntime(t)
	runtime.writeConfig(t, "")
	output, err := runtime.run(t.Context(), "providers", "schema", "-json")
	require.NoError(t, err, output)

	var schemas tfjson.ProviderSchemas
	require.NoError(t, json.Unmarshal([]byte(output), &schemas))
	provider := schemas.Schemas["registry.terraform.io/cysp/contentful"]
	resource := provider.ResourceSchemas["contentful_content_type"]
	require.EqualValues(t, 1, resource.Version)
	attributes := []map[string]*tfjson.SchemaAttribute{
		resource.Block.Attributes,
		provider.DataSourceSchemas["contentful_content_type"].Block.Attributes,
		provider.DataSourceSchemas["contentful_content_types"].Block.Attributes["content_types"].AttributeNestedType.Attributes,
	}

	for _, root := range attributes {
		fields := root["fields"].AttributeNestedType.Attributes
		for _, owner := range []map[string]*tfjson.SchemaAttribute{fields, fields["items"].AttributeNestedType.Attributes} {
			rules := owner["validations"].AttributeNestedType
			require.Equal(t, tfjson.SchemaNestingModeList, rules.NestingMode)
			require.ElementsMatch(t, []string{"in", "size", "range", "date_range", "regexp", "prohibit_regexp", "unique", "asset_file_size", "asset_image_dimensions", "link_content_type", "link_content_type_scalar", "link_mimetype_group", "link_mimetype_group_scalar", "enabled_node_types", "enabled_marks", "nodes", "message"}, slices.Collect(maps.Keys(rules.Attributes)))

			for _, attribute := range rules.Attributes {
				require.NotEmpty(t, attribute.Description)
			}

			nodes := rules.Attributes["nodes"].AttributeNestedType.Attributes
			require.Equal(t, tfjson.SchemaNestingModeList, nodes["embedded_entry_block"].AttributeNestedType.NestingMode)
			resourceNode := nodes["embedded_resource_block"].AttributeNestedType.Attributes
			require.Contains(t, resourceNode["allowed_resources"].AttributeNestedType.Attributes, "source")
			require.Contains(t, resourceNode["validations"].AttributeNestedType.Attributes, "link_content_type")
		}
	}
}

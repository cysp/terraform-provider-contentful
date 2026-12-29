package provider_test

import (
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The shared contract is to reject null children and defer unknowns. A
// validator can report the collection, a specific key, or a diagnostic
// without a source range when the surrounding configuration contains secrets.
func TestEveryConfigurableResourceCollectionValidatesChildren(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	exemptions := map[string]string{
		"contentful_entry.fields": "entry field values are JSON and explicit JSON null is meaningful",
	}

	for _, resourceFactory := range New("test").Resources(ctx) {
		managedResource := resourceFactory()
		metadataResponse := resource.MetadataResponse{}
		managedResource.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "contentful"}, &metadataResponse)

		schemaResponse := resource.SchemaResponse{}
		managedResource.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)
		require.False(t, schemaResponse.Diagnostics.HasError(), schemaResponse.Diagnostics)

		validateConfigurableCollectionAttributes(t, metadataResponse.TypeName, schemaResponse.Schema.Attributes, exemptions)
	}
}

func validateConfigurableCollectionAttributes(t *testing.T, prefix string, attributes map[string]schema.Attribute, exemptions map[string]string) {
	t.Helper()

	for name, attribute := range attributes {
		attributePath := prefix + "." + name
		if _, exempt := exemptions[attributePath]; exempt || !attribute.IsRequired() && !attribute.IsOptional() {
			continue
		}

		var check func(*testing.T)

		var nested map[string]schema.Attribute

		switch attribute := attribute.(type) {
		case schema.ListAttribute:
			check = func(t *testing.T) {
				t.Helper()
				validateListChildren(t, attribute.ElementType, attribute.Validators)
			}
		case schema.ListNestedAttribute:
			nested = attribute.NestedObject.Attributes
			check = func(t *testing.T) {
				t.Helper()
				validateListChildren(t, attribute.NestedObject.Type(), attribute.Validators)
			}
		case schema.SetAttribute:
			check = func(t *testing.T) {
				t.Helper()
				validateSetChildren(t, attribute.ElementType, attribute.Validators)
			}
		case schema.SetNestedAttribute:
			nested = attribute.NestedObject.Attributes
			check = func(t *testing.T) {
				t.Helper()
				validateSetChildren(t, attribute.NestedObject.Type(), attribute.Validators)
			}
		case schema.MapAttribute:
			check = func(t *testing.T) {
				t.Helper()
				validateMapChildren(t, attribute.ElementType, attribute.Validators)
			}
		case schema.MapNestedAttribute:
			nested = attribute.NestedObject.Attributes
			check = func(t *testing.T) {
				t.Helper()
				validateMapChildren(t, attribute.NestedObject.Type(), attribute.Validators)
			}
		case schema.SingleNestedAttribute:
			nested = attribute.Attributes
		}

		if check != nil {
			t.Run(attributePath, func(t *testing.T) {
				t.Parallel()
				check(t)
			})
		}

		if nested != nil {
			validateConfigurableCollectionAttributes(t, attributePath, nested, exemptions)
		}
	}
}

func validateListChildren(t *testing.T, elementType attr.Type, validators []validator.List) {
	t.Helper()

	assertListDiagnostics(t, validators, types.ListValueMust(elementType, []attr.Value{valueForType(t, elementType, nil)}), true)
	assertListDiagnostics(t, validators, types.ListUnknown(elementType), false)
	assertListDiagnostics(t, validators, types.ListValueMust(elementType, []attr.Value{valueForType(t, elementType, tftypes.UnknownValue)}), false)
}

func validateSetChildren(t *testing.T, elementType attr.Type, validators []validator.Set) {
	t.Helper()

	assertSetDiagnostics(t, validators, types.SetValueMust(elementType, []attr.Value{valueForType(t, elementType, nil)}), true)
	assertSetDiagnostics(t, validators, types.SetUnknown(elementType), false)
	assertSetDiagnostics(t, validators, types.SetValueMust(elementType, []attr.Value{valueForType(t, elementType, tftypes.UnknownValue)}), false)
}

func validateMapChildren(t *testing.T, elementType attr.Type, validators []validator.Map) {
	t.Helper()

	assertMapDiagnostics(t, validators, types.MapValueMust(elementType, map[string]attr.Value{"key": valueForType(t, elementType, nil)}), true)
	assertMapDiagnostics(t, validators, types.MapUnknown(elementType), false)
	assertMapDiagnostics(t, validators, types.MapValueMust(elementType, map[string]attr.Value{"key": valueForType(t, elementType, tftypes.UnknownValue)}), false)

	if _, ok := elementType.TerraformType(t.Context()).(tftypes.List); ok {
		assertMapDiagnostics(t, validators, types.MapValueMust(elementType, map[string]attr.Value{"key": listValueWithElement(t, elementType, nil)}), true)
		assertMapDiagnostics(t, validators, types.MapValueMust(elementType, map[string]attr.Value{"key": listValueWithElement(t, elementType, tftypes.UnknownValue)}), false)
	}
}

//nolint:ireturn
func valueForType(t *testing.T, valueType attr.Type, value any) attr.Value {
	t.Helper()

	result, err := valueType.ValueFromTerraform(t.Context(), tftypes.NewValue(valueType.TerraformType(t.Context()), value))
	require.NoError(t, err)

	return result
}

//nolint:ireturn
func listValueWithElement(t *testing.T, listType attr.Type, element any) attr.Value {
	t.Helper()

	terraformType, ok := listType.TerraformType(t.Context()).(tftypes.List)
	require.True(t, ok)

	result, err := listType.ValueFromTerraform(t.Context(), tftypes.NewValue(terraformType, []tftypes.Value{
		tftypes.NewValue(terraformType.ElementType, element),
	}))
	require.NoError(t, err)

	return result
}

func assertListDiagnostics(t *testing.T, validators []validator.List, value types.List, expectedError bool) {
	t.Helper()

	response := validator.ListResponse{}
	for _, valueValidator := range validators {
		valueValidator.ValidateList(t.Context(), validator.ListRequest{Path: path.Root("value"), ConfigValue: value}, &response)
	}

	assert.Equal(t, expectedError, response.Diagnostics.HasError(), response.Diagnostics)
}

func assertMapDiagnostics(t *testing.T, validators []validator.Map, value types.Map, expectedError bool) {
	t.Helper()

	response := validator.MapResponse{}
	for _, valueValidator := range validators {
		valueValidator.ValidateMap(t.Context(), validator.MapRequest{Path: path.Root("value"), ConfigValue: value}, &response)
	}

	assert.Equal(t, expectedError, response.Diagnostics.HasError(), response.Diagnostics)
}

func assertSetDiagnostics(t *testing.T, validators []validator.Set, value types.Set, expectedError bool) {
	t.Helper()

	response := validator.SetResponse{}
	for _, valueValidator := range validators {
		valueValidator.ValidateSet(t.Context(), validator.SetRequest{Path: path.Root("value"), ConfigValue: value}, &response)
	}

	assert.Equal(t, expectedError, response.Diagnostics.HasError(), response.Diagnostics)
}

package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func contentTypeValidationField() map[string]any {
	return map[string]any{"id": "field", "name": "Field", "type": "Symbol", "localized": false, "required": false, "disabled": false, "omitted": false, "validations": []any{}}
}

func contentTypeValidationPlan(t *testing.T, fields []any) tfsdk.Plan {
	t.Helper()
	schema := ContentTypeResourceSchema(t.Context())
	raw, err := json.Marshal(map[string]any{"space_id": "space", "environment_id": "master", "content_type_id": "type", "name": "Type", "description": "", "display_field": "field", "fields": fields})
	require.NoError(t, err)
	value, err := tftypes.ValueFromJSONWithOpts(raw, schema.Type().TerraformType(t.Context()), tftypes.ValueFromJSONOpts{})
	require.NoError(t, err)

	return tfsdk.Plan{Schema: schema, Raw: value}
}

func TestContentTypeJSONValidation(t *testing.T) {
	t.Parallel()

	server, err := providerserver.NewProtocol6WithError(New("test"))()
	require.NoError(t, err)

	for _, testCase := range []struct {
		name, raw string
		valid     bool
	}{
		{"empty object", "{}", true},
		{"preserve object", `{ "en-US":null,"value":9007199254740993 }`, true},
		{"JSON null", "null", false},
		{"string", `"value"`, false},
		{"number", "42", false},
		{"Boolean", "false", false},
		{"array", "[]", false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			field := contentTypeValidationField()
			field["default_value"] = testCase.raw
			plan := contentTypeValidationPlan(t, []any{field})
			dynamic, err := tfprotov6.NewDynamicValue(plan.Schema.Type().TerraformType(t.Context()), plan.Raw)
			require.NoError(t, err)
			resp, err := server.ValidateResourceConfig(t.Context(), &tfprotov6.ValidateResourceConfigRequest{TypeName: "contentful_content_type", Config: &dynamic})
			require.NoError(t, err)

			var model ContentTypeModel
			require.Empty(t, plan.Get(t.Context(), &model))

			req, diags := model.ToContentTypeRequestData(t.Context(), model)
			if testCase.valid {
				require.Empty(t, resp.Diagnostics)
				require.Empty(t, diags)
				assert.Equal(t, testCase.raw, string(req.Fields[0].DefaultValue))

				return
			}

			require.Len(t, resp.Diagnostics, 1)
			assert.Equal(t, "Invalid Content Type JSON object", resp.Diagnostics[0].Summary)
			require.Equal(t, []string{"fields[0].default_value"}, mutationDiagnosticPaths(t, diags))
			require.Nil(t, req.Fields)
		})
	}
}

func TestContentTypeDuplicateFieldValidation(t *testing.T) {
	t.Parallel()

	server, err := providerserver.NewProtocol6WithError(New("test"))()
	require.NoError(t, err)
	plan := contentTypeValidationPlan(t, []any{contentTypeValidationField(), contentTypeValidationField()})
	dynamic, err := tfprotov6.NewDynamicValue(plan.Schema.Type().TerraformType(t.Context()), plan.Raw)
	require.NoError(t, err)
	response, err := server.ValidateResourceConfig(t.Context(), &tfprotov6.ValidateResourceConfigRequest{TypeName: "contentful_content_type", Config: &dynamic})
	require.NoError(t, err)
	require.Len(t, response.Diagnostics, 1)
	assert.Equal(t, tftypes.NewAttributePath().WithAttributeName("fields").WithElementKeyInt(1).WithAttributeName("id"), response.Diagnostics[0].Attribute)

	var model ContentTypeModel
	require.Empty(t, plan.Get(t.Context(), &model))
	_, diags := model.ToContentTypeRequestData(t.Context(), model)
	require.Equal(t, []string{"fields[1].id"}, mutationDiagnosticPaths(t, diags))
	require.Empty(t, plan.SetAttribute(t.Context(), path.Root("fields").AtListIndex(1).AtName("id"), types.StringUnknown()))
	dynamic, err = tfprotov6.NewDynamicValue(plan.Schema.Type().TerraformType(t.Context()), plan.Raw)
	require.NoError(t, err)
	response, err = server.ValidateResourceConfig(t.Context(), &tfprotov6.ValidateResourceConfigRequest{TypeName: "contentful_content_type", Config: &dynamic})
	require.NoError(t, err)
	require.Empty(t, response.Diagnostics)
}

func TestContentTypeJSONRequestRejectsMalformedJSON(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"", "{", "{} {}", "invalid json"} {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()

			field := contentTypeValidationField()
			field["default_value"] = raw
			plan := contentTypeValidationPlan(t, []any{field})

			var model ContentTypeModel
			require.Empty(t, plan.Get(t.Context(), &model))
			converted, diags := model.ToContentTypeRequestData(t.Context(), model)
			require.Nil(t, converted.Fields)
			require.Equal(t, []string{"fields[0].default_value"}, mutationDiagnosticPaths(t, diags))
		})
	}
}

func TestContentTypeValidationChecksKnownSiblings(t *testing.T) {
	t.Parallel()

	server, err := providerserver.NewProtocol6WithError(New("test"))()
	require.NoError(t, err)
	plan := contentTypeValidationPlan(t, []any{contentTypeValidationField(), contentTypeValidationField(), contentTypeValidationField()})
	require.Empty(t, plan.SetAttribute(t.Context(), path.Root("fields").AtListIndex(0).AtName("id"), types.StringUnknown()))
	require.Empty(t, plan.SetAttribute(t.Context(), path.Root("fields").AtListIndex(0).AtName("default_value"), jsontypes.NewNormalizedUnknown()))
	require.Empty(t, plan.SetAttribute(t.Context(), path.Root("fields").AtListIndex(1).AtName("default_value"), jsontypes.NewNormalizedValue("[]")))
	dynamic, err := tfprotov6.NewDynamicValue(plan.Schema.Type().TerraformType(t.Context()), plan.Raw)
	require.NoError(t, err)
	response, err := server.ValidateResourceConfig(t.Context(), &tfprotov6.ValidateResourceConfigRequest{TypeName: "contentful_content_type", Config: &dynamic})
	require.NoError(t, err)
	require.Len(t, response.Diagnostics, 2)

	paths := make([]string, 0, len(response.Diagnostics))
	for _, diagnostic := range response.Diagnostics {
		paths = append(paths, diagnostic.Attribute.String())
	}

	require.ElementsMatch(t, []string{
		tftypes.NewAttributePath().WithAttributeName("fields").WithElementKeyInt(1).WithAttributeName("default_value").String(),
		tftypes.NewAttributePath().WithAttributeName("fields").WithElementKeyInt(2).WithAttributeName("id").String(),
	}, paths)
}

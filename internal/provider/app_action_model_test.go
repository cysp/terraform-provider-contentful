//nolint:testpackage // Exercise effective Plan conversion and response reconciliation directly.
package provider

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func appActionTestModel() AppActionModel {
	return AppActionModel{
		IDIdentityModel: NewIDIdentityModelFromMultipartID("org", "app", "action"),
		OrganizationID:  types.StringValue("org"),
		AppDefinitionID: types.StringValue("app"),
		AppActionID:     types.StringValue("action"),
		Name:            types.StringValue("Action"),
		Category:        types.StringValue("Custom"),
		Type:            types.StringValue("endpoint"),
		URL:             types.StringValue("https://example.invalid/action"),
		Parameters:      jsontypes.NewNormalizedValue(testJSON([]any{})),
		Timeouts:        TimeoutsNull(),
	}
}

func appActionTestResponse() cm.AppAction {
	return cm.AppAction{
		Sys: cm.AppActionSys{
			ID:            "action",
			Type:          cm.AppActionSysTypeAppAction,
			Organization:  cm.NewOrganizationLink("org"),
			AppDefinition: cm.NewAppDefinitionLink("app"),
		},
		Name:       "Action",
		Category:   "Custom",
		Type:       "endpoint",
		URL:        cm.NewOptString("https://example.invalid/action"),
		Parameters: jx.Raw(testJSON([]any{})),
	}
}

func TestAppActionRequest(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		category                                   string
		parameters, parametersSchema, resultSchema jsontypes.Normalized
		want                                       map[string]any
	}{
		"legacy empty": {
			category:   "Custom",
			parameters: jsontypes.NewNormalizedValue(testJSON([]any{})),

			want: map[string]any{
				"name": "Action", "category": "Custom", "type": "endpoint",
				"url": "https://example.invalid/action", "parameters": []any{},
			},
		},
		"schema input": {
			category:         "Custom",
			parametersSchema: jsontypes.NewNormalizedValue(testJSON(map[string]any{"type": "object"})),
			resultSchema:     jsontypes.NewNormalizedValue(testJSON(map[string]any{"type": "string"})),

			want: map[string]any{
				"name": "Action", "category": "Custom", "type": "endpoint",
				"url":              "https://example.invalid/action",
				"parametersSchema": map[string]any{"type": "object"},
				"resultSchema":     map[string]any{"type": "string"},
			},
		},
		"builtin input omitted": {
			category: "Entries.v1.0",

			want: map[string]any{
				"name": "Action", "category": "Entries.v1.0", "type": "endpoint",
				"url": "https://example.invalid/action",
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			plan := appActionTestModel()
			plan.Category = types.StringValue(test.category)
			plan.Parameters = test.parameters
			plan.ParametersSchema = test.parametersSchema
			plan.ResultSchema = test.resultSchema

			body, diags := plan.ToAppActionData()
			require.Empty(t, diags)

			encoded, err := body.MarshalJSON()
			require.NoError(t, err)
			assert.JSONEq(t, testJSON(test.want), string(encoded))
		})
	}
}

func TestAppActionRequestRejectsInvalidInputs(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		alter    func(*AppActionModel)
		wantPath string
	}{
		{name: "unknown parameters", alter: func(plan *AppActionModel) { plan.Parameters = jsontypes.NewNormalizedUnknown() }, wantPath: "parameters"},
		{name: "missing custom input", alter: func(plan *AppActionModel) { plan.Parameters = jsontypes.NewNormalizedNull() }, wantPath: "parameters"},
		{name: "both custom inputs", alter: func(plan *AppActionModel) {
			plan.ParametersSchema = jsontypes.NewNormalizedValue(testJSON(map[string]any{}))
		}, wantPath: "parameters"},
		{name: "builtin input rejected", alter: func(plan *AppActionModel) { plan.Category = types.StringValue("Entries.v1.0") }, wantPath: "parameters"},
		{name: "unknown builtin parameters", alter: func(plan *AppActionModel) {
			plan.Category = types.StringValue("Entries.v1.0")
			plan.Parameters = jsontypes.NewNormalizedUnknown()
		}, wantPath: "parameters"},
		{name: "unsupported category", alter: func(plan *AppActionModel) {
			plan.Category = types.StringValue("Future.v1.0")
			plan.Parameters = jsontypes.NewNormalizedNull()
		}, wantPath: "category"},
		{name: "unknown name", alter: func(plan *AppActionModel) { plan.Name = types.StringUnknown() }, wantPath: "name"},
		{name: "unknown description", alter: func(plan *AppActionModel) { plan.Description = types.StringUnknown() }, wantPath: "description"},
		{name: "both executors", alter: func(plan *AppActionModel) { plan.FunctionID = types.StringValue("fn") }, wantPath: "url"},
		{name: "HTTP endpoint", alter: func(plan *AppActionModel) { plan.URL = types.StringValue("http://example.invalid") }, wantPath: "url"},
		{name: "null legacy member rejected", alter: func(plan *AppActionModel) { plan.Parameters = jsontypes.NewNormalizedValue(testJSON([]any{nil})) }, wantPath: "parameters"},
		{name: "JSON null schema", alter: func(plan *AppActionModel) { plan.ResultSchema = jsontypes.NewNormalizedValue(testJSON(nil)) }, wantPath: "result_schema"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			plan := appActionTestModel()
			test.alter(&plan)

			_, diags := plan.ToAppActionData()
			assert.Equal(t, []string{test.wantPath}, attributeDiagnosticPaths(t, diags))
		})
	}
}

func TestAppActionResponseReconciliation(t *testing.T) {
	t.Parallel()

	plan := appActionTestModel()
	plan.ParametersSchema = jsontypes.NewNormalizedValue(`{ "type": "object", "properties": {} }`)
	plan.Parameters = jsontypes.NewNormalizedNull()
	response := appActionTestResponse()
	response.Parameters = nil
	response.ParametersSchema = jx.Raw(`{"properties":{},"type":"object"}`)
	require.NotEqual(t, plan.ParametersSchema.ValueString(), string(response.ParametersSchema))
	data, consistency := reconcileAppActionResponse(t.Context(), response, plan, plan.AppActionBaseModel)
	require.False(t, consistency.HasError(), "%v", consistency)
	assert.Equal(t, plan.ParametersSchema, data.ParametersSchema)

	response.Description = cm.NewOptString("unexpected")
	data, consistency = reconcileAppActionResponse(t.Context(), response, plan, plan.AppActionBaseModel)
	assert.Equal(t, []string{"description"}, attributeDiagnosticPaths(t, consistency))
	assert.Equal(t, "unexpected", data.Description.ValueString())
	assert.Equal(t, jsontypes.NewNormalizedValue(`{"properties":{},"type":"object"}`), data.ParametersSchema, "no partial planned JSON overlay after mismatch")

	response.Description.Reset()
	wrongApp := response
	wrongApp.Sys.AppDefinition = cm.NewAppDefinitionLink("other-app")
	data, consistency = reconcileAppActionResponse(t.Context(), wrongApp, plan, plan.AppActionBaseModel)
	assert.Equal(t, []string{"app_definition_id"}, attributeDiagnosticPaths(t, consistency))
	assert.Equal(t, "org/app/action", data.ID.ValueString())

	response.Sys.ID = "other"
	response.Sys.Organization = cm.NewOrganizationLink("other-org")
	data, consistency = reconcileAppActionResponse(t.Context(), response, plan, plan.AppActionBaseModel)
	assert.ElementsMatch(t, []string{"organization_id", "app_action_id"}, attributeDiagnosticPaths(t, consistency))
	assert.Equal(t, "org/app/action", data.ID.ValueString())
}

func TestAppActionBuiltinResponseProjection(t *testing.T) {
	t.Parallel()

	plan := appActionTestModel()
	plan.Category = types.StringValue("Entries.v1.0")
	plan.Parameters = jsontypes.NewNormalizedNull()
	plan.ParametersSchema = jsontypes.NewNormalizedValue(testJSON(map[string]any{}))
	response := appActionTestResponse()
	response.Category = "Entries.v1.0"
	response.ParametersSchema = jx.Raw(testJSON(map[string]any{}))
	response.Parameters = jx.Raw(testJSON([]any{map[string]any{"id": "entryIds"}}))
	data, consistency := reconcileAppActionResponse(t.Context(), response, plan, plan.AppActionBaseModel)
	require.False(t, consistency.HasError(), "%v", consistency)
	assert.True(t, data.Parameters.IsNull())
	assert.Equal(t, testJSON(map[string]any{}), data.ParametersSchema.ValueString())

	discovered, diags := appActionResponse(response, plan.AppActionBaseModel)
	require.False(t, diags.HasError())
	assert.JSONEq(t, testJSON([]any{map[string]any{"id": "entryIds"}}), discovered.Parameters.ValueString())

	response.Category = "Custom"
	data, consistency = reconcileAppActionResponse(t.Context(), response, plan, plan.AppActionBaseModel)
	require.True(t, consistency.HasError())
	assert.Equal(t, "Custom", data.Category.ValueString())
	assert.JSONEq(t, testJSON([]any{map[string]any{"id": "entryIds"}}), data.Parameters.ValueString())
}

func TestAppActionResponsePreservesIrregularValues(t *testing.T) {
	t.Parallel()

	response := appActionTestResponse()
	response.Type = "future"
	response.Category = "Future.v1.0"
	response.Function = cm.NewOptFunctionLink(cm.NewFunctionLink("fn"))
	response.ParametersSchema = jx.Raw(testJSON(nil))
	data, identityDiags := appActionResponse(response, appActionTestModel().AppActionBaseModel)
	require.False(t, identityDiags.HasError())
	assert.Equal(t, "future", data.Type.ValueString())
	assert.Equal(t, "Future.v1.0", data.Category.ValueString())
	assert.Equal(t, "fn", data.FunctionID.ValueString())
	assert.False(t, data.URL.IsNull())
	assert.Equal(t, "null", data.ParametersSchema.ValueString())
}

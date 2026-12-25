package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestWebhookResponseUsesExactKeyForOmittedSecretValues(t *testing.T) {
	t.Parallel()

	fallback := WebhookModel{Headers: NewTypedMap(map[string]TypedObject[WebhookHeaderValue]{
		"X-Token":   NewTypedObject(WebhookHeaderValue{Secret: types.BoolValue(false), Value: types.StringValue("previous")}),
		"X-Empty":   NewTypedObject(WebhookHeaderValue{Secret: types.BoolValue(true), Value: types.StringValue("")}),
		"X-Unknown": NewTypedObject(WebhookHeaderValue{Secret: types.BoolValue(true), Value: types.StringUnknown()}),
	})}
	response := completeWebhookMutationResponse()
	response.Headers = cm.WebhookDefinitionHeaders{
		{Key: "X-Token", Secret: cm.NewOptBool(true)},
		{Key: "x-token", Secret: cm.NewOptBool(true)},
		{Key: "X-Empty", Secret: cm.NewOptBool(true)},
		{Key: "X-Unknown", Secret: cm.NewOptBool(true)},
	}

	state, diags := NewWebhookResourceModelFromResponse(t.Context(), response, fallback)
	require.Empty(t, diags)
	require.Equal(t, map[string]TypedObject[WebhookHeaderValue]{
		"X-Token":   NewTypedObject(WebhookHeaderValue{Secret: types.BoolValue(true), Value: types.StringNull()}),
		"x-token":   NewTypedObject(WebhookHeaderValue{Secret: types.BoolValue(true), Value: types.StringNull()}),
		"X-Empty":   NewTypedObject(WebhookHeaderValue{Secret: types.BoolValue(true), Value: types.StringValue("")}),
		"X-Unknown": NewTypedObject(WebhookHeaderValue{Secret: types.BoolValue(true), Value: types.StringNull()}),
	}, state.Headers.Elements())
}

func TestWebhookDuplicateResponseHeaders(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name, first, last string
	}{
		{"plan value last", "different", "header-value"},
		{"plan value first", "header-value", "different"},
		{"identical", "header-value", "header-value"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			plan := completeWebhookMutationPlan()
			response := completeWebhookMutationResponse()
			response.Headers = cm.WebhookDefinitionHeaders{
				{Key: "X-Test", Value: cm.NewOptString(test.first)},
				{Key: "X-Test", Value: cm.NewOptString(test.last)},
			}

			read, warnings := NewWebhookResourceModelFromResponse(t.Context(), response, plan)
			require.Len(t, warnings, 1)
			require.Equal(t, "Duplicate webhook header in response", warnings[0].Summary())
			require.Equal(t, []string{"headers"}, attributeWarningPaths(t, warnings))
			require.Equal(t, test.last, read.Headers.Elements()["X-Test"].Value().Value.ValueString())

			state, diags, consistency, confirmed := ReconcileWebhookMutationResponse(t.Context(), response, plan, plan.WebhookID)
			require.True(t, confirmed)
			require.Equal(t, warnings, diags)
			requireReconciliationPaths(t, consistency, "headers")
			require.True(t, state.Headers.Equal(read.Headers))
		})
	}
}

func TestWebhookResponsePreservesCaseDistinctOrdinaryHeaders(t *testing.T) {
	t.Parallel()

	response := completeWebhookMutationResponse()
	response.Headers = append(response.Headers, cm.WebhookDefinitionHeader{Key: "x-test", Value: cm.NewOptString("second")})

	state, diags := NewWebhookResourceModelFromResponse(t.Context(), response, WebhookModel{})
	require.Empty(t, diags)
	require.Equal(t, "header-value", state.Headers.Elements()["X-Test"].Value().Value.ValueString())
	require.Equal(t, "second", state.Headers.Elements()["x-test"].Value().Value.ValueString())
}

package provider_test

import (
	"encoding/json"
	"maps"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookMutationResponsePreservesPasswordOnlyWhenAbsent(t *testing.T) {
	t.Parallel()

	planned := types.StringValue("planned-password")
	returned := types.StringValue("returned-password")

	for name, test := range map[string]struct {
		plan   types.String
		fields map[string]any
		want   types.String
		paths  []string
	}{
		"omitted":                        {plan: planned, want: planned},
		"omitted without prior password": {plan: types.StringNull(), want: types.StringNull()},
		"explicit null":                  {plan: planned, fields: map[string]any{"httpBasicPassword": nil}, want: types.StringNull(), paths: []string{"http_basic_password"}},
		"changed":                        {plan: planned, fields: map[string]any{"httpBasicPassword": "returned-password"}, want: returned, paths: []string{"http_basic_password"}},
		"changed username":               {plan: planned, fields: map[string]any{"httpBasicUsername": "other"}, want: types.StringNull(), paths: []string{"http_basic_password", "http_basic_username"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			raw := testJSONObject(rawWebhookWithoutBasicPassword)
			maps.Copy(raw, test.fields)

			var response cm.WebhookDefinition
			require.NoError(t, json.Unmarshal([]byte(testJSON(raw)), &response))

			plan := WebhookModel{
				SpaceID:           types.StringValue("space"),
				WebhookID:         types.StringValue("raw-webhook"),
				Name:              types.StringValue("Basic webhook"),
				URL:               types.StringValue("https://example.com/webhook"),
				Active:            types.BoolValue(true),
				Topics:            NewTypedListFromStringSlice([]string{"Entry.publish"}),
				HTTPBasicUsername: types.StringValue("user"),
				HTTPBasicPassword: test.plan,
				Headers:           NewTypedMapUnknown[TypedObject[WebhookHeaderValue]](),
			}

			state, responseDiags, consistencyDiags, confirmed := ReconcileWebhookMutationResponse(t.Context(), response, plan, plan.WebhookID)
			require.Empty(t, responseDiags)
			requireReconciliationPaths(t, consistencyDiags, test.paths...)
			assert.True(t, confirmed)
			assert.Equal(t, test.want, state.HTTPBasicPassword)

			for _, diagnostic := range consistencyDiags {
				message := diagnostic.Summary() + " " + diagnostic.Detail()
				assert.NotContains(t, message, "planned-password")
				assert.NotContains(t, message, "returned-password")
			}
		})
	}
}

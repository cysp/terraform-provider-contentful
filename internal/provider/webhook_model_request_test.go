package provider_test

import (
	"net/http"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookCreateNestedValues(t *testing.T) {
	t.Parallel()

	api := newTestCMAServer(t)
	api.RegisterSpaceEnvironment("space", "master")
	recorder := newCMARequestRecorder(t, api)
	server := configuredProtocolServer(t, recorder)

	schema := WebhookResourceSchema(t.Context())
	prior := nullResourceDynamicValue(t, schema)
	secret := map[string]any{"secret": true}
	values := map[string]any{
		"space_id": "space", "name": "Notify", "url": "https://example.com/webhook",
		"active": true, "topics": []string{"Entry.publish", "Entry.delete"},
		"http_basic_username": "user", "http_basic_password": "password",
		"headers": map[string]any{
			"X-Public": map[string]any{"secret": false, "value": "public"},
			"X-Secret": secret,
		},
		"filters": []any{
			map[string]any{"equals": map[string]any{"doc": "sys.type", "value": "Entry"}},
			map[string]any{"in": map[string]any{"doc": "sys.contentType.sys.id", "values": []string{"article", "author"}}},
			map[string]any{"regexp": map[string]any{"doc": "sys.id", "pattern": "^post-"}},
			map[string]any{"not": map[string]any{"equals": map[string]any{"doc": "sys.environment.sys.id", "value": "sandbox"}}},
			map[string]any{"not": map[string]any{"in": map[string]any{"doc": "sys.space.sys.id", "values": []string{"archive", "preview"}}}},
			map[string]any{"not": map[string]any{"regexp": map[string]any{"doc": "sys.createdBy.sys.id", "pattern": "^bot-"}}},
		},
		"transformation": map[string]any{
			"method": "PATCH", "content_type": "application/json", "include_content_length": false,
			"body": testJSON(map[string]any{"message": "{ /payload/sys/id }"}),
		},
	}
	proposed := mutationEndpointDynamicValue(t, schema, values)
	secret["value_wo"] = "ephemeral"
	config := mutationEndpointDynamicValue(t, schema, values)

	plan, err := server.PlanResourceChange(t.Context(), &tfprotov6.PlanResourceChangeRequest{
		TypeName: "contentful_webhook", PriorState: &prior, ProposedNewState: &proposed, Config: &config,
	})
	require.NoError(t, err)
	require.Empty(t, plan.Diagnostics, "%s", testJSON(plan.Diagnostics))
	require.NotNil(t, plan.PlannedState)

	result, err := server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: "contentful_webhook", PriorState: &prior, PlannedState: plan.PlannedState, PlannedPrivate: plan.PlannedPrivate, Config: &config,
	})
	require.NoError(t, err)

	requests := recorder.allRequests()
	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].method)
	assert.Equal(t, "/spaces/space/webhook_definitions", requests[0].path)
	assert.Empty(t, requests[0].version)
	assert.JSONEq(t, testJSON(map[string]any{
		"name": "Notify", "url": "https://example.com/webhook", "active": true,
		"topics":            []string{"Entry.publish", "Entry.delete"},
		"httpBasicUsername": "user", "httpBasicPassword": "password",
		"headers": []any{
			map[string]any{"key": "X-Public", "value": "public", "secret": false},
			map[string]any{"key": "X-Secret", "value": "ephemeral", "secret": true},
		},
		"filters": []any{
			map[string]any{"equals": []any{map[string]any{"doc": "sys.type"}, "Entry"}},
			map[string]any{"in": []any{map[string]any{"doc": "sys.contentType.sys.id"}, []string{"article", "author"}}},
			map[string]any{"regexp": []any{map[string]any{"doc": "sys.id"}, map[string]any{"pattern": "^post-"}}},
			map[string]any{"not": map[string]any{"equals": []any{map[string]any{"doc": "sys.environment.sys.id"}, "sandbox"}}},
			map[string]any{"not": map[string]any{"in": []any{map[string]any{"doc": "sys.space.sys.id"}, []string{"archive", "preview"}}}},
			map[string]any{"not": map[string]any{"regexp": []any{map[string]any{"doc": "sys.createdBy.sys.id"}, map[string]any{"pattern": "^bot-"}}}},
		},
		"transformation": map[string]any{
			"method": "PATCH", "contentType": "application/json", "includeContentLength": false,
			"body": map[string]any{"message": "{ /payload/sys/id }"},
		},
	}), string(requests[0].body))

	// The returned headers must match the proposed values, which never contained the write-only value.
	require.Empty(t, result.Diagnostics, "%s", testJSON(result.Diagnostics))
	require.NotNil(t, result.NewState)

	attributes := func(value *tfprotov6.DynamicValue) map[string]tftypes.Value {
		t.Helper()
		raw, err := value.Unmarshal(schema.Type().TerraformType(t.Context()))
		require.NoError(t, err)

		var attrs map[string]tftypes.Value
		require.NoError(t, raw.As(&attrs))

		return attrs
	}
	want, got := attributes(&proposed), attributes(result.NewState)

	for _, name := range []string{"headers", "filters", "transformation", "http_basic_password"} {
		require.Contains(t, want, name)
		require.Contains(t, got, name)
		assert.True(t, want[name].Equal(got[name]), "%s: expected %s, got %s", name, want[name], got[name])
	}
}

func TestWebhookModelFilterContainerSemantics(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		filters TypedList[TypedObject[WebhookFilterValue]]
		wire    any
		reject  bool
	}{
		"null clears filters":  {filters: NewTypedListNull[TypedObject[WebhookFilterValue]]()},
		"empty sends an array": {filters: NewTypedList([]TypedObject[WebhookFilterValue]{}), wire: []any{}},
		"unknown fails closed": {filters: NewTypedListUnknown[TypedObject[WebhookFilterValue]](), reject: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model := WebhookModel{
				Name: types.StringValue("Notify"), URL: types.StringValue("https://example.com/webhook"),
				Topics:  NewTypedList([]types.String{types.StringValue("Entry.publish")}),
				Filters: test.filters, Active: types.BoolValue(true),
			}

			request, diags := model.ToWebhookDefinitionData(t.Context(), path.Empty())
			if test.reject {
				require.True(t, diags.HasError())
				assert.Equal(t, []string{"filters"}, attributeDiagnosticPaths(t, diags))
				assert.Equal(t, cm.WebhookDefinitionData{}, request)

				return
			}

			require.Empty(t, diags)

			encoded, err := request.MarshalJSON()
			require.NoError(t, err)
			assert.JSONEq(t, testJSON(map[string]any{
				"name": "Notify", "url": "https://example.com/webhook", "active": true, "topics": []string{"Entry.publish"},
				"httpBasicUsername": nil, "httpBasicPassword": nil, "transformation": nil, "filters": test.wire,
			}), string(encoded))
		})
	}
}

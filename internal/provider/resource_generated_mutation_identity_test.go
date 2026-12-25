package provider_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A known computed Plan ID is an artificial protocol input here: it constrains
// consistency but does not select a server-generated POST identity.
func TestGeneratedMutationIdentityRemainsResponseOwnedAcrossPlanConstraints(t *testing.T) {
	t.Parallel()

	cases := []struct {
		typeName, attribute, createPath, deletePath, id string
		schema                                          schema.Schema
		plan, body                                      map[string]any
		identity                                        map[string]string
		parents                                         []string
		omitConfiguredID                                bool
	}{
		{
			typeName: "contentful_preview_environment", attribute: "preview_environment_id", schema: PreviewEnvironmentResourceSchema(t.Context()),
			identity:   map[string]string{"space_id": "space", "preview_environment_id": "allocated"},
			parents:    []string{"space_id"},
			createPath: "/spaces/space/preview_environments", deletePath: "/spaces/space/preview_environments/allocated", id: "space/allocated",
			plan:             map[string]any{"space_id": "space", "name": "Preview", "description": "", "content_type_configurations": map[string]any{"page": map[string]any{"url": "https://preview.invalid/page"}}},
			body:             endpointBody("PreviewEnvironment", map[string]any{"name": "Returned", "description": "", "configurations": []any{}}),
			omitConfiguredID: true,
		},
		{
			typeName: "contentful_role", attribute: "role_id", schema: RoleResourceSchema(t.Context()),
			identity:   map[string]string{"space_id": "space", "role_id": "allocated"},
			parents:    []string{"space_id"},
			createPath: "/spaces/space/roles", deletePath: "/spaces/space/roles/allocated", id: "space/allocated",
			plan: map[string]any{"space_id": "space", "name": "Role", "permissions": map[string]any{"ContentModel": []any{"read"}}, "policies": []any{map[string]any{"actions": []any{"read"}, "effect": "allow"}}},
			body: endpointBody("Role", map[string]any{"name": "Returned", "permissions": map[string]any{}}),
		},
		{
			typeName: "contentful_webhook", attribute: "webhook_id", schema: WebhookResourceSchema(t.Context()),
			identity:   map[string]string{"space_id": "space", "webhook_id": "allocated"},
			createPath: "/spaces/space/webhook_definitions", deletePath: "/spaces/space/webhook_definitions/allocated", id: "space/allocated",
			plan: map[string]any{"space_id": "space", "name": "Webhook", "url": "https://example.com/webhook", "active": true},
			body: endpointBody("WebhookDefinition", map[string]any{"name": "Returned", "url": "https://example.test/returned", "topics": []any{"Entry.delete"}}),
		},
		{
			typeName: "contentful_locale", attribute: "locale_id", schema: LocaleResourceSchema(t.Context()),
			identity:   map[string]string{"space_id": "space", "locale_id": "allocated", "environment_id": "environment"},
			parents:    []string{"space_id", "environment_id"},
			createPath: "/spaces/space/environments/environment/locales", deletePath: "/spaces/space/environments/environment/locales/allocated", id: "space/environment/allocated",
			plan: map[string]any{"space_id": "space", "environment_id": "environment", "name": "English (Australia)", "code": "en-AU", "content_delivery_api": true, "content_management_api": true, "optional": false, "default": false},
			body: endpointBody("Locale", map[string]any{"name": "Returned", "code": "en-US", "fallbackCode": nil, "default": false, "contentDeliveryApi": true, "contentManagementApi": true, "optional": true}),
		},
	}

	for _, test := range cases {
		type constraint struct {
			name          string
			value         types.String
			expectIDError bool
			wrongParent   string
		}

		constraints := []constraint{
			{name: "known", value: types.StringValue("planned"), expectIDError: true},
			{name: "null", value: types.StringNull(), expectIDError: true},
			{name: "unknown", value: types.StringUnknown()},
		}

		// Only vary parent IDs on the ordinary unknown-ID plan. Webhook
		// rejects a foreign space before publishing recovery state.
		for _, parent := range test.parents {
			constraints = append(constraints, constraint{name: parent, value: types.StringUnknown(), wrongParent: parent})
		}

		for _, scenario := range constraints {
			t.Run(test.typeName+"/"+scenario.name, func(t *testing.T) {
				t.Parallel()

				body := endpointResponse(t, test.body, test.identity, test.attribute, scenario.wrongParent)
				api := &protocolResponses{bodies: []map[string]any{body, nil}}
				protocol := configuredProtocolServer(t, api)
				prior := nullResourceDynamicValue(t, test.schema)
				input := mutationEndpointDynamicValue(t, test.schema, test.plan)
				raw, err := input.Unmarshal(test.schema.Type().TerraformType(t.Context()))
				require.NoError(t, err)

				frameworkPlan := tfsdk.Plan{Schema: test.schema, Raw: raw}
				require.Empty(t, frameworkPlan.SetAttribute(t.Context(), path.Root("id"), types.StringUnknown()))
				require.Empty(t, frameworkPlan.SetAttribute(t.Context(), path.Root(test.attribute), scenario.value))
				planned, err := tfprotov6.NewDynamicValue(test.schema.Type().TerraformType(t.Context()), frameworkPlan.Raw)
				require.NoError(t, err)
				// Preview endpoint selection follows Config presence while effective Plan
				// values remain consistency constraints for the generated result.
				if test.omitConfiguredID {
					require.Empty(t, frameworkPlan.SetAttribute(t.Context(), path.Root(test.attribute), types.StringNull()))
				}

				configuration, err := tfprotov6.NewDynamicValue(test.schema.Type().TerraformType(t.Context()), frameworkPlan.Raw)
				require.NoError(t, err)
				response, err := protocol.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{TypeName: test.typeName, PriorState: &prior, PlannedState: &planned, Config: &configuration})
				require.NoError(t, err)
				request := api.requireRequest(t, http.MethodPost, test.createPath, "")

				var fields map[string]any
				require.NoError(t, json.Unmarshal(request, &fields))
				assert.NotContains(t, fields, "id")

				errorPaths := map[string]bool{}

				for _, diagnostic := range response.Diagnostics {
					if diagnostic.Severity == tfprotov6.DiagnosticSeverityError && diagnostic.Attribute != nil {
						errorPaths[diagnostic.Attribute.String()] = true
					}
				}

				assert.Equal(t, scenario.expectIDError, errorPaths[tftypes.NewAttributePath().WithAttributeName(test.attribute).String()])
				assertMutationTarget(t, test.schema, response, test.identity, test.id)

				if scenario.wrongParent == "" {
					var private map[string][]byte
					require.NoError(t, json.Unmarshal(response.Private, &private))
					assert.Equal(t, "73", string(private["version"]))
				} else {
					assert.True(t, errorPaths[tftypes.NewAttributePath().WithAttributeName(scenario.wrongParent).String()])

					retry := maps.Clone(test.plan)
					retry["id"], retry[test.attribute] = test.id, "allocated"
					requireRevokedMutationVersion(t, protocol, test.typeName, response, mutationEndpointDynamicValue(t, test.schema, retry))
					api.requireNoRequests(t)
				}

				deleted, err := protocol.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
					TypeName: test.typeName, PriorState: response.NewState, PlannedIdentity: response.NewIdentity,
					PlannedState: &prior, Config: &prior, PlannedPrivate: response.Private,
				})
				require.NoError(t, err)
				require.Empty(t, deleted.Diagnostics)
				api.requireRequest(t, http.MethodDelete, test.deletePath, "")
			})
		}
	}
}

func TestResourceCreateRequiresGeneratedID(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name, sysID, endpoint string
		schema                schema.Schema
		plan, body            map[string]any
	}{
		{
			name: "entry", sysID: "entry_id", endpoint: "/spaces/space/environments/env/entries", schema: EntryResourceSchema(t.Context()),
			plan: map[string]any{"space_id": "space", "environment_id": "env", "content_type_id": "article", "fields": map[string]any{}},
			body: endpointBody("Entry", map[string]any{"fields": map[string]any{}}),
		},
		{
			name: "role", sysID: "role_id", endpoint: "/spaces/space/roles", schema: RoleResourceSchema(t.Context()),
			plan: map[string]any{"space_id": "space", "name": "Role", "permissions": map[string]any{"ContentModel": []any{"read"}}, "policies": []any{map[string]any{"effect": "allow", "actions": []any{"read"}}}},
			body: endpointBody("Role", map[string]any{"name": "Role", "permissions": map[string]any{"ContentModel": []any{"read"}}, "policies": []any{map[string]any{"effect": "allow", "actions": []any{"read"}}}}),
		},
		{
			name: "locale", sysID: "locale_id", endpoint: "/spaces/space/environments/env/locales", schema: LocaleResourceSchema(t.Context()),
			plan: map[string]any{"space_id": "space", "environment_id": "env", "name": "English", "code": "en-US", "default": false, "content_delivery_api": true, "content_management_api": true, "optional": false},
			body: endpointBody("Locale", map[string]any{"name": "English", "code": "en-US", "default": false, "contentDeliveryApi": true, "contentManagementApi": true, "optional": false, "fallbackCode": nil}),
		},
		{
			name: "team", sysID: "team_id", endpoint: "/organizations/org/teams", schema: TeamResourceSchema(t.Context()),
			plan: map[string]any{"organization_id": "org", "name": "Team"},
			body: endpointBody("Team", map[string]any{"name": "Team", "description": ""}),
		},
		{
			name: "app_definition", sysID: "app_definition_id", endpoint: "/organizations/org/app_definitions", schema: AppDefinitionResourceSchema(t.Context()),
			plan: map[string]any{"organization_id": "org", "name": "App", "locations": []any{}},
			body: endpointBody("AppDefinition", map[string]any{"name": "App", "locations": []any{}}),
		},
		{
			name: "team_space_membership", sysID: "team_space_membership_id", endpoint: "/spaces/space/team_space_memberships", schema: TeamSpaceMembershipResourceSchema(t.Context()),
			plan: map[string]any{"space_id": "space", "team_id": "returned-team", "admin": false, "roles": []any{}},
			body: endpointBody("TeamSpaceMembership", map[string]any{"admin": false, "roles": []any{}}),
		},
		{
			name: "delivery_api_key", sysID: "api_key_id", endpoint: "/spaces/space/api_keys", schema: DeliveryAPIKeyResourceSchema(t.Context()),
			plan: map[string]any{"space_id": "space", "name": "Key", "environments": []any{}},
			body: endpointBody("ApiKey", map[string]any{"name": "Key", "description": "", "accessToken": "dummy-secret", "environments": []any{}, "preview_api_key": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "PreviewApiKey", "id": "preview"}}}),
		},
		{
			name: "personal_access_token", sysID: "id", endpoint: "/users/me/access_tokens", schema: PersonalAccessTokenResourceSchema(t.Context()),
			plan: map[string]any{"name": "Token", "scopes": []any{"content_management_read"}},
			body: endpointBody("PersonalAccessToken", map[string]any{"name": "Token", "scopes": []any{"content_management_read"}, "token": "dummy-secret"}),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			body := endpointResponse(t, test.body, map[string]string{"space_id": "space", "environment_id": "env", "content_type_id": "article", "organization_id": "org", test.sysID: ""}, test.sysID, "")
			api := &protocolResponses{bodies: []map[string]any{body}}
			server := configuredProtocolServer(t, api)
			prior := nullResourceDynamicValue(t, test.schema)
			config := mutationEndpointDynamicValue(t, test.schema, test.plan)

			raw, err := config.Unmarshal(test.schema.Type().TerraformType(t.Context()))
			require.NoError(t, err)

			plan := tfsdk.Plan{Schema: test.schema, Raw: raw}
			require.Empty(t, plan.SetAttribute(t.Context(), path.Root("id"), types.StringUnknown()))
			require.Empty(t, plan.SetAttribute(t.Context(), path.Root(test.sysID), types.StringUnknown()))

			planned, err := tfprotov6.NewDynamicValue(raw.Type(), plan.Raw)
			require.NoError(t, err)

			result, err := server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
				TypeName: "contentful_" + test.name, PriorState: &prior, PlannedState: &planned, Config: &config,
			})
			require.NoError(t, err)
			api.requireRequest(t, http.MethodPost, test.endpoint, "")
			require.Len(t, result.Diagnostics, 1)
			assert.Equal(t, tfprotov6.DiagnosticSeverityError, result.Diagnostics[0].Severity)
			assert.Equal(t, "Missing generated resource ID", result.Diagnostics[0].Summary)
			assert.Equal(t, tftypes.NewAttributePath().WithAttributeName(test.sysID), result.Diagnostics[0].Attribute)
			assert.NotContains(t, result.Diagnostics[0].Detail, "dummy-secret")
			require.NotNil(t, result.NewState)

			isNull, err := result.NewState.IsNull()
			require.NoError(t, err)
			assert.True(t, isNull)

			if result.NewIdentity != nil && result.NewIdentity.IdentityData != nil {
				isNull, err := result.NewIdentity.IdentityData.IsNull()
				require.NoError(t, err)
				assert.True(t, isNull)
			}

			assert.Empty(t, result.Private)
		})
	}
}

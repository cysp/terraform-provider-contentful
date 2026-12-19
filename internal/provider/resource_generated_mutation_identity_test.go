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

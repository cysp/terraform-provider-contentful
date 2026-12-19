package provider_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"sync/atomic"
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mutationEndpointCase struct {
	name                                 string
	schema                               schema.Schema
	plan                                 map[string]any
	prior                                map[string]any
	body                                 map[string]any
	createMethod, createPath, updatePath string
	createIdentity, updateIdentity       map[string]string
	createDiagnostics, updateDiagnostics []string
	createID, updateID                   string
	returned                             map[string]any
	versioned                            bool
}

func TestResourceMutationsRetainAddressedEndpointAndReturnedValues(t *testing.T) {
	t.Parallel()

	for _, test := range mutationEndpointCases(t) {
		for _, operation := range []string{"create", "update"} {
			if operation == "update" && test.updatePath == "" {
				continue
			}

			t.Run(test.name+"/"+operation, func(t *testing.T) {
				t.Parallel()

				testMutationEndpoint(t, test, operation)
			})
		}
	}
}

func testMutationEndpoint(t *testing.T, test mutationEndpointCase, operation string) {
	t.Helper()

	method, endpoint, expectedIdentity, expectedID := test.createMethod, test.createPath, test.createIdentity, test.createID

	expectedDiagnostics := test.createDiagnostics
	if operation == "update" {
		method, endpoint, expectedIdentity, expectedID = http.MethodPut, test.updatePath, test.updateIdentity, test.updateID
		expectedDiagnostics = test.updateDiagnostics
	}

	body := testJSON(test.body)

	var calls atomic.Int64

	providerServer := configuredProtocolServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		assert.Equal(t, method, r.Method)
		assert.Equal(t, endpoint, r.URL.Path)

		if operation == "update" && test.versioned {
			assert.Equal(t, "31", r.Header.Get("X-Contentful-Version"))
		}

		w.Header().Set("Content-Type", "application/json")

		status := http.StatusOK
		if method == http.MethodPost {
			status = http.StatusCreated
		}

		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	values := maps.Clone(test.plan)
	values["id"] = expectedID
	planned := mutationEndpointDynamicValue(t, test.schema, values)
	prior := nullResourceDynamicValue(t, test.schema)

	if operation == "update" {
		previous := maps.Clone(values)

		previous["name"] = "Prior"
		if _, exists := values["name"]; !exists {
			delete(previous, "name")
		}

		if _, exists := values["parameters"]; exists {
			previous["parameters"] = map[string]string{"value": `"prior"`}
		}

		maps.Copy(previous, test.prior)
		prior = mutationEndpointDynamicValue(t, test.schema, previous)
	}

	result, err := providerServer.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: "contentful_" + test.name, PriorState: &prior, PlannedState: &planned, Config: &planned, PlannedPrivate: privateVersionBytes(t, 31),
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, calls.Load(), result.Diagnostics)

	assertMutationEndpoint(t, test, result, expectedIdentity, expectedID, expectedDiagnostics)
}

func assertMutationEndpoint(t *testing.T, test mutationEndpointCase, result *tfprotov6.ApplyResourceChangeResponse, expectedIdentity map[string]string, expectedID string, expectedDiagnostics []string) {
	t.Helper()

	for _, diagnostic := range result.Diagnostics {
		t.Logf("%s: %s", diagnostic.Summary, diagnostic.Detail)
	}

	assert.Len(t, result.Diagnostics, len(expectedDiagnostics), result.Diagnostics)

	for _, diagnostic := range result.Diagnostics {
		assert.Equal(t, tfprotov6.DiagnosticSeverityError, diagnostic.Severity)
		assert.Contains(t, diagnostic.Summary, "identity")
	}

	for _, name := range expectedDiagnostics {
		foundDiagnostic := false

		for _, diagnostic := range result.Diagnostics {
			if diagnostic.Attribute != nil && diagnostic.Attribute.Equal(tftypes.NewAttributePath().WithAttributeName(name)) {
				foundDiagnostic = true
			}
		}

		assert.True(t, foundDiagnostic, "missing attribute diagnostic for %s", name)
	}

	stateAttributes := assertMutationTarget(t, test.schema, result, expectedIdentity, expectedID)
	for name, expected := range test.returned {
		actual := stateAttributes[name]
		want, err := tftypes.ValueFromJSONWithOpts([]byte(testJSON(expected)), actual.Type(), tftypes.ValueFromJSONOpts{})
		require.NoError(t, err)
		assert.True(t, want.Equal(actual), "returned attribute %s: want %s, got %s", name, want, actual)
	}

	if test.versioned {
		var private map[string][]byte
		if len(result.Private) != 0 {
			require.NoError(t, json.Unmarshal(result.Private, &private))
		}

		assert.Empty(t, private["version"], "a different endpoint cannot supply a mutation version")
	}
}

func assertMutationTarget(t *testing.T, resourceSchema schema.Schema, result *tfprotov6.ApplyResourceChangeResponse, expectedIdentity map[string]string, expectedID string) map[string]tftypes.Value {
	t.Helper()
	require.NotNil(t, result.NewState)
	raw, err := result.NewState.Unmarshal(resourceSchema.Type().TerraformType(t.Context()))
	require.NoError(t, err)

	var state map[string]tftypes.Value
	require.NoError(t, raw.As(&state))
	assert.Equal(t, tftypes.NewValue(tftypes.String, expectedID), state["id"])

	for name, expected := range expectedIdentity {
		assert.Equal(t, tftypes.NewValue(tftypes.String, expected), state[name], "state %s", name)
	}

	assertProtocolIdentity(t, result.NewIdentity, expectedIdentity)

	return state
}

func assertProtocolIdentity(t *testing.T, actual *tfprotov6.ResourceIdentityData, expected map[string]string) {
	t.Helper()
	require.NotNil(t, actual)
	require.NotNil(t, actual.IdentityData)

	attributes := make(map[string]tftypes.Type, len(expected))
	values := make(map[string]tftypes.Value, len(expected))

	for name, value := range expected {
		attributes[name] = tftypes.String
		values[name] = tftypes.NewValue(tftypes.String, value)
	}

	identityType := tftypes.Object{AttributeTypes: attributes}
	got, err := actual.IdentityData.Unmarshal(identityType)
	require.NoError(t, err)

	want := tftypes.NewValue(identityType, values)
	assert.True(t, want.Equal(got), "structured identity: want %s, got %s", want, got)
}

func mutationEndpointDynamicValue(t *testing.T, resourceSchema schema.Schema, values map[string]any) tfprotov6.DynamicValue {
	t.Helper()
	raw, err := tftypes.ValueFromJSONWithOpts([]byte(testJSON(values)), resourceSchema.Type().TerraformType(t.Context()), tftypes.ValueFromJSONOpts{})
	require.NoError(t, err)
	value, err := tfprotov6.NewDynamicValue(raw.Type(), raw)
	require.NoError(t, err)

	return value
}

func mutationEndpointBody(kind string, fields map[string]any) map[string]any {
	link := func(kind, id string) map[string]any {
		return map[string]any{"sys": map[string]any{"type": "Link", "linkType": kind, "id": id}}
	}
	body := maps.Clone(fields)
	body["sys"] = map[string]any{
		"type": kind, "id": "returned-id", "version": 73, "visibility": "private",
		"space": link("Space", "other-space"), "environment": link("Environment", "other-environment"),
		"organization": link("Organization", "other-organization"), "appDefinition": link("AppDefinition", "other-app"),
		"resourceProvider": link("ResourceProvider", "returned-provider"), "team": link("Team", "returned-team"),
		"createdBy": link("User", "user"), "updatedBy": link("User", "user"), "status": link("Status", "ready"),
	}

	return body
}

func mutationEndpointCases(t *testing.T) []mutationEndpointCase {
	t.Helper()
	ctx := t.Context()
	jwkData := testAccAppKeyJWKFromDER([]byte{1, 2, 3})
	jwk := map[string]any{"alg": "RS256", "kty": "RSA", "use": "sig", "kid": jwkData.kid, "x5c": []string{jwkData.x5c}, "x5t": jwkData.x5t}
	// This case checks parent identity; the supplied key fingerprint is unchanged.
	appKeyBody := mutationEndpointBody("AppKey", map[string]any{"jwk": jwk})
	appKeySys, ok := appKeyBody["sys"].(map[string]any)
	require.True(t, ok)

	appKeySys["id"] = jwkData.kid

	return []mutationEndpointCase{
		{
			name:              "app_definition",
			schema:            AppDefinitionResourceSchema(ctx),
			plan:              map[string]any{"organization_id": "org", "app_definition_id": "app", "name": "Planned", "locations": []any{}},
			body:              mutationEndpointBody("AppDefinition", map[string]any{"name": "Returned", "locations": []any{}}),
			createMethod:      "POST",
			createPath:        "/organizations/org/app_definitions",
			updatePath:        "/organizations/org/app_definitions/app",
			createIdentity:    map[string]string{"organization_id": "org", "app_definition_id": "returned-id"},
			createDiagnostics: []string{"organization_id"},
			updateIdentity:    map[string]string{"organization_id": "org", "app_definition_id": "app"},
			updateDiagnostics: []string{"organization_id", "app_definition_id"},
			createID:          "org/returned-id",
			updateID:          "org/app",
			returned:          map[string]any{"name": "Returned"},
		},
		{
			name:              "app_installation",
			schema:            AppInstallationResourceSchema(ctx),
			plan:              map[string]any{"space_id": "space", "environment_id": "environment", "app_definition_id": "app", "parameters": map[string]string{"value": `"planned"`}},
			body:              mutationEndpointBody("AppInstallation", map[string]any{"parameters": map[string]string{"value": "returned"}}),
			createMethod:      "PUT",
			createPath:        "/spaces/space/environments/environment/app_installations/app",
			updatePath:        "/spaces/space/environments/environment/app_installations/app",
			createIdentity:    map[string]string{"space_id": "space", "environment_id": "environment", "app_definition_id": "app"},
			createDiagnostics: []string{"space_id", "environment_id", "app_definition_id"},
			updateIdentity:    map[string]string{"space_id": "space", "environment_id": "environment", "app_definition_id": "app"},
			updateDiagnostics: []string{"space_id", "environment_id", "app_definition_id"},
			createID:          "space/environment/app",
			updateID:          "space/environment/app",
			returned:          map[string]any{"parameters": map[string]string{"value": `"returned"`}},
		},
		{
			name:              "app_key",
			schema:            AppKeyResourceSchema(ctx),
			plan:              map[string]any{"organization_id": "org", "app_definition_id": "app", "jwk": jwk},
			body:              appKeyBody,
			createMethod:      "POST",
			createPath:        "/organizations/org/app_definitions/app/keys",
			createIdentity:    map[string]string{"organization_id": "org", "app_definition_id": "app", "key_kid": jwkData.kid},
			createDiagnostics: []string{"organization_id", "app_definition_id"},
			createID:          "org/app/" + jwkData.kid,
		},
		{
			name:              "delivery_api_key",
			schema:            DeliveryAPIKeyResourceSchema(ctx),
			plan:              map[string]any{"space_id": "space", "api_key_id": "key", "name": "Planned", "environments": []any{}},
			body:              mutationEndpointBody("ApiKey", map[string]any{"name": "Returned", "description": "", "accessToken": "returned-token", "environments": []any{}, "preview_api_key": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "PreviewApiKey", "id": "preview"}}}),
			createMethod:      "POST",
			createPath:        "/spaces/space/api_keys",
			updatePath:        "/spaces/space/api_keys/key",
			createIdentity:    map[string]string{"space_id": "space", "api_key_id": "returned-id"},
			createDiagnostics: []string{"space_id"},
			updateIdentity:    map[string]string{"space_id": "space", "api_key_id": "key"},
			updateDiagnostics: []string{"space_id", "api_key_id"},
			createID:          "space/returned-id",
			updateID:          "space/key",
			returned:          map[string]any{"name": "Returned", "access_token": "returned-token"},
			versioned:         true,
		},
		{
			name:              "environment",
			schema:            EnvironmentResourceSchema(ctx),
			plan:              map[string]any{"space_id": "space", "environment_id": "environment", "name": "Planned"},
			body:              mutationEndpointBody("Environment", map[string]any{"name": "Returned"}),
			createMethod:      "PUT",
			createPath:        "/spaces/space/environments/environment",
			updatePath:        "/spaces/space/environments/environment",
			createIdentity:    map[string]string{"space_id": "space", "environment_id": "environment"},
			createDiagnostics: []string{"space_id", "environment_id"},
			updateIdentity:    map[string]string{"space_id": "space", "environment_id": "environment"},
			updateDiagnostics: []string{"space_id", "environment_id"},
			createID:          "space/environment",
			updateID:          "space/environment",
			returned:          map[string]any{"name": "Returned"},
			versioned:         true,
		},
		{
			name:              "environment_alias",
			schema:            EnvironmentAliasResourceSchema(ctx),
			plan:              map[string]any{"space_id": "space", "environment_alias_id": "alias", "target_environment_id": "target"},
			body:              mutationEndpointBody("EnvironmentAlias", map[string]any{"environment": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": "returned-target"}}}),
			createMethod:      "PUT",
			createPath:        "/spaces/space/environment_aliases/alias",
			updatePath:        "/spaces/space/environment_aliases/alias",
			createIdentity:    map[string]string{"space_id": "space", "environment_alias_id": "alias"},
			createDiagnostics: []string{"space_id", "environment_alias_id"},
			updateIdentity:    map[string]string{"space_id": "space", "environment_alias_id": "alias"},
			updateDiagnostics: []string{"space_id", "environment_alias_id"},
			createID:          "space/alias",
			updateID:          "space/alias",
			returned:          map[string]any{"target_environment_id": "returned-target"},
			versioned:         true,
		},
		{
			name:              "extension",
			schema:            ExtensionResourceSchema(ctx),
			plan:              map[string]any{"space_id": "space", "environment_id": "environment", "extension_id": "extension", "extension": map[string]any{"name": "Planned", "srcdoc": "<p>planned</p>", "field_types": []any{}, "sidebar": false}},
			body:              mutationEndpointBody("Extension", map[string]any{"extension": map[string]any{"name": "Returned", "srcdoc": "<p>returned</p>", "fieldTypes": []any{}, "sidebar": false}}),
			createMethod:      "PUT",
			createPath:        "/spaces/space/environments/environment/extensions/extension",
			updatePath:        "/spaces/space/environments/environment/extensions/extension",
			createIdentity:    map[string]string{"space_id": "space", "environment_id": "environment", "extension_id": "extension"},
			createDiagnostics: []string{"space_id", "environment_id", "extension_id"},
			updateIdentity:    map[string]string{"space_id": "space", "environment_id": "environment", "extension_id": "extension"},
			updateDiagnostics: []string{"space_id", "environment_id", "extension_id"},
			createID:          "space/environment/extension",
			updateID:          "space/environment/extension",
			versioned:         true,
		},
		{
			name:              "resource_provider",
			schema:            ResourceProviderResourceSchema(ctx),
			plan:              map[string]any{"organization_id": "org", "app_definition_id": "app", "resource_provider_id": "provider", "function_id": "planned-function"},
			body:              mutationEndpointBody("ResourceProvider", map[string]any{"type": "function", "function": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Function", "id": "returned-function"}}}),
			createMethod:      "PUT",
			createPath:        "/organizations/org/app_definitions/app/resource_provider",
			updatePath:        "/organizations/org/app_definitions/app/resource_provider",
			createIdentity:    map[string]string{"organization_id": "org", "app_definition_id": "app"},
			createDiagnostics: []string{"organization_id", "app_definition_id"},
			updateIdentity:    map[string]string{"organization_id": "org", "app_definition_id": "app"},
			updateDiagnostics: []string{"organization_id", "app_definition_id"},
			createID:          "org/app",
			updateID:          "org/app",
			returned:          map[string]any{"resource_provider_id": "returned-id", "function_id": "returned-function"},
		},
		{
			name:              "resource_type",
			schema:            ResourceTypeResourceSchema(ctx),
			plan:              map[string]any{"organization_id": "org", "app_definition_id": "app", "resource_type_id": "provider:type", "resource_provider_id": "provider", "name": "Planned", "default_field_mapping": map[string]any{"title": "title"}},
			body:              mutationEndpointBody("ResourceType", map[string]any{"name": "Returned", "defaultFieldMapping": map[string]any{"title": "returned-title"}}),
			createMethod:      "PUT",
			createPath:        "/organizations/org/app_definitions/app/resource_provider/resource_types/provider:type",
			updatePath:        "/organizations/org/app_definitions/app/resource_provider/resource_types/provider:type",
			createIdentity:    map[string]string{"organization_id": "org", "app_definition_id": "app", "resource_type_id": "provider:type"},
			createDiagnostics: []string{"organization_id", "app_definition_id", "resource_type_id"},
			updateIdentity:    map[string]string{"organization_id": "org", "app_definition_id": "app", "resource_type_id": "provider:type"},
			updateDiagnostics: []string{"organization_id", "app_definition_id", "resource_type_id"},
			createID:          "org/app/provider:type",
			updateID:          "org/app/provider:type",
			returned:          map[string]any{"name": "Returned", "resource_provider_id": "returned-provider"},
		},
		{
			name:              "space_enablements",
			schema:            SpaceEnablementsResourceSchema(ctx),
			plan:              map[string]any{"space_id": "space", "cross_space_links": false, "space_templates": false},
			body:              mutationEndpointBody("SpaceEnablement", map[string]any{"crossSpaceLinks": map[string]any{"enabled": true}, "spaceTemplates": map[string]any{"enabled": true}}),
			createMethod:      "PUT",
			createPath:        "/spaces/space/enablements",
			updatePath:        "/spaces/space/enablements",
			createIdentity:    map[string]string{"space_id": "space"},
			createDiagnostics: []string{"space_id"},
			updateIdentity:    map[string]string{"space_id": "space"},
			updateDiagnostics: []string{"space_id"},
			createID:          "space",
			updateID:          "space",
			returned:          map[string]any{"cross_space_links": true},
			versioned:         true,
		},
		{
			name:              "tag",
			schema:            TagResourceSchema(ctx),
			plan:              map[string]any{"space_id": "space", "environment_id": "environment", "tag_id": "tag", "name": "Planned", "visibility": "private"},
			body:              mutationEndpointBody("Tag", map[string]any{"name": "Returned"}),
			createMethod:      "PUT",
			createPath:        "/spaces/space/environments/environment/tags/tag",
			updatePath:        "/spaces/space/environments/environment/tags/tag",
			createIdentity:    map[string]string{"space_id": "space", "environment_id": "environment", "tag_id": "tag"},
			createDiagnostics: []string{"space_id", "environment_id", "tag_id"},
			updateIdentity:    map[string]string{"space_id": "space", "environment_id": "environment", "tag_id": "tag"},
			updateDiagnostics: []string{"space_id", "environment_id", "tag_id"},
			createID:          "space/environment/tag",
			updateID:          "space/environment/tag",
			returned:          map[string]any{"name": "Returned"},
			versioned:         true,
		},
		{
			name:              "team",
			schema:            TeamResourceSchema(ctx),
			plan:              map[string]any{"organization_id": "org", "team_id": "team", "name": "Planned"},
			body:              mutationEndpointBody("Team", map[string]any{"name": "Returned", "description": ""}),
			createMethod:      "POST",
			createPath:        "/organizations/org/teams",
			updatePath:        "/organizations/org/teams/team",
			createIdentity:    map[string]string{"organization_id": "org", "team_id": "returned-id"},
			createDiagnostics: []string{"organization_id"},
			updateIdentity:    map[string]string{"organization_id": "org", "team_id": "team"},
			updateDiagnostics: []string{"organization_id", "team_id"},
			createID:          "org/returned-id",
			updateID:          "org/team",
			returned:          map[string]any{"name": "Returned"},
			versioned:         true,
		},
		{
			name:              "team_space_membership",
			schema:            TeamSpaceMembershipResourceSchema(ctx),
			prior:             map[string]any{"admin": true},
			plan:              map[string]any{"space_id": "space", "team_space_membership_id": "membership", "team_id": "team", "admin": false, "roles": []any{}},
			body:              mutationEndpointBody("TeamSpaceMembership", map[string]any{"admin": true, "roles": []any{}}),
			createMethod:      "POST",
			createPath:        "/spaces/space/team_space_memberships",
			updatePath:        "/spaces/space/team_space_memberships/membership",
			createIdentity:    map[string]string{"space_id": "space", "team_space_membership_id": "returned-id"},
			createDiagnostics: []string{"space_id"},
			updateIdentity:    map[string]string{"space_id": "space", "team_space_membership_id": "membership"},
			updateDiagnostics: []string{"space_id", "team_space_membership_id"},
			createID:          "space/returned-id",
			updateID:          "space/membership",
			returned:          map[string]any{"team_id": "returned-team", "admin": true},
		},
	}
}

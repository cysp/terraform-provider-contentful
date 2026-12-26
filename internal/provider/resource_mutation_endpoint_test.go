package provider_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mutationEndpointCase struct {
	name                      string
	schema                    schema.Schema
	plan                      map[string]any
	prior                     map[string]any
	body                      map[string]any
	postPath, putPath         string
	createVersion             string
	postIdentity, putIdentity map[string]string
	postDiagnostics           []string
	postID, putID             string
	returned                  map[string]any
	versioned                 bool
	sysID                     string
}

func TestExtensionUpdateCheckpointsReturnedVersion(t *testing.T) {
	t.Parallel()

	schema := ExtensionResourceSchema(t.Context())
	model := extensionPlanTestModel(types.StringNull(), types.StringValue("<p>source</p>"))
	model.ID = types.StringValue("space/environment/extension")
	prior := resourceModelDynamicValue(t, schema, model)
	model.Extension.Name = types.StringValue("Updated")
	planned := resourceModelDynamicValue(t, schema, model)

	identity := map[string]string{"space_id": "space", "environment_id": "environment", "extension_id": "extension"}
	body := endpointBody("Extension", map[string]any{
		"extension": map[string]any{"name": "Updated", "srcdoc": "<p>source</p>", "fieldTypes": []any{}, "sidebar": false},
	})
	api := &protocolResponses{bodies: []map[string]any{endpointResponse(t, body, identity, "extension_id", "")}}
	server := configuredProtocolServer(t, api)
	result, err := server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: "contentful_extension", PriorState: &prior, PlannedState: &planned, Config: &planned, PlannedPrivate: privateVersionBytes(t, 31),
	})
	require.NoError(t, err)
	api.requireRequest(t, http.MethodPut, "/spaces/space/environments/environment/extensions/extension", "31")
	require.Empty(t, result.Diagnostics)
	assertMutationTarget(t, schema, result, identity, "space/environment/extension")

	var private map[string][]byte
	require.NoError(t, json.Unmarshal(result.Private, &private))
	require.Equal(t, []byte("73"), private["version"])
}

func TestResourceMutationsRetainAddressedEndpointAndReturnedValues(t *testing.T) {
	t.Parallel()

	for _, test := range mutationEndpointCases(t) {
		t.Run(test.name+"/create", func(t *testing.T) {
			t.Parallel()

			test.checkMutation(t, false, "")
		})

		if test.putPath == "" {
			continue
		}

		t.Run(test.name+"/update", func(t *testing.T) {
			t.Parallel()

			test.checkMutation(t, true, "")
		})

		if test.versioned && len(test.putIdentity) > 1 {
			for attribute := range test.putIdentity {
				t.Run(test.name+"/update/"+attribute, func(t *testing.T) {
					t.Parallel()

					test.checkMutation(t, true, attribute)
				})
			}
		}
	}
}

func (test mutationEndpointCase) checkMutation(t *testing.T, update bool, mismatch string) {
	t.Helper()

	// PUT addresses the same object on Create and Update. POST can
	// allocate a new ID, so its path and expected identity are separate.
	method, endpoint := http.MethodPut, test.putPath
	expectedIdentity, expectedID := test.putIdentity, test.putID
	expectedDiagnostics := slices.Collect(maps.Keys(expectedIdentity))
	version := test.createVersion
	body := test.body

	if !update && test.postPath != "" {
		method, endpoint = http.MethodPost, test.postPath
		expectedIdentity, expectedID = test.postIdentity, test.postID
		expectedDiagnostics = test.postDiagnostics
	}

	if update && test.versioned {
		version = "31"
	}

	if mismatch != "" {
		body = endpointResponse(t, body, expectedIdentity, test.sysID, mismatch)
		expectedDiagnostics = []string{mismatch}
	}

	api := &protocolResponses{bodies: []map[string]any{body}}
	providerServer := configuredProtocolServer(t, api)
	values := maps.Clone(test.plan)
	values["id"] = expectedID

	if mismatch != "" {
		// Isolate the ID by planning the same settings that the fixture
		// returns. The combined case separately checks returned drift.
		maps.Copy(values, test.returned)
	}

	planned := mutationEndpointDynamicValue(t, test.schema, values)
	prior := nullResourceDynamicValue(t, test.schema)

	if update {
		previous := maps.Clone(values)

		if _, exists := values["name"]; exists {
			previous["name"] = "Prior"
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
	api.requireRequest(t, method, endpoint, version)

	assertMutationEndpoint(t, test, result, expectedIdentity, expectedID, expectedDiagnostics)

	if update && test.versioned {
		// Reverting to the prior settings forces a write after an isolated
		// mismatch. For combined drift, reapplying the plan does that.
		retry := planned
		if mismatch != "" {
			retry = prior
		}

		requireRevokedMutationVersion(t, providerServer, "contentful_"+test.name, result, retry)
		api.requireNoRequests(t)
	} else if test.versioned {
		var private map[string][]byte
		if len(result.Private) != 0 {
			require.NoError(t, json.Unmarshal(result.Private, &private))
		}

		assert.Empty(t, private["version"], "a different endpoint cannot supply a mutation version")
	}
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

func mutationEndpointCases(t *testing.T) []mutationEndpointCase {
	t.Helper()
	ctx := t.Context()
	jwkData := testAccAppKeyJWKFromDER([]byte{1, 2, 3})
	jwk := map[string]any{"alg": "RS256", "kty": "RSA", "use": "sig", "kid": jwkData.kid, "x5c": []string{jwkData.x5c}, "x5t": jwkData.x5t}
	// This case checks parent identity; the supplied key fingerprint is unchanged.
	appKeyBody := endpointBody("AppKey", map[string]any{"jwk": jwk})
	appKeySys, ok := appKeyBody["sys"].(map[string]any)
	require.True(t, ok)

	appKeySys["id"] = jwkData.kid

	return []mutationEndpointCase{
		{
			name:            "app_definition",
			schema:          AppDefinitionResourceSchema(ctx),
			plan:            map[string]any{"organization_id": "org", "app_definition_id": "app", "name": "Planned", "locations": []any{}},
			body:            endpointBody("AppDefinition", map[string]any{"name": "Returned", "locations": []any{}}),
			postPath:        "/organizations/org/app_definitions",
			putPath:         "/organizations/org/app_definitions/app",
			postIdentity:    map[string]string{"organization_id": "org", "app_definition_id": "returned-id"},
			postDiagnostics: []string{"organization_id"},
			putIdentity:     map[string]string{"organization_id": "org", "app_definition_id": "app"},
			postID:          "org/returned-id",
			putID:           "org/app",
			returned:        map[string]any{"name": "Returned"},
		},
		{
			name:        "app_installation",
			schema:      AppInstallationResourceSchema(ctx),
			plan:        map[string]any{"space_id": "space", "environment_id": "environment", "app_definition_id": "app", "parameters": map[string]string{"value": `"planned"`}},
			body:        endpointBody("AppInstallation", map[string]any{"parameters": map[string]string{"value": "returned"}}),
			putPath:     "/spaces/space/environments/environment/app_installations/app",
			putIdentity: map[string]string{"space_id": "space", "environment_id": "environment", "app_definition_id": "app"},
			putID:       "space/environment/app",
			returned:    map[string]any{"parameters": map[string]string{"value": `"returned"`}},
		},
		{
			name:            "app_key",
			schema:          AppKeyResourceSchema(ctx),
			plan:            map[string]any{"organization_id": "org", "app_definition_id": "app", "jwk": jwk},
			body:            appKeyBody,
			postPath:        "/organizations/org/app_definitions/app/keys",
			postIdentity:    map[string]string{"organization_id": "org", "app_definition_id": "app", "key_kid": jwkData.kid},
			postDiagnostics: []string{"organization_id", "app_definition_id"},
			postID:          "org/app/" + jwkData.kid,
		},
		{
			name:            "delivery_api_key",
			schema:          DeliveryAPIKeyResourceSchema(ctx),
			plan:            map[string]any{"space_id": "space", "api_key_id": "key", "name": "Planned", "environments": []any{}},
			body:            endpointBody("ApiKey", map[string]any{"name": "Returned", "description": "", "accessToken": "returned-token", "environments": []any{}, "preview_api_key": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "PreviewApiKey", "id": "preview"}}}),
			postPath:        "/spaces/space/api_keys",
			putPath:         "/spaces/space/api_keys/key",
			postIdentity:    map[string]string{"space_id": "space", "api_key_id": "returned-id"},
			postDiagnostics: []string{"space_id"},
			putIdentity:     map[string]string{"space_id": "space", "api_key_id": "key"},
			postID:          "space/returned-id",
			putID:           "space/key",
			returned:        map[string]any{"name": "Returned", "access_token": "returned-token"},
			sysID:           "api_key_id",
			versioned:       true,
		},
		{
			name:        "environment",
			schema:      EnvironmentResourceSchema(ctx),
			plan:        map[string]any{"space_id": "space", "environment_id": "environment", "name": "Planned"},
			body:        endpointBody("Environment", map[string]any{"name": "Returned"}),
			putPath:     "/spaces/space/environments/environment",
			putIdentity: map[string]string{"space_id": "space", "environment_id": "environment"},
			putID:       "space/environment",
			returned:    map[string]any{"name": "Returned"},
			sysID:       "environment_id",
			versioned:   true,
		},
		{
			name:        "environment_alias",
			schema:      EnvironmentAliasResourceSchema(ctx),
			prior:       map[string]any{"target_environment_id": "before"},
			plan:        map[string]any{"space_id": "space", "environment_alias_id": "alias", "target_environment_id": "target"},
			body:        endpointBody("EnvironmentAlias", map[string]any{"environment": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": "returned-target"}}}),
			putPath:     "/spaces/space/environment_aliases/alias",
			putIdentity: map[string]string{"space_id": "space", "environment_alias_id": "alias"},
			putID:       "space/alias",
			returned:    map[string]any{"target_environment_id": "returned-target"},
			sysID:       "environment_alias_id",
			versioned:   true,
		},
		{
			name:          "extension",
			schema:        ExtensionResourceSchema(ctx),
			prior:         map[string]any{"extension": map[string]any{"name": "Prior", "srcdoc": "<p>planned</p>", "field_types": []any{}, "sidebar": false}},
			plan:          map[string]any{"space_id": "space", "environment_id": "environment", "extension_id": "extension", "extension": map[string]any{"name": "Planned", "srcdoc": "<p>planned</p>", "field_types": []any{}, "sidebar": false}},
			body:          endpointBody("Extension", map[string]any{"extension": map[string]any{"name": "Returned", "srcdoc": "<p>returned</p>", "fieldTypes": []any{}, "sidebar": false}}),
			createVersion: "0",
			putPath:       "/spaces/space/environments/environment/extensions/extension",
			putIdentity:   map[string]string{"space_id": "space", "environment_id": "environment", "extension_id": "extension"},
			putID:         "space/environment/extension",
			returned:      map[string]any{"extension": map[string]any{"name": "Returned", "srcdoc": "<p>returned</p>", "field_types": []any{}, "sidebar": false}},
			sysID:         "extension_id",
			versioned:     true,
		},
		{
			name:        "resource_provider",
			schema:      ResourceProviderResourceSchema(ctx),
			plan:        map[string]any{"organization_id": "org", "app_definition_id": "app", "resource_provider_id": "provider", "function_id": "planned-function"},
			body:        endpointBody("ResourceProvider", map[string]any{"type": "function", "function": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Function", "id": "returned-function"}}}),
			putPath:     "/organizations/org/app_definitions/app/resource_provider",
			putIdentity: map[string]string{"organization_id": "org", "app_definition_id": "app"},
			putID:       "org/app",
			returned:    map[string]any{"resource_provider_id": "returned-id", "function_id": "returned-function"},
		},
		{
			name:        "resource_type",
			schema:      ResourceTypeResourceSchema(ctx),
			plan:        map[string]any{"organization_id": "org", "app_definition_id": "app", "resource_type_id": "provider:type", "resource_provider_id": "provider", "name": "Planned", "default_field_mapping": map[string]any{"title": "title"}},
			body:        endpointBody("ResourceType", map[string]any{"name": "Returned", "defaultFieldMapping": map[string]any{"title": "returned-title"}}),
			putPath:     "/organizations/org/app_definitions/app/resource_provider/resource_types/provider:type",
			putIdentity: map[string]string{"organization_id": "org", "app_definition_id": "app", "resource_type_id": "provider:type"},
			putID:       "org/app/provider:type",
			returned:    map[string]any{"name": "Returned", "resource_provider_id": "returned-provider"},
		},
		{
			name:          "space_enablements",
			schema:        SpaceEnablementsResourceSchema(ctx),
			prior:         map[string]any{"studio_experiences": true},
			plan:          map[string]any{"space_id": "space", "cross_space_links": false, "space_templates": false, "studio_experiences": false},
			body:          endpointBody("SpaceEnablement", map[string]any{"crossSpaceLinks": map[string]any{"enabled": true}, "spaceTemplates": map[string]any{"enabled": true}}),
			createVersion: "1",
			putPath:       "/spaces/space/enablements",
			putIdentity:   map[string]string{"space_id": "space"},
			putID:         "space",
			returned:      map[string]any{"cross_space_links": true, "space_templates": true},
			versioned:     true,
		},
		{
			name:        "tag",
			schema:      TagResourceSchema(ctx),
			plan:        map[string]any{"space_id": "space", "environment_id": "environment", "tag_id": "tag", "name": "Planned", "visibility": "private"},
			body:        endpointBody("Tag", map[string]any{"name": "Returned"}),
			putPath:     "/spaces/space/environments/environment/tags/tag",
			putIdentity: map[string]string{"space_id": "space", "environment_id": "environment", "tag_id": "tag"},
			putID:       "space/environment/tag",
			returned:    map[string]any{"name": "Returned"},
			sysID:       "tag_id",
			versioned:   true,
		},
		{
			name:            "team",
			schema:          TeamResourceSchema(ctx),
			plan:            map[string]any{"organization_id": "org", "team_id": "team", "name": "Planned"},
			body:            endpointBody("Team", map[string]any{"name": "Returned", "description": ""}),
			postPath:        "/organizations/org/teams",
			putPath:         "/organizations/org/teams/team",
			postIdentity:    map[string]string{"organization_id": "org", "team_id": "returned-id"},
			postDiagnostics: []string{"organization_id"},
			putIdentity:     map[string]string{"organization_id": "org", "team_id": "team"},
			postID:          "org/returned-id",
			putID:           "org/team",
			returned:        map[string]any{"name": "Returned"},
			sysID:           "team_id",
			versioned:       true,
		},
		{
			name:            "team_space_membership",
			schema:          TeamSpaceMembershipResourceSchema(ctx),
			prior:           map[string]any{"admin": true},
			plan:            map[string]any{"space_id": "space", "team_space_membership_id": "membership", "team_id": "team", "admin": false, "roles": []any{}},
			body:            endpointBody("TeamSpaceMembership", map[string]any{"admin": true, "roles": []any{}}),
			postPath:        "/spaces/space/team_space_memberships",
			putPath:         "/spaces/space/team_space_memberships/membership",
			postIdentity:    map[string]string{"space_id": "space", "team_space_membership_id": "returned-id"},
			postDiagnostics: []string{"space_id"},
			putIdentity:     map[string]string{"space_id": "space", "team_space_membership_id": "membership"},
			postID:          "space/returned-id",
			putID:           "space/membership",
			returned:        map[string]any{"team_id": "returned-team", "admin": true},
		},
	}
}

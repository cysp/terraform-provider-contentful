package provider_test

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"sync"
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionedMutationsRejectVersionFromContradictoryIdentity(t *testing.T) {
	t.Parallel()

	for _, test := range versionedMutationIdentityCases(t) {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			// The original response contradicts every endpoint ID.
			test.checkRejection(t, "")

			for _, attribute := range test.sysIDs {
				t.Run(attribute, func(t *testing.T) {
					t.Parallel()

					test.checkRejection(t, attribute)
				})
			}
		})
	}
}

// Change one response ID. Preserve the addressed identity independently of
// the returned values so a second mismatch cannot mask an ignored component.
func (test versionedMutationIdentityCase) response(t *testing.T, mismatch string) (map[string]any, map[string]string) {
	t.Helper()

	if mismatch == "" {
		return test.body, nil
	}

	body := maps.Clone(test.body)
	original, ok := body["sys"].(map[string]any)
	require.True(t, ok)

	sys := maps.Clone(original)
	body["sys"] = sys
	identity := make(map[string]string, len(test.sysIDs))
	linkTypes := map[string]string{"space": "Space", "organization": "Organization", "environment": "Environment", "contentType": "ContentType"}

	for key, attribute := range test.sysIDs {
		value, ok := test.prior[attribute].(string)
		require.True(t, ok)

		identity[attribute] = value
		if attribute == mismatch {
			value = "other-id"
		}

		if key == "id" {
			sys[key] = value
		} else {
			sys[key] = map[string]any{"sys": map[string]any{"type": "Link", "linkType": linkTypes[key], "id": value}}
		}
	}

	return body, identity
}

func (test versionedMutationIdentityCase) checkRejection(t *testing.T, mismatch string) {
	t.Helper()

	body, identity := test.response(t, mismatch)
	api := &mutationResponses{bodies: []map[string]any{body}}
	protocol := configuredProtocolServer(t, api)
	prior := mutationEndpointDynamicValue(t, test.schema, test.prior)
	planned := maps.Clone(test.prior)
	maps.Copy(planned, test.changes)
	plan := mutationEndpointDynamicValue(t, test.schema, planned)
	response, err := protocol.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{TypeName: test.typeName, PriorState: &prior, PlannedState: &plan, Config: &plan, PlannedPrivate: privateVersionBytes(t, 31)})
	require.NoError(t, err)
	api.requireRequest(t, test.method, test.endpoint, "31")
	require.NotEmpty(t, response.Diagnostics)

	if mismatch != "" {
		require.Len(t, response.Diagnostics, 1, "%v", response.Diagnostics)
		assert.Equal(t, tfprotov6.DiagnosticSeverityError, response.Diagnostics[0].Severity)
		assert.Equal(t, tftypes.NewAttributePath().WithAttributeName(mismatch), response.Diagnostics[0].Attribute)

		id, ok := test.prior["id"].(string)
		require.True(t, ok)
		assertMutationTarget(t, test.schema, response, identity, id)
	}

	retryPlan := plan

	if len(test.sysIDs) > 0 {
		// The response already contains the planned settings. Undo the change
		// to require a write even for resources that skip empty patches.
		retryPlan = prior
	}

	requireRevokedMutationVersion(t, protocol, test.typeName, response, retryPlan)
	api.requireNoRequests(t)
}

func TestEnvironmentAliasTargetMismatchPreservesVersion(t *testing.T) {
	t.Parallel()

	const (
		endpoint = "/spaces/space/environment_aliases/alias"
		typeName = "contentful_environment_alias"
	)

	resourceSchema := EnvironmentAliasResourceSchema(t.Context())
	identity := map[string]string{"space_id": "space", "environment_alias_id": "alias"}
	attributes := func(target string) tfprotov6.DynamicValue {
		return mutationEndpointDynamicValue(t, resourceSchema, map[string]any{
			"id": "space/alias", "space_id": "space", "environment_alias_id": "alias", "target_environment_id": target,
		})
	}
	response := func(target string, version int) map[string]any {
		return map[string]any{
			"sys": map[string]any{
				"type": "EnvironmentAlias", "id": "alias", "version": version,
				"space": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": "space"}},
			},
			"environment": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": target}},
		}
	}
	api := &mutationResponses{bodies: []map[string]any{response("returned-target", 73), response("next-target", 91)}}
	protocol := configuredProtocolServer(t, api)
	prior := attributes("original-target")
	req := &tfprotov6.ApplyResourceChangeRequest{TypeName: typeName, PriorState: &prior, PlannedPrivate: privateVersionBytes(t, 31)}

	// A different target still belongs to this alias. The next PUT must use
	// the returned version without an intervening refresh.
	for _, step := range []struct{ target, version, returned string }{
		{"planned-target", "31", "returned-target"},
		{"next-target", "73", "next-target"},
	} {
		plan := attributes(step.target)
		req.PlannedState, req.Config = &plan, &plan
		result, err := protocol.ApplyResourceChange(t.Context(), req)
		require.NoError(t, err)
		require.Empty(t, result.Diagnostics)

		body := api.requireRequest(t, http.MethodPut, endpoint, step.version)
		assert.JSONEq(t, testJSON(map[string]any{
			"environment": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": step.target}},
		}), string(body))

		state := assertMutationTarget(t, resourceSchema, result, identity, "space/alias")
		assert.Equal(t, tftypes.NewValue(tftypes.String, step.returned), state["target_environment_id"])

		req.PriorState, req.PlannedIdentity, req.PlannedPrivate = result.NewState, result.NewIdentity, result.Private
	}
}

// Retry directly from the returned state, without a refresh. Neither the
// stale version nor the unrelated response may authorize another write.
func requireRevokedMutationVersion(t *testing.T, protocol tfprotov6.ProviderServer, typeName string, response *tfprotov6.ApplyResourceChangeResponse, plan tfprotov6.DynamicValue) {
	t.Helper()

	var saved map[string][]byte
	if len(response.Private) > 0 {
		require.NoError(t, json.Unmarshal(response.Private, &saved))
	}

	assert.Empty(t, saved["version"])
	assert.Empty(t, saved["pending_publication_version"])
	assert.Empty(t, saved["pending_activation_version"])
	require.NotNil(t, response.NewState)
	require.NotNil(t, response.NewIdentity)
	retry, err := protocol.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: typeName, PriorState: response.NewState, PlannedIdentity: response.NewIdentity,
		PlannedState: &plan, Config: &plan, PlannedPrivate: response.Private,
	})
	require.NoError(t, err)
	require.Len(t, retry.Diagnostics, 1, "%v", retry.Diagnostics)
	assert.Equal(t, tfprotov6.DiagnosticSeverityError, retry.Diagnostics[0].Severity)
	assert.Equal(t, "Private version is unavailable", retry.Diagnostics[0].Summary)
}

type versionedMutationIdentityCase struct {
	name, typeName, method, endpoint string
	schema                           schema.Schema
	prior, changes, body             map[string]any
	// sysIDs maps the response sys.id or sys link to the Terraform attribute.
	// Entry, Content Type and Live Preview Variables isolate IDs separately.
	sysIDs map[string]string
}

func versionedMutationIdentityCases(t *testing.T) []versionedMutationIdentityCase {
	t.Helper()
	ctx := t.Context()

	return []versionedMutationIdentityCase{
		{
			name: "live preview variables update", typeName: "contentful_live_preview_variables", method: http.MethodPut,
			endpoint: "/spaces/space/environments/environment/live_preview/variables", schema: LivePreviewVariablesResourceSchema(ctx),
			prior:   map[string]any{"id": "space/environment", "space_id": "space", "environment_id": "environment", "variables": testJSON(map[string]any{})},
			changes: map[string]any{"variables": testJSON(map[string]any{"updated": "value"})},
			body:    readEndpointBody("LivePreviewVariables", map[string]any{"variables": map[string]any{"returned": "value"}}),
		},
		{
			name: "content type update", typeName: "contentful_content_type", method: http.MethodPut,
			endpoint: "/spaces/space/environments/environment/content_types/content-type", schema: ContentTypeResourceSchema(ctx),
			prior:   map[string]any{"id": "space/environment/content-type", "space_id": "space", "environment_id": "environment", "content_type_id": "content-type", "name": "Prior", "description": "A test content type", "display_field": "title", "fields": []any{map[string]any{"id": "title", "name": "Title", "type": "Symbol", "required": true, "localized": false, "disabled": false, "omitted": false, "validations": []any{}}}, "published_version": 1},
			changes: map[string]any{"name": "Planned"},
			body:    readEndpointBody("ContentType", map[string]any{"name": "Returned", "displayField": nil, "fields": []any{}}),
		},
		{
			name: "entry update", typeName: "contentful_entry", method: http.MethodPut,
			endpoint: "/spaces/space/environments/environment/entries/entry", schema: EntryResourceSchema(ctx),
			prior:   map[string]any{"id": "space/environment/entry", "space_id": "space", "environment_id": "environment", "entry_id": "entry", "content_type_id": "content-type", "fields": map[string]any{}, "metadata": map[string]any{"concepts": []any{}, "tags": []any{}}},
			changes: map[string]any{"fields": map[string]any{"managed": testJSON(map[string]any{"en-US": "changed"})}},
			body:    readEndpointBody("Entry", map[string]any{"fields": map[string]any{}}),
		},
		{
			name: "preview environment update", typeName: "contentful_preview_environment", method: http.MethodPut,
			endpoint: "/spaces/space/preview_environments/preview", schema: PreviewEnvironmentResourceSchema(ctx),
			prior:   map[string]any{"id": "space/preview", "space_id": "space", "preview_environment_id": "preview", "name": "Prior", "description": "", "content_type_configurations": map[string]any{"page": map[string]any{"url": "https://preview.invalid/page"}}},
			changes: map[string]any{"name": "Planned"},
			body:    readEndpointBody("PreviewEnvironment", map[string]any{"name": "Planned", "description": "", "configurations": []any{map[string]any{"url": "https://preview.invalid/page", "entityType": "ContentType", "entityId": "page", "enabled": true, "example": false}}}),
			sysIDs:  map[string]string{"space": "space_id", "id": "preview_environment_id"},
		},
		{
			name: "delivery API key update", typeName: "contentful_delivery_api_key", method: http.MethodPut,
			endpoint: "/spaces/space/api_keys/key", schema: DeliveryAPIKeyResourceSchema(ctx),
			prior:   map[string]any{"id": "space/key", "space_id": "space", "api_key_id": "key", "name": "Key", "environments": []any{}, "access_token": "redacted", "preview_api_key_id": "preview"},
			changes: map[string]any{"name": "Planned"},
			body:    readEndpointBody("ApiKey", map[string]any{"name": "Planned", "description": "", "accessToken": "redacted", "environments": []any{}, "preview_api_key": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "PreviewApiKey", "id": "preview"}}}),
			sysIDs:  map[string]string{"space": "space_id", "id": "api_key_id"},
		},
		{
			name: "extension update", typeName: "contentful_extension", method: http.MethodPut,
			endpoint: "/spaces/space/environments/environment/extensions/extension", schema: ExtensionResourceSchema(ctx),
			prior:   map[string]any{"id": "space/environment/extension", "space_id": "space", "environment_id": "environment", "extension_id": "extension", "extension": map[string]any{"name": "Prior", "srcdoc": "<p>planned</p>", "field_types": []any{}, "sidebar": false}},
			changes: map[string]any{"extension": map[string]any{"name": "Planned", "srcdoc": "<p>planned</p>", "field_types": []any{}, "sidebar": false}},
			body:    readEndpointBody("Extension", map[string]any{"extension": map[string]any{"name": "Planned", "srcdoc": "<p>planned</p>", "fieldTypes": []any{}, "sidebar": false}}),
			sysIDs:  map[string]string{"space": "space_id", "environment": "environment_id", "id": "extension_id"},
		},
		{
			name: "space enablements update", typeName: "contentful_space_enablements", method: http.MethodPut,
			endpoint: "/spaces/space/enablements", schema: SpaceEnablementsResourceSchema(ctx),
			prior: map[string]any{"id": "space", "space_id": "space", "cross_space_links": false, "space_templates": false, "studio_experiences": false, "suggest_concepts": false},
			body:  readEndpointBody("SpaceEnablement", map[string]any{"crossSpaceLinks": map[string]any{"enabled": true}, "spaceTemplates": map[string]any{"enabled": true}}),
		},
		{
			name: "team update", typeName: "contentful_team", method: http.MethodPut,
			endpoint: "/organizations/organization/teams/team", schema: TeamResourceSchema(ctx),
			prior:   map[string]any{"id": "organization/team", "organization_id": "organization", "team_id": "team", "name": "Team"},
			changes: map[string]any{"name": "Planned"},
			body:    readEndpointBody("Team", map[string]any{"name": "Planned", "description": ""}),
			sysIDs:  map[string]string{"organization": "organization_id", "id": "team_id"},
		},
		{
			name: "environment update", typeName: "contentful_environment", method: http.MethodPut,
			endpoint: "/spaces/space/environments/environment", schema: EnvironmentResourceSchema(ctx),
			prior:   map[string]any{"id": "space/environment", "space_id": "space", "environment_id": "environment", "name": "Environment", "status": "ready"},
			changes: map[string]any{"name": "Planned"},
			body:    readEndpointBody("Environment", map[string]any{"name": "Planned"}),
			sysIDs:  map[string]string{"space": "space_id", "id": "environment_id"},
		},
		{
			name: "environment alias update", typeName: "contentful_environment_alias", method: http.MethodPut,
			endpoint: "/spaces/space/environment_aliases/alias", schema: EnvironmentAliasResourceSchema(ctx),
			prior:   map[string]any{"id": "space/alias", "space_id": "space", "environment_alias_id": "alias", "target_environment_id": "environment"},
			changes: map[string]any{"target_environment_id": "planned-target"},
			body:    readEndpointBody("EnvironmentAlias", map[string]any{"environment": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": "planned-target"}}}),
			sysIDs:  map[string]string{"space": "space_id", "id": "environment_alias_id"},
		},
		{
			name: "editor interface update", typeName: "contentful_editor_interface", method: http.MethodPut,
			endpoint: "/spaces/space/environments/environment/content_types/content-type/editor_interface", schema: EditorInterfaceResourceSchema(ctx),
			prior:   map[string]any{"id": "space/environment/content-type", "space_id": "space", "environment_id": "environment", "content_type_id": "content-type"},
			changes: map[string]any{"controls": []any{}},
			body:    readEndpointBody("EditorInterface", map[string]any{"controls": []any{}}),
			sysIDs:  map[string]string{"space": "space_id", "environment": "environment_id", "contentType": "content_type_id"},
		},
		{
			name: "locale update", typeName: "contentful_locale", method: http.MethodPut,
			endpoint: "/spaces/space/environments/environment/locales/locale", schema: LocaleResourceSchema(ctx),
			prior:   map[string]any{"id": "space/environment/locale", "space_id": "space", "environment_id": "environment", "locale_id": "locale", "name": "English (Australia)", "code": "en-AU", "content_delivery_api": true, "content_management_api": true, "optional": false, "default": false},
			changes: map[string]any{"name": "Planned"},
			body:    readEndpointBody("Locale", map[string]any{"name": "Planned", "code": "en-AU", "fallbackCode": nil, "default": false, "contentDeliveryApi": true, "contentManagementApi": true, "optional": false}),
			sysIDs:  map[string]string{"space": "space_id", "environment": "environment_id", "id": "locale_id"},
		},
		{
			name: "tag update", typeName: "contentful_tag", method: http.MethodPut,
			endpoint: "/spaces/space/environments/environment/tags/tag", schema: TagResourceSchema(ctx),
			prior:   map[string]any{"id": "space/environment/tag", "space_id": "space", "environment_id": "environment", "tag_id": "tag", "name": "Tag", "visibility": "private"},
			changes: map[string]any{"name": "Planned"},
			body:    readEndpointBody("Tag", map[string]any{"name": "Planned"}),
			sysIDs:  map[string]string{"space": "space_id", "environment": "environment_id", "id": "tag_id"},
		},
		{
			name: "taxonomy concept update", typeName: "contentful_taxonomy_concept", method: http.MethodPatch,
			endpoint: "/organizations/organization-id/taxonomy/concepts/concept", schema: TaxonomyConceptResourceSchema(ctx),
			prior:   map[string]any{"id": "organization-id/concept", "organization_id": "organization-id", "concept_id": "concept", "pref_label": map[string]any{"en-US": "Prior"}},
			changes: map[string]any{"pref_label": map[string]any{"en-US": "Planned"}},
			body:    readEndpointBody("TaxonomyConcept", map[string]any{"prefLabel": map[string]any{"en-US": "Planned"}, "conceptSchemes": []any{}}),
			sysIDs:  map[string]string{"organization": "organization_id", "id": "concept_id"},
		},
		{
			name: "taxonomy concept scheme update", typeName: "contentful_taxonomy_concept_scheme", method: http.MethodPatch,
			endpoint: "/organizations/organization-id/taxonomy/concept-schemes/scheme", schema: TaxonomyConceptSchemeResourceSchema(ctx),
			prior:   map[string]any{"id": "organization-id/scheme", "organization_id": "organization-id", "concept_scheme_id": "scheme", "pref_label": map[string]any{"en-US": "Prior"}},
			changes: map[string]any{"pref_label": map[string]any{"en-US": "Planned"}},
			body:    readEndpointBody("TaxonomyConceptScheme", map[string]any{"prefLabel": map[string]any{"en-US": "Planned"}, "topConcepts": []any{}, "concepts": []any{}, "totalConcepts": 0}),
			sysIDs:  map[string]string{"organization": "organization_id", "id": "concept_scheme_id"},
		},
	}
}

type pendingLifecycleCase struct {
	pendingKey, idAttribute, resourceID, summary string
}

func TestPendingLifecycleMutationsRevokeAuthorityOnIdentityContradiction(t *testing.T) {
	t.Parallel()

	cases := map[string]pendingLifecycleCase{
		"contentful_entry": {
			pendingKey: "pending_publication_version", idAttribute: "entry_id",
			resourceID: "entry", summary: "Unexpected entry identity",
		},
		"contentful_content_type": {
			pendingKey: "pending_activation_version", idAttribute: "content_type_id",
			resourceID: "content-type", summary: "Unexpected Contentful content type response",
		},
	}

	for _, fixture := range versionedMutationIdentityCases(t) {
		test, ok := cases[fixture.typeName]
		if !ok {
			continue
		}

		for _, mismatch := range []string{"space_id", "environment_id", test.idAttribute} {
			for _, stage := range []struct {
				name    string
				publish bool
			}{
				{name: "draft"},
				{name: "publication", publish: true},
			} {
				t.Run(fixture.typeName+"/"+stage.name+"/"+mismatch, func(t *testing.T) {
					t.Parallel()

					test.checkMismatch(t, fixture, stage.publish, mismatch)
				})
			}
		}
	}
}

func (test pendingLifecycleCase) checkMismatch(t *testing.T, fixture versionedMutationIdentityCase, publish bool, mismatch string) {
	t.Helper()

	plannedModel := maps.Clone(fixture.prior)
	maps.Copy(plannedModel, fixture.changes)
	retryModel := fixture.prior
	endpoint := fixture.endpoint

	if publish {
		// An unchanged Plan consumes the existing marker without a draft PUT.
		plannedModel, retryModel = fixture.prior, plannedModel
		endpoint += "/published"
	}

	api := &mutationResponses{bodies: []map[string]any{pendingLifecycleIdentityResponse(fixture.typeName, publish, mismatch)}}
	protocol := configuredProtocolServer(t, api)
	prior := mutationEndpointDynamicValue(t, fixture.schema, fixture.prior)
	plan := mutationEndpointDynamicValue(t, fixture.schema, plannedModel)
	private, err := json.Marshal(map[string][]byte{"version": []byte("31"), test.pendingKey: []byte("31")})
	require.NoError(t, err)

	response, err := protocol.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: fixture.typeName, PriorState: &prior, PlannedState: &plan, Config: &plan, PlannedPrivate: private,
	})
	require.NoError(t, err)
	api.requireRequest(t, http.MethodPut, endpoint, "31")
	require.Len(t, response.Diagnostics, 1, "only %s differs", mismatch)
	assert.Equal(t, tfprotov6.DiagnosticSeverityError, response.Diagnostics[0].Severity)
	assert.Equal(t, test.summary, response.Diagnostics[0].Summary)

	if fixture.typeName == "contentful_content_type" {
		assert.Equal(t, tftypes.NewAttributePath().WithAttributeName(mismatch), response.Diagnostics[0].Attribute)
	} else {
		assert.Nil(t, response.Diagnostics[0].Attribute)
	}

	assertMutationTarget(t, fixture.schema, response, map[string]string{
		"space_id": "space", "environment_id": "environment", test.idAttribute: test.resourceID,
	}, "space/environment/"+test.resourceID)

	// A different plan requires another write, even after publication.
	retryPlan := mutationEndpointDynamicValue(t, fixture.schema, retryModel)
	requireRevokedMutationVersion(t, protocol, fixture.typeName, response, retryPlan)
	api.requireNoRequests(t)
}

// Independently authored values match the Plan except for one ID. Both
// draft and publication tuples are valid, so unrelated errors cannot revoke authority.
func pendingLifecycleIdentityResponse(typeName string, publish bool, mismatch string) map[string]any {
	spaceID, environmentID := "space", "environment"

	switch mismatch {
	case "space_id":
		spaceID = "other-space"
	case "environment_id":
		environmentID = "other-environment"
	}

	sys := map[string]any{
		"version":     73,
		"space":       map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": spaceID}},
		"environment": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": environmentID}},
	}
	body := map[string]any{"sys": sys}

	if typeName == "contentful_entry" {
		sys["type"], sys["id"] = "Entry", "entry"
		sys["contentType"] = map[string]any{"sys": map[string]any{"type": "Link", "linkType": "ContentType", "id": "content-type"}}

		body["fields"] = map[string]any{}
		if !publish {
			body["fields"] = map[string]any{"managed": map[string]any{"en-US": "changed"}}
		}

		body["metadata"] = map[string]any{"tags": []any{}, "concepts": []any{}}
	} else {
		sys["type"], sys["id"], sys["publishedVersion"] = "ContentType", "content-type", 1

		body["name"], body["description"], body["displayField"] = "Prior", "A test content type", "title"
		if !publish {
			body["name"] = "Planned"
		}

		body["fields"] = []any{map[string]any{
			"id": "title", "name": "Title", "type": "Symbol", "required": true,
			"localized": false, "disabled": false, "omitted": false, "validations": []any{},
		}}
	}

	if mismatch == "entry_id" || mismatch == "content_type_id" {
		sys["id"] = "other-id"
	}

	if publish {
		sys["publishedVersion"] = 31
	}

	return body
}

// Each RPC must issue exactly the expected request or none. Record it even
// when the provider unexpectedly retries past the end of the responses.
type mutationResponses struct {
	mu       sync.Mutex
	bodies   []map[string]any
	requests []mutationRequest
}

type mutationRequest struct {
	method, path, version string
	body                  []byte
	readErr, writeErr     error
}

func (api *mutationResponses) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)

	api.mu.Lock()
	defer api.mu.Unlock()

	api.requests = append(api.requests, mutationRequest{
		method: r.Method, path: r.URL.RequestURI(), version: r.Header.Get("X-Contentful-Version"), body: body, readErr: err,
	})
	if len(api.bodies) == 0 {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	api.requests[len(api.requests)-1].writeErr = json.NewEncoder(w).Encode(api.bodies[0])
	api.bodies = api.bodies[1:]
}

func (api *mutationResponses) requireRequest(t *testing.T, method, endpoint, version string) []byte {
	t.Helper()
	api.mu.Lock()
	defer api.mu.Unlock()

	require.Len(t, api.requests, 1)
	request := api.requests[0]
	api.requests = nil

	require.NoError(t, request.readErr)
	require.NoError(t, request.writeErr)
	assert.Equal(t, method, request.method)
	assert.Equal(t, endpoint, request.path)
	assert.Equal(t, version, request.version)

	return request.body
}

func (api *mutationResponses) requireNoRequests(t *testing.T) {
	t.Helper()
	api.mu.Lock()
	defer api.mu.Unlock()

	require.Empty(t, api.requests)
}

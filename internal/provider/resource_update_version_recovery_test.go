package provider_test

import (
	"maps"
	"net/http"
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type updateVersionFixture struct {
	resource, kind, endpoint string
	schema                   schema.Schema
	settings, wantPUT        map[string]any
}

func TestUpdateVersionRecovery(t *testing.T) {
	t.Parallel()

	for _, fixture := range []updateVersionFixture{
		{
			resource: "role", kind: "Role", endpoint: "/spaces/space/roles/role", schema: RoleResourceSchema(t.Context()),
			wantPUT: map[string]any{
				"description": nil,
				"permissions": map[string]any{"ContentModel": []string{"read"}},
				"policies":    []any{map[string]any{"actions": []string{"read"}, "effect": "allow"}},
			},
			settings: map[string]any{
				"permissions": map[string]any{"ContentModel": []string{"read"}},
				"policies":    []any{map[string]any{"actions": []string{"read"}, "effect": "allow"}},
			},
		},
		{
			resource: "webhook", kind: "WebhookDefinition", endpoint: "/spaces/space/webhook_definitions/webhook", schema: WebhookResourceSchema(t.Context()),
			wantPUT: map[string]any{
				"url": "https://example.com/webhook", "topics": []string{"Entry.publish"}, "active": true,
				"filters": nil, "transformation": nil, "httpBasicUsername": nil, "httpBasicPassword": nil,
			},
			settings: map[string]any{"url": "https://example.com/webhook", "topics": []string{"Entry.publish"}, "active": true},
		},
	} {
		for _, mismatch := range []string{"space_id", fixture.resource + "_id", "name"} {
			t.Run(fixture.resource+"/"+mismatch, func(t *testing.T) {
				t.Parallel()
				fixture.testRecovery(t, mismatch)
			})
		}
	}
}

func (f updateVersionFixture) identity() map[string]string {
	return map[string]string{"space_id": "space", f.resource + "_id": f.resource}
}

func (f updateVersionFixture) attributes(name string) map[string]any {
	values := maps.Clone(f.settings)
	values["id"], values["space_id"], values[f.resource+"_id"] = "space/"+f.resource, "space", f.resource
	values["name"] = name

	return values
}

func (f updateVersionFixture) response(name string, version int, mismatch string) map[string]any {
	space, resourceID := "space", f.resource
	switch mismatch {
	case "space_id":
		space = "other-space"
	case f.resource + "_id":
		resourceID = "other-id"
	case "name":
		name = "Returned"
	}

	body := maps.Clone(f.settings)
	body["name"] = name
	body["sys"] = map[string]any{
		"type": f.kind, "id": resourceID, "version": version,
		"space": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": space}},
	}

	return body
}

// A name contradiction still confirms version 73. An identity contradiction
// blocks the next PUT until an explicit refresh observes version 91.
func (f updateVersionFixture) testRecovery(t *testing.T, mismatch string) {
	t.Helper()

	typeName := "contentful_" + f.resource
	confirmed := mismatch == "name"
	api := &mutationResponses{bodies: []map[string]any{f.response("Planned", 73, mismatch)}}

	if !confirmed {
		api.bodies = append(api.bodies, f.response("Unrelated", 87, mismatch), f.response("Refreshed", 91, ""))
	}

	api.bodies = append(api.bodies, f.response("Retry", 101, ""))
	protocol := configuredProtocolServer(t, api)

	previous := f.attributes("Prior")
	if f.resource == "webhook" {
		previous["version"] = 31
	}

	prior := mutationEndpointDynamicValue(t, f.schema, previous)
	plan := mutationEndpointDynamicValue(t, f.schema, f.attributes("Planned"))
	response, err := protocol.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: typeName, PriorState: &prior, PlannedState: &plan, Config: &plan, PlannedPrivate: privateVersionBytes(t, 31),
	})
	require.NoError(t, err)
	f.requireUpdate(t, api, "31", "Planned")
	f.checkRecoveryState(t, response, mismatch)

	retryPlan := mutationEndpointDynamicValue(t, f.schema, f.attributes("Retry"))
	retry := &tfprotov6.ApplyResourceChangeRequest{
		TypeName: typeName, PriorState: response.NewState, PlannedIdentity: response.NewIdentity,
		PlannedState: &retryPlan, Config: &retryPlan, PlannedPrivate: response.Private,
	}
	wantVersion := "73"

	if !confirmed {
		requireRevokedMutationVersion(t, protocol, typeName, response, retryPlan)
		api.requireNoRequests(t)

		refreshed := f.refreshTarget(t, protocol, api, response, mismatch)
		retry.PriorState, retry.PlannedIdentity, retry.PlannedPrivate = refreshed.NewState, refreshed.NewIdentity, refreshed.Private
		wantVersion = "91"
	}

	result, err := protocol.ApplyResourceChange(t.Context(), retry)
	require.NoError(t, err)
	f.requireUpdate(t, api, wantVersion, "Retry")
	require.Empty(t, result.Diagnostics)
	state := assertMutationTarget(t, f.schema, result, f.identity(), "space/"+f.resource)
	assert.Equal(t, tftypes.NewValue(tftypes.String, "Retry"), state["name"])
}

func (f updateVersionFixture) requireUpdate(t *testing.T, api *mutationResponses, version, name string) {
	t.Helper()

	body := api.requireRequest(t, http.MethodPut, f.endpoint, version)
	want := maps.Clone(f.wantPUT)
	want["name"] = name
	assert.JSONEq(t, testJSON(want), string(body))
}

func (f updateVersionFixture) checkRecoveryState(t *testing.T, response *tfprotov6.ApplyResourceChangeResponse, mismatch string) {
	t.Helper()

	confirmed := mismatch == "name"

	require.Len(t, response.Diagnostics, 1, "%v", response.Diagnostics)
	diagnostic := response.Diagnostics[0]
	require.Equal(t, tfprotov6.DiagnosticSeverityError, diagnostic.Severity)

	if f.resource == "webhook" && !confirmed {
		assert.Equal(t, "Contentful returned a different webhook identity", diagnostic.Summary)
	} else {
		assert.Equal(t, tftypes.NewAttributePath().WithAttributeName(mismatch), diagnostic.Attribute)
	}

	state := assertMutationTarget(t, f.schema, response, f.identity(), "space/"+f.resource)

	wantName := "Planned"
	if confirmed {
		wantName = "Returned"
	} else if f.resource == "webhook" {
		// Webhook rejects another object's settings before credential recovery.
		wantName = "Prior"
	}

	assert.Equal(t, tftypes.NewValue(tftypes.String, wantName), state["name"])

	if f.resource == "webhook" {
		if confirmed {
			assert.Equal(t, tftypes.NewValue(tftypes.Number, 73), state["version"])
		} else {
			assert.True(t, state["version"].IsNull())
		}
	}
}

// Both reads start from the failed PUT checkpoint. An unsuccessful refresh
// must not replace that state or reintroduce a version.
func (f updateVersionFixture) refreshTarget(t *testing.T, protocol tfprotov6.ProviderServer, api *mutationResponses, response *tfprotov6.ApplyResourceChangeResponse, mismatch string) *tfprotov6.ReadResourceResponse {
	t.Helper()

	read := func() *tfprotov6.ReadResourceResponse {
		t.Helper()

		result, err := protocol.ReadResource(t.Context(), &tfprotov6.ReadResourceRequest{
			TypeName: "contentful_" + f.resource, CurrentState: response.NewState, CurrentIdentity: response.NewIdentity, Private: response.Private,
		})
		require.NoError(t, err)
		api.requireRequest(t, http.MethodGet, f.endpoint, "")

		return result
	}

	rejected := read()
	require.Len(t, rejected.Diagnostics, 1)
	assert.Equal(t, tfprotov6.DiagnosticSeverityError, rejected.Diagnostics[0].Severity)
	assert.Equal(t, "Unexpected Contentful read identity", rejected.Diagnostics[0].Summary)
	assert.Equal(t, tftypes.NewAttributePath().WithAttributeName(mismatch), rejected.Diagnostics[0].Attribute)
	assertProtocolIdentity(t, rejected.NewIdentity, f.identity())
	assert.Equal(t, response.Private, rejected.Private)
	require.NotNil(t, rejected.NewState)
	stateType := f.schema.Type().TerraformType(t.Context())
	before, err := response.NewState.Unmarshal(stateType)
	require.NoError(t, err)
	after, err := rejected.NewState.Unmarshal(stateType)
	require.NoError(t, err)
	assert.True(t, before.Equal(after), "failed refresh changed state from %s to %s", before, after)

	refreshed := read()
	require.Empty(t, refreshed.Diagnostics)
	assertProtocolIdentity(t, refreshed.NewIdentity, f.identity())

	return refreshed
}

package provider_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

func TestResourceRejectsEmptyIDBeforeRequest(t *testing.T) {
	t.Parallel()

	// A successful POST used to be able to leave an empty final ID
	// component in state. Import rejects that component.
	changes := map[string]map[string]any{
		"app_definition":        {"name": "Changed"},
		"team":                  {"name": "Changed"},
		"team_space_membership": {"admin": true},
		"delivery_api_key":      {"name": "Changed"},
		"role":                  {"name": "Changed", "policies": []any{}},
		"locale":                {"name": "Changed", "content_delivery_api": true, "content_management_api": true, "optional": true, "default": false},
		"entry":                 {"fields": map[string]any{"title": testJSON(map[string]string{"en-US": "Changed"})}},
		"webhook":               {"name": "Changed", "active": true},
		"personal_access_token": nil, // Update only changes local timeouts.
	}

	for _, test := range readEndpointCases(t) {
		change, ok := changes[test.name]
		if !ok {
			continue
		}

		delete(changes, test.name)

		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			test.checkEmptyID(t, change)
		})
	}

	require.Empty(t, changes)
}

func (test readEndpointCase) checkEmptyID(t *testing.T, change map[string]any) {
	t.Helper()

	identity := maps.Clone(test.identity)
	identity[test.sysID] = ""
	current := &tfprotov6.ResourceIdentityData{IdentityData: &tfprotov6.DynamicValue{JSON: []byte(testJSON(identity))}}

	values := test.priorState()
	values["id"] = strings.TrimSuffix(test.id, test.identity[test.sysID])
	values[test.sysID] = ""

	state := mutationEndpointDynamicValue(t, test.schema, values)
	null := nullResourceDynamicValue(t, test.schema)
	typeName := "contentful_" + test.name
	private := privateVersionBytes(t, 31)

	if test.pendingKey != "" {
		private = []byte(testJSON(map[string][]byte{"version": []byte("31"), test.pendingKey: []byte("31")}))
	}

	check := func(t *testing.T, api *protocolResponses, diags []*tfprotov6.Diagnostic, retained *tfprotov6.DynamicValue) {
		t.Helper()

		api.requireNoRequests(t)
		require.Len(t, diags, 1)
		require.Equal(t, tfprotov6.DiagnosticSeverityError, diags[0].Severity)
		require.Equal(t, "Missing resource ID", diags[0].Summary)
		require.Equal(t, tftypes.NewAttributePath().WithAttributeName(test.sysID), diags[0].Attribute)

		require.NotNil(t, retained)

		typ := test.schema.Type().TerraformType(t.Context())

		before, err := state.Unmarshal(typ)
		require.NoError(t, err)

		after, err := retained.Unmarshal(typ)
		require.NoError(t, err)
		require.True(t, before.Equal(after))
	}

	t.Run("refresh", func(t *testing.T) {
		t.Parallel()

		api := &protocolResponses{}
		server := configuredProtocolServer(t, api)
		result, err := server.ReadResource(t.Context(), &tfprotov6.ReadResourceRequest{
			TypeName: typeName, CurrentState: &state, CurrentIdentity: current, Private: private,
		})
		require.NoError(t, err)

		check(t, api, result.Diagnostics, result.NewState)
	})

	plans := map[string]tfprotov6.DynamicValue{"destroy": null}

	if change != nil {
		updated := maps.Clone(values)
		maps.Copy(updated, change)
		plans["update"] = mutationEndpointDynamicValue(t, test.schema, updated)
	}

	if test.pendingKey != "" {
		plans["retry publication"] = state
	}

	for name, plan := range plans {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			api := &protocolResponses{}
			server := configuredProtocolServer(t, api)
			result, err := server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
				TypeName: typeName, PriorState: &state, PlannedState: &plan, Config: &plan, PlannedIdentity: current, PlannedPrivate: private,
			})
			require.NoError(t, err)

			check(t, api, result.Diagnostics, result.NewState)
		})
	}
}

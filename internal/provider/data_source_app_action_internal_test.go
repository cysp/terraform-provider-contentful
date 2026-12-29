package provider

import (
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var actionDiscoveryFixture = testJSON(map[string]any{
	"sys": map[string]any{
		"id":            "action",
		"type":          "AppAction",
		"organization":  map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Organization", "id": "org"}},
		"appDefinition": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "AppDefinition", "id": "app"}},
	},
	"name":       "Action",
	"category":   "Custom",
	"type":       "endpoint",
	"url":        "https://example.invalid/action",
	"parameters": []any{},
})

//nolint:forcetypeassert // Fixture mutations target independently defined object shapes.
func TestAppActionDiscoveryRejectsPartialResults(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		status int
		page   string
	}{
		{"later error", http.StatusForbidden, testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "AccessDenied"}})},
		{"invalid response JSON", http.StatusOK, strings.Replace(discoveryPage(1, 1, 2, actionDiscoveryFixture), `"parameters":[]`, `"parameters":[invalid]`, 1)},
		{"wrong scope", http.StatusOK, discoveryPage(1, 1, 2, mutateTestJSON(actionDiscoveryFixture, func(document map[string]any) {
			document["sys"].(map[string]any)["id"] = "second"
			document["sys"].(map[string]any)["organization"].(map[string]any)["sys"].(map[string]any)["id"] = "wrong"
		}))},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			calls := 0
			response := discoveryReadTest(t.Context(), t, NewAppActionsDataSource, map[string]any{"organization_id": "org", "app_definition_id": "app"}, roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				if calls == 1 {
					return discoveryHTTPResponse(req, http.StatusOK, discoveryPage(0, 1, 2, actionDiscoveryFixture)), nil
				}

				return discoveryHTTPResponse(req, test.status, test.page), nil
			}))
			require.True(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
			assert.True(t, response.State.Raw.IsNull())
			assert.Equal(t, 2, calls)
		})
	}
}

func TestAppActionDiscoveryEmptyAndNotFound(t *testing.T) {
	t.Parallel()
	response := discoveryReadTest(t.Context(), t, NewAppActionsDataSource, map[string]any{"organization_id": "org", "app_definition_id": "app"}, roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return discoveryHTTPResponse(req, http.StatusOK, discoveryPage(0, 100, 0)), nil
	}))
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)

	var data AppActionsDataSourceModel
	require.False(t, response.State.Get(t.Context(), &data).HasError())
	assert.NotNil(t, data.AppActions)
	assert.Empty(t, data.AppActions)
	response = discoveryReadTest(t.Context(), t, NewAppActionDataSource, map[string]any{"organization_id": "org", "app_definition_id": "app", "app_action_id": "action"}, roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return discoveryHTTPResponse(req, http.StatusNotFound, testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "NotFound"}})), nil
	}))
	require.True(t, response.Diagnostics.HasError())
	assert.True(t, response.State.Raw.IsNull())
}

func TestAppActionDiscoveryCancellation(t *testing.T) {
	t.Parallel()

	item := actionDiscoveryFixture
	scope := map[string]any{"organization_id": "org", "app_definition_id": "app"}

	t.Run("singular", func(t *testing.T) {
		t.Parallel()

		inputs := map[string]any{"organization_id": "org", "app_definition_id": "app", "app_action_id": "action"}
		checkCancelledDiscoveryRead(t, NewAppActionDataSource, inputs, item, "Failed to read app action")
	})
	t.Run("final page", func(t *testing.T) {
		t.Parallel()
		checkCancelledDiscoveryRead(t, NewAppActionsDataSource, scope, discoveryPage(0, 1, 1, item), "Failed to read app actions")
	})
	t.Run("between pages", func(t *testing.T) {
		t.Parallel()
		checkCancelledDiscoveryRead(t, NewAppActionsDataSource, scope, discoveryPage(0, 1, 2, item), "Failed to read app actions")
	})
}

//nolint:forcetypeassert // Fixture mutations target independently defined object shapes.
func TestAppActionDiscoveryPreservesIrregularIDs(t *testing.T) {
	t.Parallel()

	for name, actionID := range irregularDiscoveryIDs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			body := mutateTestJSON(actionDiscoveryFixture, func(document map[string]any) { document["sys"].(map[string]any)["id"] = actionID })
			response := discoveryReadTest(t.Context(), t, NewAppActionsDataSource, map[string]any{"organization_id": "org", "app_definition_id": "app"}, roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return discoveryHTTPResponse(req, http.StatusOK, discoveryPage(0, 100, 1, body)), nil
			}))
			require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)

			var data AppActionsDataSourceModel
			require.False(t, response.State.Get(t.Context(), &data).HasError())
			require.Len(t, data.AppActions, 1)
			assert.Equal(t, types.StringValue(actionID), data.AppActions[0].AppActionID)
			lookup := discoveryReadTest(t.Context(), t, NewAppActionDataSource, map[string]any{"organization_id": "org", "app_definition_id": "app", "app_action_id": actionID}, roundTripFunc(func(req *http.Request) (*http.Response, error) {
				t.Error("invalid lookup must not send a request")

				return discoveryHTTPResponse(req, http.StatusOK, body), nil
			}))
			require.Equal(t, []string{"app_action_id"}, attributeDiagnosticPaths(t, lookup.Diagnostics))
			assert.True(t, lookup.State.Raw.IsNull())
		})
	}
}

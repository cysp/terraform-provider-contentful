package provider

import (
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func discoveryAppDefinition(organizationID, appID, name string) string {
	return testJSON(map[string]any{
		"sys": map[string]any{
			"type": "AppDefinition", "id": appID,
			"organization": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Organization", "id": organizationID}},
		},
		"name": name,
	})
}

func TestDataSourceResponseIdentity(t *testing.T) {
	t.Parallel()

	key := func(spaceID, keyID string) string {
		return testJSON(map[string]any{
			"sys": map[string]any{
				"type": "PreviewApiKey", "id": keyID, "version": 1,
				"space": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": spaceID}},
			},
			"name": "Preview", "accessToken": "synthetic-preview-secret",
		})
	}

	preview := map[string]any{"space_id": "space", "preview_api_key_id": "key"}
	app := map[string]any{"organization_id": "org", "app_definition_id": "app"}
	marketplace := map[string]any{"app_definition_id": "app"}

	const (
		keyPath         = "/base/spaces/space/preview_api_keys/key"
		appPath         = "/base/organizations/org/app_definitions/app"
		marketplacePath = "/base/app_definitions?sys.id%5Bin%5D=app"
		mismatch        = "Unexpected response identity"
	)

	wanted := discoveryAppDefinition("org", "app", "Wanted")
	other := discoveryAppDefinition("other", "another", "Other")

	for _, test := range []struct {
		name      string
		factory   func() datasource.DataSource
		inputs    map[string]any
		uri       string
		body      string
		wantError string
	}{
		{"wrong key", NewPreviewAPIKeyDataSource, preview, keyPath, key("space", "other"), mismatch},
		{"wrong space", NewPreviewAPIKeyDataSource, preview, keyPath, key("other", "key"), mismatch},
		{"matching key", NewPreviewAPIKeyDataSource, preview, keyPath, key("space", "key"), ""},
		{"matching app", NewAppDefinitionDataSource, app, appPath, wanted, ""},
		{"wrong app", NewAppDefinitionDataSource, app, appPath, discoveryAppDefinition("org", "other", "Other"), mismatch},
		{"wrong organization", NewAppDefinitionDataSource, app, appPath, discoveryAppDefinition("other", "app", "Other"), mismatch},
		{"empty marketplace", NewMarketplaceAppDefinitionDataSource, marketplace, marketplacePath, discoveryPage(0, 100, 0), "No app definitions found"},
		{"wrong marketplace app", NewMarketplaceAppDefinitionDataSource, marketplace, marketplacePath, discoveryPage(0, 100, 1, other), mismatch},
		{"duplicate marketplace app", NewMarketplaceAppDefinitionDataSource, marketplace, marketplacePath, discoveryPage(0, 100, 2, wanted, discoveryAppDefinition("other", "app", "Other")), mismatch},
		{"middle marketplace app", NewMarketplaceAppDefinitionDataSource, marketplace, marketplacePath, discoveryPage(0, 100, 3, other, wanted, discoveryAppDefinition("org", "third", "Third")), ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var requests []string

			response := discoveryReadTest(t.Context(), t, test.factory, test.inputs, roundTripFunc(func(request *http.Request) (*http.Response, error) {
				requests = append(requests, request.Method+" "+request.URL.RequestURI())

				return discoveryHTTPResponse(request, http.StatusOK, test.body), nil
			}))
			require.Equal(t, []string{"GET " + test.uri}, requests)

			if test.wantError != "" {
				assert.True(t, response.State.Raw.IsNull())
				require.Len(t, response.Diagnostics, 1)
				assert.True(t, response.Diagnostics.HasError())
				assert.Equal(t, test.wantError, response.Diagnostics[0].Summary())

				if test.uri == keyPath {
					assert.NotContains(t, response.Diagnostics[0].Detail(), "synthetic-preview-secret")
				}

				return
			}

			require.Empty(t, response.Diagnostics)

			if test.uri == keyPath {
				discoveryStateAttribute(t, response, "access_token", testJSON("synthetic-preview-secret"))
			} else {
				discoveryStateAttribute(t, response, "id", testJSON("org/app"))
				discoveryStateAttribute(t, response, "name", testJSON("Wanted"))
			}
		})
	}
}

func TestTeamsDataSourceRejectsLaterOrganizationMismatch(t *testing.T) {
	t.Parallel()

	team := func(org, id string) string {
		return testJSON(map[string]any{
			"sys": map[string]any{
				"type": "Team", "id": id,
				"organization": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Organization", "id": org}},
			},
			"name": "Team", "description": nil,
		})
	}

	var requests []string

	response := discoveryReadTest(t.Context(), t, NewTeamsDataSource, map[string]any{"organization_id": "org"}, roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requests = append(requests, request.Method+" "+request.URL.RequestURI())

		if len(requests) == 1 {
			return discoveryHTTPResponse(request, http.StatusOK, discoveryPage(0, 100, 2, team("org", "first"))), nil
		}

		return discoveryHTTPResponse(request, http.StatusOK, discoveryPage(1, 100, 2, team("other", "second"))), nil
	}))
	assert.Equal(t, []string{"GET /base/organizations/org/teams?limit=100&skip=0", "GET /base/organizations/org/teams?limit=100&skip=1"}, requests)
	assert.True(t, response.State.Raw.IsNull())
	require.Len(t, response.Diagnostics, 1)
	assert.True(t, response.Diagnostics.HasError())
	assert.Equal(t, "Unexpected response identity", response.Diagnostics[0].Summary())
}

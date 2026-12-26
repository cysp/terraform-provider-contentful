package cmtesting_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppDefinitionEndpointsRejectAnotherOrganization(t *testing.T) {
	t.Parallel()

	for _, endpoint := range []struct {
		name, suffix string
		body         map[string]any
	}{
		{name: "app definition", body: map[string]any{"name": "Changed"}},
		{name: "resource provider", suffix: "/resource_provider", body: map[string]any{
			"sys": map[string]any{"id": "provider-a"}, "type": "function",
			"function": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Function", "id": "changed"}},
		}},
		{name: "signing secret", suffix: "/signing_secret", body: map[string]any{"value": strings.Repeat("b", 64)}},
		{name: "resource type", suffix: "/resource_provider/resource_types/provider-a:article", body: map[string]any{
			"name": "Changed", "defaultFieldMapping": map[string]any{"title": "{ /changed }"},
		}},
	} {
		for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
			t.Run(endpoint.name+"/"+method, func(t *testing.T) {
				t.Parallel()
				server := appDefinitionScopeServer(t)
				path := "/organizations/org/app_definitions/app-a" + endpoint.suffix
				before := appDefinitionScopeHTTP(t, server, http.MethodGet, path, "", http.StatusOK)

				body := ""
				if method == http.MethodPut {
					body = testJSON(endpoint.body)
				}

				wrongOrganization := "/organizations/another-org/app_definitions/app-a" + endpoint.suffix
				appDefinitionScopeHTTP(t, server, method, wrongOrganization, body, http.StatusNotFound)
				assert.Equal(t, before, appDefinitionScopeHTTP(t, server, http.MethodGet, path, "", http.StatusOK))
			})
		}
	}
}

func TestResourceTypeCannotBeReadOrDeletedThroughAnotherAppDefinition(t *testing.T) {
	t.Parallel()

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			t.Parallel()
			server := appDefinitionScopeServer(t)
			originalPath := "/organizations/org/app_definitions/app-a/resource_provider/resource_types/provider-a:article"
			before := appDefinitionScopeHTTP(t, server, http.MethodGet, originalPath, "", http.StatusOK)

			appDefinitionScopeHTTP(t, server, method, "/organizations/org/app_definitions/app-b/resource_provider/resource_types/provider-a:article", "", http.StatusNotFound)
			assert.Equal(t, before, appDefinitionScopeHTTP(t, server, http.MethodGet, originalPath, "", http.StatusOK))
		})
	}
}

func TestAppDefinitionChildrenRequireTheirParent(t *testing.T) {
	t.Parallel()

	key, siblingKey := appKeyRequest(t, 0), appKeyRequest(t, 1)
	for _, child := range []struct {
		suffix, siblingSuffix string
		needsProvider         bool
	}{
		{suffix: "/resource_provider", siblingSuffix: "/resource_provider"},
		{suffix: "/signing_secret", siblingSuffix: "/signing_secret"},
		{suffix: "/resource_provider/resource_types/provider-a:article", siblingSuffix: "/resource_provider/resource_types/provider-b:article", needsProvider: true},
		{suffix: "/keys/" + key.Jwk.Kid, siblingSuffix: "/keys/" + siblingKey.Jwk.Kid},
	} {
		t.Run(child.suffix, func(t *testing.T) {
			t.Parallel()
			server := appDefinitionScopeServer(t)
			server.SetAppKey("org", "app-a", *key)
			server.SetAppKey("org", "app-b", *siblingKey)
			server.SetAppSigningSecret("org", "app-b", cm.AppSigningSecretRequestData{Value: strings.Repeat("b", 64)})

			sibling := "/organizations/org/app_definitions/app-b" + child.siblingSuffix
			if child.needsProvider {
				appDefinitionScopeHTTP(t, server, http.MethodPut, sibling, testJSON(map[string]any{
					"name": "Sibling", "defaultFieldMapping": map[string]any{"title": "{ /name }"},
				}), http.StatusCreated)
			}

			before := appDefinitionScopeHTTP(t, server, http.MethodGet, sibling, "", http.StatusOK)

			parent := "/organizations/org/app_definitions/app-a"
			path := parent + child.suffix
			appDefinitionScopeHTTP(t, server, http.MethodGet, path, "", http.StatusOK)
			appDefinitionScopeHTTP(t, server, http.MethodDelete, parent, "", http.StatusNoContent)
			appDefinitionScopeHTTP(t, server, http.MethodGet, path, "", http.StatusNotFound)
			appDefinitionScopeHTTP(t, server, http.MethodDelete, path, "", http.StatusNotFound)

			// Restore every parent so its absence cannot mask a stale child.
			appDefinitionScopeHTTP(t, server, http.MethodPut, parent, testJSON(map[string]any{"name": "Recreated"}), http.StatusCreated)

			if child.needsProvider {
				server.SetResourceProvider("org", "app-a", appDefinitionScopeProvider("provider-a"))
				appDefinitionScopeHTTP(t, server, http.MethodGet, parent+"/resource_provider", "", http.StatusOK)
			}

			appDefinitionScopeHTTP(t, server, http.MethodGet, path, "", http.StatusNotFound)
			assert.Equal(t, before, appDefinitionScopeHTTP(t, server, http.MethodGet, sibling, "", http.StatusOK))
		})
	}
}

func TestAppDefinitionSingletonsStayInTheirOrganization(t *testing.T) {
	t.Parallel()

	for _, suffix := range []string{"/resource_provider", "/signing_secret"} {
		t.Run(suffix, func(t *testing.T) {
			t.Parallel()
			server := appDefinitionScopeServer(t)
			parent := "/organizations/org/app_definitions/app-a"
			before := appDefinitionScopeHTTP(t, server, http.MethodGet, parent+suffix, "", http.StatusOK)

			// Direct fixture setup can precede seeding the matching parent.
			server.SetResourceProvider("other", "app-a", appDefinitionScopeProvider("provider-other"))
			server.SetAppSigningSecret("other", "app-a", cm.AppSigningSecretRequestData{Value: strings.Repeat("b", 64)})
			assert.Equal(t, before, appDefinitionScopeHTTP(t, server, http.MethodGet, parent+suffix, "", http.StatusOK))

			appDefinitionScopeHTTP(t, server, http.MethodDelete, parent, "", http.StatusNoContent)

			replacement := "/organizations/new/app_definitions/app-a"
			appDefinitionScopeHTTP(t, server, http.MethodPut, replacement, testJSON(map[string]any{"name": "New"}), http.StatusCreated)
			appDefinitionScopeHTTP(t, server, http.MethodGet, replacement+suffix, "", http.StatusNotFound)
			appDefinitionScopeHTTP(t, server, http.MethodDelete, replacement, "", http.StatusNoContent)

			other := "/organizations/other/app_definitions/app-a"
			appDefinitionScopeHTTP(t, server, http.MethodPut, other, testJSON(map[string]any{"name": "Other"}), http.StatusCreated)
			appDefinitionScopeHTTP(t, server, http.MethodGet, other+suffix, "", http.StatusOK)
		})
	}
}

func appDefinitionScopeProvider(id string) cm.ResourceProviderRequest {
	return cm.ResourceProviderRequest{
		Sys: cm.NewResourceProviderRequestSys(id), Type: cm.ResourceProviderRequestTypeFunction, Function: cm.NewFunctionLink("function-" + id),
	}
}

func appDefinitionScopeServer(t *testing.T) *cmt.Server {
	t.Helper()

	server, err := cmt.NewContentfulManagementServer(cmt.WithRateLimitPerSecond(1000))
	require.NoError(t, err)

	for _, parent := range []struct{ app, provider string }{{"app-a", "provider-a"}, {"app-b", "provider-b"}} {
		server.SetAppDefinition("org", parent.app, cm.AppDefinitionData{Name: parent.app})
		server.SetResourceProvider("org", parent.app, appDefinitionScopeProvider(parent.provider))
	}

	server.SetAppSigningSecret("org", "app-a", cm.AppSigningSecretRequestData{Value: strings.Repeat("a", 64)})
	appDefinitionScopeHTTP(t, server, http.MethodPut, "/organizations/org/app_definitions/app-a/resource_provider/resource_types/provider-a:article", testJSON(map[string]any{
		"name": "Article", "defaultFieldMapping": map[string]any{"title": "{ /name }"},
	}), http.StatusCreated)

	return server
}

func appDefinitionScopeHTTP(t *testing.T, server *cmt.Server, method, path, body string, status int) map[string]any {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+cmt.ValidAccessToken)
	request.Header.Set("Content-Type", "application/vnd.contentful.management.v1+json")

	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	require.Equal(t, status, response.Code, response.Body.String())

	if status == http.StatusNoContent {
		assert.Empty(t, response.Body.String())

		return nil
	}

	var result map[string]any
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &result))

	return result
}

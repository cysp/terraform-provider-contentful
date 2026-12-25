package provider_test

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//nolint:ireturn
func configuredProtocolServer(t *testing.T, handler http.Handler) tfprotov6.ProviderServer {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	providerServer, err := makeTestAccProtoV6ProviderFactories(WithContentfulURL(server.URL), WithAccessToken(cmt.ValidAccessToken))["contentful"]()
	require.NoError(t, err)
	config, err := providerConfigDynamicValue(map[string]any{"url": server.URL, "access_token": cmt.ValidAccessToken})
	require.NoError(t, err)
	response, err := providerServer.ConfigureProvider(t.Context(), &tfprotov6.ConfigureProviderRequest{Config: &config})
	require.NoError(t, err)
	require.Empty(t, response.Diagnostics)

	return providerServer
}

func endpointBody(kind string, fields map[string]any) map[string]any {
	link := func(kind, id string) map[string]any {
		return map[string]any{"sys": map[string]any{"type": "Link", "linkType": kind, "id": id}}
	}
	body := maps.Clone(fields)
	body["sys"] = map[string]any{
		"type": kind, "id": "returned-id", "version": 73, "visibility": "private",
		"space": link("Space", "other-space"), "environment": link("Environment", "other-environment"),
		"contentType":  link("ContentType", "other-type"),
		"organization": link("Organization", "other-organization"), "appDefinition": link("AppDefinition", "other-app"),
		"resourceProvider": link("ResourceProvider", "returned-provider"), "team": link("Team", "returned-team"),
		"createdBy": link("User", "user"), "updatedBy": link("User", "user"), "status": link("Status", "ready"),
	}

	return body
}

// A resource can be addressed by sys.id or by sys links alone. An optional
// mismatch changes one component and leaves unrelated links and returned fields alone.
func endpointResponse(t *testing.T, body map[string]any, identity map[string]string, sysID, mismatch string) map[string]any {
	t.Helper()

	original, ok := body["sys"].(map[string]any)
	require.True(t, ok)

	sys := maps.Clone(original)
	response := maps.Clone(body)
	response["sys"] = sys
	links := map[string]struct{ key, kind string }{
		"space_id":          {"space", "Space"},
		"environment_id":    {"environment", "Environment"},
		"organization_id":   {"organization", "Organization"},
		"app_definition_id": {"appDefinition", "AppDefinition"},
		"content_type_id":   {"contentType", "ContentType"},
	}

	for attribute, value := range identity {
		if attribute == mismatch {
			value = "other-id"
		}

		if attribute == sysID {
			sys["id"] = value

			continue
		}

		link, ok := links[attribute]
		require.True(t, ok, "missing response link for %s", attribute)

		sys[link.key] = map[string]any{"sys": map[string]any{"type": "Link", "linkType": link.kind, "id": value}}
	}

	return response
}

// Each RPC must issue exactly the expected request or none. Record it even
// when the provider unexpectedly retries past the end of the responses.
type protocolResponses struct {
	mu       sync.Mutex
	bodies   []map[string]any
	requests []protocolRequest
}

type protocolRequest struct {
	method, path      string
	versions          []string
	body              []byte
	readErr, writeErr error
}

func (api *protocolResponses) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)

	api.mu.Lock()
	defer api.mu.Unlock()

	api.requests = append(api.requests, protocolRequest{
		method: r.Method, path: r.URL.RequestURI(), versions: r.Header.Values("X-Contentful-Version"), body: body, readErr: err,
	})
	if len(api.bodies) == 0 {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	response := api.bodies[0]
	api.bodies = api.bodies[1:]

	if response == nil {
		w.WriteHeader(http.StatusNoContent)

		return
	}

	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodPost {
		w.WriteHeader(http.StatusCreated)
	}

	api.requests[len(api.requests)-1].writeErr = json.NewEncoder(w).Encode(response)
}

func (api *protocolResponses) requireRequest(t *testing.T, method, endpoint, version string) []byte {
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

	if version == "" {
		assert.Empty(t, request.versions)
	} else {
		assert.Equal(t, []string{version}, request.versions)
	}

	return request.body
}

func (api *protocolResponses) requireNoRequests(t *testing.T) {
	t.Helper()
	api.mu.Lock()
	defer api.mu.Unlock()

	require.Empty(t, api.requests)
}

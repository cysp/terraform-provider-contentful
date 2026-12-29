package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/require"
)

// The fixture includes createdAt even when it omits updatedAt.
// Each PUT can return a new updatedAt with fractional seconds.
type signingSecretFixture struct {
	mu            sync.Mutex
	kind          string
	withUpdatedAt bool
	exists        bool
	values        []string
	mutations     []string
}

func (s *signingSecretFixture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	endpoint := "/organizations/organization/app_definitions/app/signing_secret"
	if s.kind == "webhook" {
		endpoint = "/spaces/space/webhook_settings/signing_secret"
	}

	if r.URL.Path != endpoint {
		http.Error(w, "unexpected endpoint", http.StatusBadRequest)

		return
	}

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodPut:
		var body struct {
			Value string `json:"value"`
		}

		err := json.NewDecoder(r.Body).Decode(&body)
		if err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)

			return
		}

		s.values = append(s.values, body.Value)
		s.mutations = append(s.mutations, r.Method)
		s.exists = true
	case http.MethodDelete:
		s.mutations = append(s.mutations, r.Method)
		s.exists = false

		w.WriteHeader(http.StatusNoContent)

		return
	case http.MethodGet:
	default:
		http.Error(w, "unexpected method", http.StatusMethodNotAllowed)

		return
	}

	if !s.exists {
		w.WriteHeader(http.StatusNotFound)

		response := cmt.NewContentfulManagementError("NotFound", new("Absent"), nil)

		err := json.NewEncoder(w).Encode(&response)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

		return
	}

	// Use a wire object: the generated DTO encoder writes whole-second timestamps.
	sys := map[string]any{"createdAt": "2026-09-01T00:00:00.123Z"}
	if s.kind == "webhook" {
		sys["type"] = "WebhookSigningSecret"
		sys["space"] = cm.NewSpaceLink("space")
	} else {
		sys["type"] = "AppSigningSecret"
		sys["organization"] = cm.NewOrganizationLink("organization")
		sys["appDefinition"] = cm.NewAppDefinitionLink("app")
	}

	if s.withUpdatedAt {
		sys["updatedAt"] = "2026-09-01T11:00:00.456+10:00"

		if len(s.values) > 1 {
			sys["updatedAt"] = "2026-09-01T01:00:00.987654321Z"
		}
	}

	response := map[string]any{"sys": sys, "redactedValue": "opaque"}

	if s.kind == "app" && len(s.values) > 0 {
		last := s.values[len(s.values)-1]
		response["redactedValue"] = last[len(last)-4:]
	}

	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *signingSecretFixture) requireValues(t *testing.T, values ...string) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()

	require.Equal(t, values, s.values)
}

func signingSecretConfig(kind, arguments string) string {
	scope := `organization_id = "organization"
app_definition_id = "app"`
	if kind == "webhook" {
		scope = `space_id = "space"`
	}

	return fmt.Sprintf("resource \"contentful_%s_signing_secret\" \"test\" {\n%s\n%s\n}\n", kind, scope, arguments)
}

func (s *signingSecretFixture) requireMutations(t *testing.T, methods ...string) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()

	require.Equal(t, methods, s.mutations)
}

type signingSecretInstance struct {
	Attributes    map[string]any `json:"attributes"`
	Private       []byte         `json:"private"`
	privateValues map[string][]byte
}

func readSigningSecretInstance(t *testing.T, runtime *terraformTestRuntime, excluded ...string) signingSecretInstance {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(runtime.workingDirectory, "terraform.tfstate"))
	require.NoError(t, err)

	var state struct {
		Resources []struct {
			Instances []signingSecretInstance `json:"instances"`
		} `json:"resources"`
	}
	require.NoError(t, json.Unmarshal(data, &state))
	require.Len(t, state.Resources, 1)
	require.Len(t, state.Resources[0].Instances, 1)
	instance := state.Resources[0].Instances[0]
	require.Nil(t, instance.Attributes["value_wo"])

	if len(instance.Private) > 0 {
		require.NoError(t, json.Unmarshal(instance.Private, &instance.privateValues))
	}

	for _, secret := range excluded {
		require.NotContains(t, string(data), secret)

		for _, value := range instance.privateValues {
			require.NotContains(t, string(value), secret)
		}
	}

	return instance
}

package provider_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testWebhookSigningSecretPath         = "/spaces/space/webhook_settings/signing_secret"
	testWebhookSigningSecretValue        = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaAb09+/=_-"
	testWebhookSigningSecretUpdatedValue = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbZy87-/=_+"
)

// This is a Terraform address, not a credential.
//
//nolint:gosec
const testWebhookSigningSecretAddress = "contentful_webhook_signing_secret.test"

type webhookSigningSecretRequest struct {
	method, path, body, query string
	header                    http.Header
}
type webhookSigningSecretRecorder struct {
	handler  http.Handler
	mu       sync.Mutex
	requests []webhookSigningSecretRequest
}

func (r *webhookSigningSecretRecorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, "failed to read test request", http.StatusInternalServerError)

		return
	}

	req.Body = io.NopCloser(bytes.NewReader(body))

	r.mu.Lock()
	r.requests = append(r.requests, webhookSigningSecretRequest{method: req.Method, path: req.URL.Path, body: string(body), query: req.URL.RawQuery, header: req.Header.Clone()})
	r.mu.Unlock()
	r.handler.ServeHTTP(w, req)
}

type webhookSigningSecretMutation struct {
	method, path, value string
}

func (r *webhookSigningSecretRecorder) requireMutations(t *testing.T, want []webhookSigningSecretMutation) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()

	var mutations []webhookSigningSecretRequest

	for _, req := range r.requests {
		assert.Empty(t, req.query)

		for _, header := range []string{"X-Contentful-Version", "If-Match", "If-None-Match", "Idempotency-Key"} {
			assert.Empty(t, req.header.Get(header))
		}

		if req.method == http.MethodGet {
			assert.Empty(t, req.body)

			continue
		}

		mutations = append(mutations, req)
	}

	require.Len(t, mutations, len(want))

	for i, expected := range want {
		req := mutations[i]
		assert.Equal(t, expected.method, req.method, "mutation %d", i)
		assert.Equal(t, expected.path, req.path, "mutation %d", i)

		if expected.method == http.MethodPut {
			assert.Equal(t, "application/vnd.contentful.management.v1+json", req.header.Get("Content-Type"))
			assert.JSONEq(t, testJSON(map[string]any{"value": expected.value}), req.body)
		} else {
			assert.Empty(t, req.body)
		}
	}
}

func requireWebhookSigningSecretAbsent(t *testing.T, server *cmt.Server, spaceID string) {
	t.Helper()

	response, err := server.Handler().GetWebhookSigningSecret(t.Context(), cm.GetWebhookSigningSecretParams{SpaceID: spaceID})
	require.NoError(t, err)

	failure, ok := response.(*cm.ErrorStatusCode)
	require.True(t, ok, "expected absence in Space %q, got %T", spaceID, response)
	require.Equal(t, http.StatusNotFound, failure.StatusCode)

	detail, ok := failure.GetError()
	require.True(t, ok)
	require.Equal(t, cm.ErrorSysIDNotFound, detail.Sys.ID)
}

func webhookSigningSecretConfig(spaceID, value, extra string) string {
	return fmt.Sprintf(`
resource "contentful_webhook_signing_secret" "test" {
  space_id = %q
  value = %q
  %s
}
`, spaceID, value, extra)
}

func setTestWebhookSigningSecret(t *testing.T, server *cmt.Server, spaceID, value string) {
	t.Helper()
	response, err := server.Handler().PutWebhookSigningSecret(t.Context(), &cm.WebhookSigningSecretRequestData{Value: value}, cm.PutWebhookSigningSecretParams{SpaceID: spaceID})
	require.NoError(t, err)

	switch response.(type) {
	case *cm.PutWebhookSigningSecretOK, *cm.PutWebhookSigningSecretCreated:
	default:
		t.Fatalf("unexpected signing secret response type %T", response)
	}
}

func webhookSigningSecretStateChecks(value knownvalue.Check) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue(testWebhookSigningSecretAddress, tfjsonpath.New("id"), knownvalue.StringExact("space")),
		statecheck.ExpectKnownValue(testWebhookSigningSecretAddress, tfjsonpath.New("value"), value),
		statecheck.ExpectSensitiveValue(testWebhookSigningSecretAddress, tfjsonpath.New("value")),
		statecheck.ExpectIdentityValueMatchesState(testWebhookSigningSecretAddress, tfjsonpath.New("space_id")),
	}
}

func TestAccWebhookSigningSecretResourceLifecycle(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "master")
	setTestWebhookSigningSecret(t, server, "space", strings.Repeat("z", 64))
	recorder := &webhookSigningSecretRecorder{handler: server}
	initial := webhookSigningSecretConfig("space", testWebhookSigningSecretValue, "")
	rotated := webhookSigningSecretConfig("space", testWebhookSigningSecretUpdatedValue, "")

	steps := make([]resource.TestStep, 0, 6)

	steps = append(steps, []resource.TestStep{
		{Config: initial, ConfigStateChecks: webhookSigningSecretStateChecks(knownvalue.StringExact(testWebhookSigningSecretValue))},
		{Config: initial, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}},
		{Config: rotated, ConfigStateChecks: webhookSigningSecretStateChecks(knownvalue.StringExact(testWebhookSigningSecretUpdatedValue))},
	}...)
	for _, externalValue := range []string{strings.Repeat("c", 60) + "/=_+", strings.Repeat("d", 64)} {
		steps = append(steps, resource.TestStep{
			PreConfig:         func() { setTestWebhookSigningSecret(t, server, "space", externalValue) },
			Config:            rotated,
			ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			ConfigStateChecks: webhookSigningSecretStateChecks(knownvalue.StringExact(testWebhookSigningSecretUpdatedValue)),
		})
	}

	steps = append(steps, resource.TestStep{
		Config: webhookSigningSecretConfig("space", testWebhookSigningSecretValue, `timeouts = { read = "1m" }
lifecycle { ignore_changes = [value] }`),
		ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(testWebhookSigningSecretAddress, plancheck.ResourceActionUpdate)}},
		ConfigStateChecks: webhookSigningSecretStateChecks(knownvalue.StringExact(testWebhookSigningSecretUpdatedValue)),
	})
	testAccMockedResource(t, recorder, resource.TestCase{Steps: steps})
	requireWebhookSigningSecretAbsent(t, server, "space")
	recorder.requireMutations(t, []webhookSigningSecretMutation{
		{http.MethodPut, testWebhookSigningSecretPath, testWebhookSigningSecretValue},
		{http.MethodPut, testWebhookSigningSecretPath, testWebhookSigningSecretUpdatedValue},
		{http.MethodDelete, testWebhookSigningSecretPath, ""},
	})
}

func TestAccWebhookSigningSecretResourceImport(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"cli", "id", "identity"} {
		for _, ignore := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/ignore=%t", mode, ignore), func(t *testing.T) {
				t.Parallel()

				server := newTestCMAServer(t)
				server.RegisterSpaceEnvironment("space", "master")
				setTestWebhookSigningSecret(t, server, "space", strings.Repeat("z", 64))
				recorder := &webhookSigningSecretRecorder{handler: server}
				extra := ""

				var expected knownvalue.Check = knownvalue.StringExact(testWebhookSigningSecretValue)

				if ignore {
					extra = `lifecycle { ignore_changes = [value] }`
					expected = knownvalue.Null()
				}

				configuration := webhookSigningSecretConfig("space", testWebhookSigningSecretValue, extra)

				var steps []resource.TestStep

				switch mode {
				case "cli":
					steps = append(steps, resource.TestStep{Config: configuration, PlanOnly: true, ExpectNonEmptyPlan: true}, resource.TestStep{
						Config: configuration, ImportState: true, ImportStateId: "space", ImportStatePersist: true, ResourceName: testWebhookSigningSecretAddress,
						ImportStateCheck: testAccImportAttributes(map[string]string{"id": "space"}),
					})
				case "id":
					configuration += "\nimport {\n id = \"space\"\n to = contentful_webhook_signing_secret.test\n}\n"
				case "identity":
					configuration += "\nimport {\n identity = { space_id = \"space\" }\n to = contentful_webhook_signing_secret.test\n}\n"
				}

				steps = append(steps, resource.TestStep{Config: configuration, ConfigStateChecks: webhookSigningSecretStateChecks(expected)}, resource.TestStep{
					Config:            webhookSigningSecretConfig("space", testWebhookSigningSecretValue, extra+"\ntimeouts = { read = \"1m\" }"),
					ConfigStateChecks: webhookSigningSecretStateChecks(expected),
				})
				testAccMockedResource(t, recorder, resource.TestCase{Steps: steps})

				var want []webhookSigningSecretMutation
				if !ignore {
					want = append(want, webhookSigningSecretMutation{http.MethodPut, testWebhookSigningSecretPath, testWebhookSigningSecretValue})
				}

				want = append(want, webhookSigningSecretMutation{http.MethodDelete, testWebhookSigningSecretPath, ""})
				recorder.requireMutations(t, want)
			})
		}
	}
}

func TestAccWebhookSigningSecretResourceDisappearsAndReplacesScope(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "master")
	server.RegisterSpaceEnvironment("other", "master")
	recorder := &webhookSigningSecretRecorder{handler: server}
	initial := webhookSigningSecretConfig("space", testWebhookSigningSecretValue, "")
	testAccMockedResource(t, recorder, resource.TestCase{Steps: []resource.TestStep{
		{Config: initial},
		{PreConfig: func() {
			resp, deleteErr := server.Handler().DeleteWebhookSigningSecret(t.Context(), cm.DeleteWebhookSigningSecretParams{SpaceID: "space"})
			require.NoError(t, deleteErr)
			require.IsType(t, &cm.NoContent{}, resp)
		}, Config: initial, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(testWebhookSigningSecretAddress, plancheck.ResourceActionCreate)}}},
		{Config: webhookSigningSecretConfig("other", testWebhookSigningSecretValue, ""), ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(testWebhookSigningSecretAddress, plancheck.ResourceActionDestroyBeforeCreate)}}, ConfigStateChecks: []statecheck.StateCheck{statecheck.ExpectKnownValue(testWebhookSigningSecretAddress, tfjsonpath.New("id"), knownvalue.StringExact("other"))}},
	}})

	const otherPath = "/spaces/other/webhook_settings/signing_secret"

	recorder.requireMutations(t, []webhookSigningSecretMutation{
		{http.MethodPut, testWebhookSigningSecretPath, testWebhookSigningSecretValue},
		{http.MethodPut, testWebhookSigningSecretPath, testWebhookSigningSecretValue},
		{http.MethodDelete, testWebhookSigningSecretPath, ""},
		{http.MethodPut, otherPath, testWebhookSigningSecretValue},
		{http.MethodDelete, otherPath, ""},
	})
	requireWebhookSigningSecretAbsent(t, server, "space")
	requireWebhookSigningSecretAbsent(t, server, "other")
}

func TestAccWebhookSigningSecretResourceAmbiguousUpdate(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "master")

	var fail atomic.Bool

	recorder := &webhookSigningSecretRecorder{handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && fail.Swap(false) {
			committed := httptest.NewRecorder()
			server.ServeHTTP(committed, r)
			assert.Equal(t, http.StatusOK, committed.Code)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = io.WriteString(w, testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "ServerError"}}))

			return
		}

		server.ServeHTTP(w, r)
	})}
	initial := webhookSigningSecretConfig("space", testWebhookSigningSecretValue, "")
	rotated := webhookSigningSecretConfig("space", testWebhookSigningSecretUpdatedValue, "")

	var beforeFailure int

	testAccMockedResource(t, recorder, resource.TestCase{
		AdditionalCLIOptions: &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: true}},
		Steps: []resource.TestStep{
			{Config: initial},
			{PreConfig: func() {
				recorder.mu.Lock()
				beforeFailure = len(recorder.requests)
				recorder.mu.Unlock()
				fail.Store(true)
			}, Config: rotated, ExpectError: regexp.MustCompile("Failed to write webhook signing secret")},
			{PreConfig: func() {
				recorder.mu.Lock()
				requestCount := len(recorder.requests) - beforeFailure
				recorder.mu.Unlock()
				require.Equal(t, 1, requestCount, "failed update must not replay or issue a recovery GET")
				remote, getErr := server.Handler().GetWebhookSigningSecret(t.Context(), cm.GetWebhookSigningSecretParams{SpaceID: "space"})
				require.NoError(t, getErr)

				secret, ok := remote.(*cm.WebhookSigningSecret)
				require.True(t, ok)
				assert.Equal(t, "/=_+", secret.RedactedValue, "shared server committed the new value")
			}, Config: initial, ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				testAccPriorState{check: statecheck.ExpectKnownValue(testWebhookSigningSecretAddress, tfjsonpath.New("value"), knownvalue.StringExact(testWebhookSigningSecretValue))},
				plancheck.ExpectEmptyPlan(),
			}}},
			{RefreshState: true, Check: resource.TestCheckResourceAttr(testWebhookSigningSecretAddress, "value", testWebhookSigningSecretValue)},
		},
	})
	recorder.requireMutations(t, []webhookSigningSecretMutation{
		{http.MethodPut, testWebhookSigningSecretPath, testWebhookSigningSecretValue},
		{http.MethodPut, testWebhookSigningSecretPath, testWebhookSigningSecretUpdatedValue},
		{http.MethodDelete, testWebhookSigningSecretPath, ""},
	})
}

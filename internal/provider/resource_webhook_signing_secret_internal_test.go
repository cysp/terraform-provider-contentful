package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// This fixture contains only opaque redaction metadata.
//

var webhookSigningSecretTestResponse = testJSON(map[string]any{
	"sys": map[string]any{
		"type":  "WebhookSigningSecret",
		"space": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": "space"}},
	},
	"redactedValue": "opaque",
})

const (
	webhookSigningSecretTestValue        = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaAb09+/=_-"
	webhookSigningSecretTestUpdatedValue = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbZy87-/=_+"
)

func webhookSigningSecretTestState(t *testing.T, value types.String) (tfsdk.State, *tfsdk.ResourceIdentity) {
	t.Helper()
	ctx := t.Context()
	model := WebhookSigningSecretModel{
		IDIdentityModel: NewIDIdentityModelFromMultipartID("space"),
		SpaceID:         types.StringValue("space"),
		Value:           value,
		Timeouts:        TimeoutsNull(),
	}
	state := tfsdk.State{Schema: WebhookSigningSecretResourceSchema(ctx)}
	require.Empty(t, state.Set(ctx, &model))

	identitySchema := resourceIdentitySchema([]string{"space_id"})
	identity := &tfsdk.ResourceIdentity{Schema: identitySchema, Raw: tftypes.NewValue(identitySchema.Type().TerraformType(ctx), nil)}
	require.Empty(t, identity.Set(ctx, &model.WebhookSigningSecretIdentityModel))

	return state, identity
}

func webhookSigningSecretTestClient(t *testing.T, server *httptest.Server) *webhookSigningSecretResource {
	t.Helper()

	client, err := cm.NewClient(server.URL, cm.NewAccessTokenSecuritySource("test-token"), cm.WithClient(newContentfulHTTPClient(server.Client())))
	require.NoError(t, err)

	return &webhookSigningSecretResource{providerData: ContentfulProviderData{client: client}}
}

func TestWebhookSigningSecretSuccessLogsRedactValues(t *testing.T) {
	t.Parallel()

	for _, operation := range []string{"create", "read", "update", "delete"} {
		t.Run(operation, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method == http.MethodDelete {
					w.WriteHeader(http.StatusNoContent)

					return
				}

				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, webhookSigningSecretTestResponse)
			}))
			t.Cleanup(server.Close)
			implementation := webhookSigningSecretTestClient(t, server)
			state, identity := webhookSigningSecretTestState(t, types.StringValue(webhookSigningSecretTestValue))
			plan, _ := webhookSigningSecretTestState(t, types.StringValue(webhookSigningSecretTestUpdatedValue))
			require.Empty(t, plan.SetAttribute(t.Context(), path.Root("updated_at"), types.StringUnknown()))

			var logs bytes.Buffer

			ctx := tflogtest.RootLogger(t.Context(), &logs)

			var diagnostics diag.Diagnostics

			switch operation {
			case "create":
				response := resource.CreateResponse{State: tfsdk.State{Schema: state.Schema}, Identity: identity}
				implementation.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan(plan), Config: tfsdk.Config(plan)}, &response)
				diagnostics = response.Diagnostics
			case "read":
				response := resource.ReadResponse{State: state, Identity: identity}
				implementation.Read(ctx, resource.ReadRequest{State: state}, &response)
				diagnostics = response.Diagnostics
			case "update":
				response := resource.UpdateResponse{State: state, Identity: identity}
				implementation.Update(ctx, resource.UpdateRequest{State: state, Plan: tfsdk.Plan(plan), Config: tfsdk.Config(plan)}, &response)
				diagnostics = response.Diagnostics
			case "delete":
				response := resource.DeleteResponse{State: state, Identity: identity}
				implementation.Delete(ctx, resource.DeleteRequest{State: state}, &response)
				diagnostics = response.Diagnostics
			}

			require.Empty(t, diagnostics)
			assert.NotContains(t, logs.String(), webhookSigningSecretTestValue)
			assert.NotContains(t, logs.String(), webhookSigningSecretTestUpdatedValue)
			assert.NotContains(t, logs.String(), "opaque")
			assert.Contains(t, logs.String(), "webhook_signing_secret."+operation)
		})
	}
}

//nolint:forcetypeassert // Fixture mutations target independently defined object shapes.
func TestWebhookSigningSecretFailuresRetainStateAndRedactKnownValues(t *testing.T) {
	t.Parallel()

	const recovery = " The operation may have reached Contentful. Reads cannot verify the complete secret. " +
		"Coordinate with all webhook receivers before retrying; a later apply can overwrite or delete intervening changes."

	errorsByName := map[string]struct {
		status     int
		body       func(string) string
		wantDetail map[string]string
	}{
		"bad request": {status: 400, body: func(_ string) string {
			return testJSON(map[string]any{
				"sys":     map[string]any{"type": "Error", "id": "BadRequest"},
				"message": "Invalid request payload JSON format",
			})
		}},
		"validation echo": {status: 422, body: func(sentinel string) string {
			return testJSON(map[string]any{
				"sys":     map[string]any{"type": "Error", "id": "ValidationFailed"},
				"message": "Validation error",
				"details": map[string]any{
					"errors": []any{map[string]any{"details": "Expected string", "path": []any{"value"}, "value": sentinel}},
				},
			})
		}},
		"auth": {
			status: 401,
			body: func(sentinel string) string {
				return testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "AccessDenied"}, "message": sentinel})
			},
			wantDetail: map[string]string{
				"create": "Error: AccessDenied: ***; upstream detail" + recovery,
				"update": "Error: AccessDenied: *** / ***; upstream detail" + recovery,
				"delete": "Error: AccessDenied: ***; upstream detail" + recovery,
				"read":   "Error: AccessDenied: ***; upstream detail",
			},
		},
		"forbidden": {status: 403, body: func(sentinel string) string {
			return testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": sentinel}})
		}},
		"other typed 404": {status: 404, body: func(sentinel string) string {
			return testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": sentinel}})
		}},
		"plain 404": {status: 404, body: func(sentinel string) string { return sentinel }},
		"rate limit beyond deadline": {status: 429, body: func(sentinel string) string {
			return testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "RateLimitExceeded"}, "message": sentinel})
		}},
		"server failure": {status: 500, body: func(sentinel string) string {
			return testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "ServerError"}, "message": sentinel})
		}},
		"malformed success": {status: 200, body: func(sentinel string) string { return sentinel }},
		"wrong space": {status: 200, body: func(sentinel string) string {
			return mutateTestJSON(webhookSigningSecretTestResponse, func(document map[string]any) {
				document["sys"].(map[string]any)["space"].(map[string]any)["sys"].(map[string]any)["id"] = sentinel
			})
		}},
		"empty space": {status: 200, body: func(_ string) string {
			return mutateTestJSON(webhookSigningSecretTestResponse, func(document map[string]any) {
				document["sys"].(map[string]any)["space"].(map[string]any)["sys"].(map[string]any)["id"] = ""
			})
		}},
		"missing sys": {status: 200, body: func(sentinel string) string { return testJSON(map[string]any{"redactedValue": sentinel}) }},
		"wrong type": {status: 200, body: func(sentinel string) string {
			return mutateTestJSON(webhookSigningSecretTestResponse, func(document map[string]any) { document["sys"].(map[string]any)["type"] = sentinel })
		}},
		"wrong link": {status: 200, body: func(sentinel string) string {
			return mutateTestJSON(webhookSigningSecretTestResponse, func(document map[string]any) {
				document["sys"].(map[string]any)["space"].(map[string]any)["sys"].(map[string]any)["linkType"] = sentinel
			})
		}},
		"missing redaction": {status: 200, body: func(_ string) string {
			return testJSON(map[string]any{
				"sys": map[string]any{
					"type":  "WebhookSigningSecret",
					"space": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": "space"}},
				},
			})
		}},
		"null redaction": {status: 200, body: func(_ string) string {
			return mutateTestJSON(webhookSigningSecretTestResponse, func(document map[string]any) { document["redactedValue"] = nil })
		}},
		"unexpected status": {status: 202, body: func(_ string) string { return webhookSigningSecretTestResponse }},
	}
	for name, test := range errorsByName {
		for _, operation := range []string{"create", "update", "delete", "read"} {
			// Safe reads retry 429/5xx; this matrix exercises terminal read errors
			// and terminal mutations without spending a retry deadline.
			if operation == "read" && (test.status == 429 || test.status == 500) {
				continue
			}

			t.Run(name+"/"+operation, func(t *testing.T) {
				t.Parallel()

				echo := webhookSigningSecretTestValue

				switch operation {
				case "create":
					echo = webhookSigningSecretTestUpdatedValue
				case "update":
					echo += " / " + webhookSigningSecretTestUpdatedValue
				}

				body := test.body(echo + "; upstream detail")

				var count atomic.Int64

				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					count.Add(1)
					w.Header().Set("Content-Type", "application/json")
					// Any 429 reset exceeds the resource deadline, preserving terminal-error coverage.
					w.Header().Set("X-Contentful-Ratelimit-Reset", "300")
					w.WriteHeader(test.status)
					_, _ = io.WriteString(w, body)
				}))
				t.Cleanup(server.Close)
				implementation := webhookSigningSecretTestClient(t, server)
				state, identity := webhookSigningSecretTestState(t, types.StringValue(webhookSigningSecretTestValue))
				plan, _ := webhookSigningSecretTestState(t, types.StringValue(webhookSigningSecretTestUpdatedValue))
				require.Empty(t, plan.SetAttribute(t.Context(), path.Root("updated_at"), types.StringUnknown()))

				identityBefore := identity.Raw.Copy()

				var logs bytes.Buffer

				ctx := tflogtest.RootLogger(t.Context(), &logs)

				var diagnostics diag.Diagnostics

				switch operation {
				case "create":
					nullState := tfsdk.State{Schema: state.Schema, Raw: tftypes.NewValue(state.Schema.Type().TerraformType(ctx), nil)}
					resp := resource.CreateResponse{State: nullState, Identity: identity}
					implementation.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan(plan), Config: tfsdk.Config(plan)}, &resp)
					diagnostics = resp.Diagnostics
					assert.True(t, resp.State.Raw.IsNull())
				case "update":
					resp := resource.UpdateResponse{State: state, Identity: identity}
					implementation.Update(ctx, resource.UpdateRequest{State: state, Plan: tfsdk.Plan(plan), Config: tfsdk.Config(plan)}, &resp)
					diagnostics = resp.Diagnostics
					assert.True(t, state.Raw.Equal(resp.State.Raw))
				case "read":
					resp := resource.ReadResponse{State: state, Identity: identity}
					implementation.Read(ctx, resource.ReadRequest{State: state}, &resp)
					diagnostics = resp.Diagnostics
					assert.True(t, state.Raw.Equal(resp.State.Raw))
				case "delete":
					resp := resource.DeleteResponse{State: state, Identity: identity}
					implementation.Delete(ctx, resource.DeleteRequest{State: state}, &resp)
					diagnostics = resp.Diagnostics
					assert.True(t, state.Raw.Equal(resp.State.Raw))
				}

				require.True(t, diagnostics.HasError(), diagnostics)
				assert.True(t, identityBefore.Equal(identity.Raw))
				assert.EqualValues(t, 1, count.Load(), "no mutation replay or recovery GET")
				assert.NotContains(t, logs.String(), "upstream detail")

				assert.NotContains(t, logs.String(), webhookSigningSecretTestValue)
				assert.NotContains(t, logs.String(), webhookSigningSecretTestUpdatedValue)

				hasRecovery := false

				for _, diagnostic := range diagnostics {
					message := diagnostic.Summary() + "\n" + diagnostic.Detail()
					assert.NotContains(t, message, webhookSigningSecretTestValue)
					assert.NotContains(t, message, webhookSigningSecretTestUpdatedValue)

					hasRecovery = hasRecovery || strings.Contains(diagnostic.Detail(), strings.TrimSpace(recovery))
				}

				assert.Equal(t, operation != "read", hasRecovery, "mutation recovery guidance")

				if test.wantDetail != nil {
					assert.Equal(t, test.wantDetail[operation], diagnostics[0].Detail())
				}
			})
		}
	}
}

func TestWebhookSigningSecretNotFoundLifecycle(t *testing.T) {
	t.Parallel()

	for _, parent := range []string{"Space", "WebhookSigningSecret"} {
		t.Run(parent, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "NotFound"}, "message": parent + " not found"}))
			}))
			t.Cleanup(server.Close)
			implementation := webhookSigningSecretTestClient(t, server)
			state, identity := webhookSigningSecretTestState(t, types.StringValue(webhookSigningSecretTestValue))
			read := resource.ReadResponse{State: state, Identity: identity}
			implementation.Read(t.Context(), resource.ReadRequest{State: state}, &read)
			require.Empty(t, read.Diagnostics)
			assert.True(t, read.State.Raw.IsNull())
			deleted := resource.DeleteResponse{State: state, Identity: identity}
			implementation.Delete(t.Context(), resource.DeleteRequest{State: state}, &deleted)
			require.Empty(t, deleted.Diagnostics)

			created := resource.CreateResponse{State: tfsdk.State{Schema: state.Schema}, Identity: identity}
			implementation.Create(t.Context(), resource.CreateRequest{Plan: tfsdk.Plan(state), Config: tfsdk.Config(state)}, &created)
			require.True(t, created.Diagnostics.HasError())
		})
	}
}

func TestWebhookSigningSecretValueValidationAndRequestBoundary(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		value                     types.String
		configError, requestError bool
	}{
		"valid":   {types.StringValue(webhookSigningSecretTestValue), false, false},
		"null":    {types.StringNull(), false, true},
		"unknown": {types.StringUnknown(), false, true},
		"empty":   {types.StringValue(""), true, true},
		"short":   {types.StringValue(strings.Repeat("x", 63)), true, true},
		"long":    {types.StringValue(strings.Repeat("x", 65)), true, true},
		"invalid": {types.StringValue(strings.Repeat("!", 64)), true, true},
		"unicode": {types.StringValue(strings.Repeat("é", 64)), true, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var validated validator.StringResponse
			webhookSigningSecretValueValidator{}.ValidateString(t.Context(), validator.StringRequest{ConfigValue: test.value, Path: path.Root("value")}, &validated)
			assert.Equal(t, test.configError, validated.Diagnostics.HasError())
			model := WebhookSigningSecretModel{Value: test.value}
			request, diags := model.ToWebhookSigningSecretRequest(t.Context(), path.Empty())
			assert.Equal(t, test.requestError, diags.HasError())

			if !test.requestError {
				assert.Equal(t, webhookSigningSecretTestValue, request.Value)

				return
			}
			// Direct lifecycle invocation bypasses configuration validation.
			var requests atomic.Int64

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				w.WriteHeader(http.StatusInternalServerError)
			}))
			t.Cleanup(server.Close)
			state, identity := webhookSigningSecretTestState(t, test.value)
			resp := resource.CreateResponse{State: tfsdk.State{Schema: state.Schema}, Identity: identity}
			webhookSigningSecretTestClient(t, server).Create(t.Context(), resource.CreateRequest{Plan: tfsdk.Plan(state), Config: tfsdk.Config(state)}, &resp)
			assert.True(t, resp.Diagnostics.HasError())
			assert.Zero(t, requests.Load())
		})
	}
}

var errWebhookSigningSecretTransport = errors.New("transport failed")

func TestWebhookSigningSecretTransportFailureAndCancellation(t *testing.T) {
	t.Parallel()

	for _, operation := range []string{"put", "delete"} {
		for _, failure := range []error{errWebhookSigningSecretTransport, context.Canceled, context.DeadlineExceeded} {
			t.Run(operation+"/"+failure.Error(), func(t *testing.T) {
				t.Parallel()

				var count atomic.Int64

				client, err := cm.NewClient("https://contentful.invalid", cm.NewAccessTokenSecuritySource("test"), cm.WithClient(newContentfulHTTPClient(&http.Client{Transport: contentfulRetryTestRoundTripper(func(req *http.Request) (*http.Response, error) {
					count.Add(1)

					deadline, ok := req.Context().Deadline()
					assert.True(t, ok)
					assert.LessOrEqual(t, time.Until(deadline), 2*time.Minute)

					return nil, fmt.Errorf("%w: %s", failure, webhookSigningSecretTestValue)
				})})))
				require.NoError(t, err)

				implementation := &webhookSigningSecretResource{providerData: ContentfulProviderData{client: client}}
				state, identity := webhookSigningSecretTestState(t, types.StringValue(webhookSigningSecretTestValue))

				var diags diag.Diagnostics

				if operation == "put" {
					resp := resource.CreateResponse{State: tfsdk.State{Schema: state.Schema}, Identity: identity}
					implementation.Create(t.Context(), resource.CreateRequest{Plan: tfsdk.Plan(state), Config: tfsdk.Config(state)}, &resp)
					diags = resp.Diagnostics
				} else {
					resp := resource.DeleteResponse{State: state, Identity: identity}
					implementation.Delete(t.Context(), resource.DeleteRequest{State: state}, &resp)
					diags = resp.Diagnostics
				}

				require.True(t, diags.HasError())
				assert.EqualValues(t, 1, count.Load())

				for _, d := range diags {
					assert.Contains(t, d.Detail(), failure.Error())
					assert.Contains(t, d.Detail(), "***")
					assert.NotContains(t, d.Detail(), webhookSigningSecretTestValue)
				}
			})
		}
	}
}

func TestWebhookSigningSecretRedactedMetadataIsOpaque(t *testing.T) {
	t.Parallel()

	for _, redacted := range []string{"", "opaque", "+/=_-", webhookSigningSecretTestValue} {
		var response cm.WebhookSigningSecret
		require.NoError(t, json.Unmarshal([]byte(webhookSigningSecretTestResponse), &response))
		response.RedactedValue = redacted
		model, diags := NewWebhookSigningSecretResourceModelFromResponse(response, "space", types.StringValue(webhookSigningSecretTestUpdatedValue))
		require.Empty(t, diags)
		assert.Equal(t, webhookSigningSecretTestUpdatedValue, model.Value.ValueString())
	}
}

func TestWebhookSigningSecretRejectsUnresolvedScopeBeforeHTTP(t *testing.T) {
	t.Parallel()

	for _, spaceID := range []types.String{types.StringNull(), types.StringUnknown(), types.StringValue("")} {
		var count atomic.Int64

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			count.Add(1)
			w.WriteHeader(http.StatusBadRequest)
		}))
		t.Cleanup(server.Close)
		state, identity := webhookSigningSecretTestState(t, types.StringValue(webhookSigningSecretTestValue))
		require.Empty(t, state.SetAttribute(t.Context(), path.Root("space_id"), spaceID))
		implementation := webhookSigningSecretTestClient(t, server)
		resp := resource.CreateResponse{State: tfsdk.State{Schema: state.Schema}, Identity: identity}
		implementation.Create(t.Context(), resource.CreateRequest{Plan: tfsdk.Plan(state), Config: tfsdk.Config(state)}, &resp)
		require.True(t, resp.Diagnostics.HasError())
		assert.Zero(t, count.Load())

		read := resource.ReadResponse{State: state, Identity: identity}
		implementation.Read(t.Context(), resource.ReadRequest{State: state}, &read)
		require.True(t, read.Diagnostics.HasError())
		assert.True(t, state.Raw.Equal(read.State.Raw))
		assert.Zero(t, count.Load())

		deleted := resource.DeleteResponse{State: state, Identity: identity}
		implementation.Delete(t.Context(), resource.DeleteRequest{State: state}, &deleted)
		require.True(t, deleted.Diagnostics.HasError())
		assert.True(t, state.Raw.Equal(deleted.State.Raw))
		assert.Zero(t, count.Load())
	}
}

func TestWebhookSigningSecretMutationsRetryRateLimit(t *testing.T) {
	t.Parallel()

	for _, method := range []string{
		http.MethodPut,
		http.MethodDelete,
	} {
		t.Run(method, func(t *testing.T) {
			t.Parallel()

			var bodies []string

			httpClient, retryClient := contentfulRetryTestClient(t, &http.Client{
				Transport: contentfulRetryTestRoundTripper(func(request *http.Request) (*http.Response, error) {
					assert.Equal(t, method, request.Method)
					assert.Equal(t, "/spaces/space/webhook_settings/signing_secret", request.URL.Path)
					assert.Empty(t, request.Header.Values("X-Contentful-Version"))

					var body []byte

					if request.Body != nil {
						var err error

						body, err = io.ReadAll(request.Body)
						require.NoError(t, err)
					}

					bodies = append(bodies, string(body))

					status := http.StatusOK
					if method == http.MethodDelete {
						status = http.StatusNoContent
					}

					if len(bodies) == 1 {
						status = http.StatusTooManyRequests
					}

					response := contentfulRetryTestResponse(request, status)
					response.Header.Set("Content-Type", "application/json")

					responseBody := webhookSigningSecretTestResponse
					if status == http.StatusTooManyRequests {
						responseBody = testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "RateLimitExceeded"}, "message": "rate limited"})
					}

					response.Body = io.NopCloser(strings.NewReader(responseBody))

					return response, nil
				}),
			})
			removeContentfulRetryTestDelay(retryClient)

			client, err := cm.NewClient("https://contentful.invalid", cm.NewAccessTokenSecuritySource("test"), cm.WithClient(httpClient))
			require.NoError(t, err)

			implementation := &webhookSigningSecretResource{
				providerData: ContentfulProviderData{
					client: client,
				},
			}

			state, identity := webhookSigningSecretTestState(t, types.StringValue(webhookSigningSecretTestValue))
			if method == http.MethodPut {
				response := resource.CreateResponse{
					State: tfsdk.State{
						Schema: state.Schema,
					},
					Identity: identity,
				}
				implementation.Create(t.Context(), resource.CreateRequest{
					Plan:   tfsdk.Plan(state),
					Config: tfsdk.Config(state),
				}, &response)
				require.False(t, response.Diagnostics.HasError(), response.Diagnostics)

				var created WebhookSigningSecretModel
				require.Empty(t, response.State.Get(t.Context(), &created))
				assert.Equal(t, webhookSigningSecretTestValue, created.Value.ValueString())
			} else {
				response := resource.DeleteResponse{
					State:    state,
					Identity: identity,
				}
				implementation.Delete(t.Context(), resource.DeleteRequest{
					State: state,
				}, &response)
				require.False(t, response.Diagnostics.HasError(), response.Diagnostics)
			}

			require.Len(t, bodies, 2)

			if method == http.MethodPut {
				assert.JSONEq(t, testJSON(map[string]any{
					"value": webhookSigningSecretTestValue,
				}), bodies[0])
			} else {
				assert.Empty(t, bodies[0])
			}

			assert.Equal(t, bodies[0], bodies[1])
		})
	}
}

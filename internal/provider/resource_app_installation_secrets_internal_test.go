package provider

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Directly exercise Update so Terraform's independent refresh calls cannot be
// mistaken for provider recovery reads after an uncertain mutation result.
func TestAppInstallationSecretsUnsuccessfulUpdate(t *testing.T) {
	t.Parallel()

	type observation struct {
		method, path, body string
		err                error
	}

	var (
		requestMutex sync.Mutex
		requests     []observation
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)

		requestMutex.Lock()

		requests = append(requests, observation{method: r.Method, path: r.URL.Path, body: string(body), err: err})
		requestMutex.Unlock()
		// The complete request was received, but the response fails.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "ServerError"}, "message": "Synthetic failure after receiving request"}))
	}))
	t.Cleanup(server.Close)
	client, err := cm.NewClient(server.URL, cm.NewAccessTokenSecuritySource("test-token"))
	require.NoError(t, err)

	implementation := appInstallationResource{providerData: ContentfulProviderData{client: client}}
	state := tfsdk.State(appInstallationTestPlan(t, map[string]string{"secret": `"previous"`, "visible": `"one"`}))
	plan := appInstallationTestPlan(t, map[string]string{"secret": `"next"`, "visible": `"two"`})
	identitySchema := resourceIdentitySchema(appInstallationIdentityAttributeNames())
	identityRaw, err := tftypes.ValueFromJSONWithOpts([]byte(testJSON(map[string]any{"space_id": "space", "environment_id": "master", "app_definition_id": "app"})), identitySchema.Type().TerraformType(t.Context()), tftypes.ValueFromJSONOpts{})
	require.NoError(t, err)

	identity := &tfsdk.ResourceIdentity{Schema: identitySchema, Raw: identityRaw}
	identityBefore := identity.Raw.Copy()
	response := resource.UpdateResponse{State: state, Identity: identity}
	implementation.Update(t.Context(), resource.UpdateRequest{Plan: plan, State: state}, &response)
	require.True(t, response.Diagnostics.HasError())
	require.Len(t, response.Diagnostics, 1)
	assert.Equal(t, "Failed to update app installation", response.Diagnostics[0].Summary())
	assert.Equal(t, "Contentful returned HTTP 500. Check the installation before retrying the operation.", response.Diagnostics[0].Detail())
	assert.True(t, state.Raw.Equal(response.State.Raw))
	assert.True(t, identityBefore.Equal(response.Identity.Raw))
	requestMutex.Lock()
	defer requestMutex.Unlock()

	require.Len(t, requests, 1)
	observed := requests[0]
	require.NoError(t, observed.err)
	assert.Equal(t, http.MethodPut, observed.method)
	assert.Equal(t, "/spaces/space/environments/master/app_installations/app", observed.path)

	var stored map[string]any
	require.NoError(t, json.Unmarshal([]byte(observed.body), &stored))
	assert.Equal(t, map[string]any{"parameters": map[string]any{"secret": "next", "visible": "two"}}, stored)
}

func TestAppInstallationMutationRejectsContradictoryParameters(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		returned any
		summary  string
	}{
		{name: "invalid parameter object", returned: []string{"private-value"}, summary: "Invalid installation parameters"},
		{name: "readable secret", returned: map[string]any{"secret": "different", "visible": "one"}},
		{name: "readable ordinary", returned: map[string]any{"secret": "*****", "visible": "different"}},
		{name: "missing ordinary key", returned: map[string]any{"secret": "*****"}},
		{name: "missing secret key", returned: map[string]any{"visible": "one"}},
		{name: "null parameters"},
		{name: "added key", returned: map[string]any{"secret": "*****", "visible": "one", "added": true}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			plan := appInstallationTestPlan(t, map[string]string{"secret": `"alpha"`, "visible": `"one"`})

			var model AppInstallationModel
			require.Empty(t, plan.Get(t.Context(), &model))

			schema := resourceIdentitySchema(appInstallationIdentityAttributeNames())
			identity := tfsdk.ResourceIdentity{Schema: schema, Raw: tftypes.NewValue(schema.Type().TerraformType(t.Context()), nil)}
			state := tfsdk.State{Schema: plan.Schema}
			endpoint := cm.PutAppInstallationParams{SpaceID: "space", EnvironmentID: "master", AppDefinitionID: "app"}
			response := cm.AppInstallation{Sys: cm.NewAppInstallationSys("space", "master", "app"), Parameters: []byte(testJSON(test.returned))}
			diags := setAppInstallationMutationState(t.Context(), &identity, &state, endpoint, model, response)
			require.Len(t, diags.Errors(), 1)

			summary := test.summary
			if summary == "" {
				summary = "Contentful returned different App Installation parameters"
			}

			assert.Equal(t, summary, diags.Errors()[0].Summary())
			assert.Contains(t, diags.Errors()[0].Detail(), "Review the installation before applying again.")
		})
	}
}

func TestAppInstallationResponseErrors(t *testing.T) {
	t.Parallel()

	const marker = "private-installation-value"

	for _, test := range []struct {
		name, sysType, id, detail string
		putHint                   string
		mutationHint              string
		errors                    any
		status                    int
		absent                    bool
	}{
		{
			name: "missing required parameter", status: 422, sysType: "Error", id: "ValidationFailed",
			errors:  []any{map[string]any{"name": "required", "path": []string{"parameters", marker}}},
			detail:  "Contentful returned HTTP 422. ValidationFailed.",
			putHint: " A required installation parameter is missing. Check required parameters, IDs and JSON types against the App Definition.",
		},
		{
			name: "parameter validation", status: 422, sysType: "Error", id: "ValidationFailed",
			errors: []any{
				map[string]any{"name": "required", "path": []string{"parameters", marker}, "details": map[string]string{"private": marker}},
				map[string]any{"name": "type", "path": []string{"parameters", "secret"}, "value": marker},
				map[string]any{"name": "type", "path": []string{"parameters", marker}},
				map[string]any{"name": "unexpected", "path": []string{"parameters", marker}},
			},
			detail:  "Contentful returned HTTP 422. ValidationFailed.",
			putHint: " A required installation parameter is missing. An installation parameter has the wrong JSON type. An installation parameter is undeclared. Check required parameters, IDs and JSON types against the App Definition.",
		},
		{
			name: "object type", status: 422, sysType: "Error", id: "ValidationFailed",
			errors:  []any{map[string]any{"name": "type", "path": []string{"parameters"}}},
			detail:  "Contentful returned HTTP 422. ValidationFailed.",
			putHint: " Contentful expected a JSON object for parameters.",
		},
		{
			name: "unrecognized validation", status: 422, sysType: "Error", id: "ValidationFailed",
			errors: []any{
				map[string]any{"name": "required", "path": []string{marker, "key"}},
				map[string]any{"name": "type", "path": []any{"parameters", 0}},
				map[string]any{"name": marker, "path": []string{"parameters", marker}},
			},
			detail:  "Contentful returned HTTP 422. ValidationFailed.",
			putHint: " Check required parameters, IDs and JSON types against the App Definition.",
		},
		{name: "text validation", status: 422, sysType: "Error", id: "ValidationFailed", errors: marker, detail: "Contentful returned HTTP 422. ValidationFailed.", putHint: " Check required parameters, IDs and JSON types against the App Definition."},
		{name: "unauthorized", status: 401, sysType: "Error", id: marker, detail: "Contentful returned HTTP 401. Check the provider access token."},
		{name: "unknown ID", status: 403, sysType: "Error", id: marker, detail: "Contentful returned HTTP 403. Check access to the space and environment."},
		{name: "not found", status: 404, sysType: "Error", id: "NotFound", detail: "Contentful returned HTTP 404. NotFound.", absent: true},
		{name: "invalid success", status: 200, sysType: marker, id: marker, detail: "Contentful returned HTTP 200. The provider could not read the response.", mutationHint: " Check the installation before retrying the operation."},
		{name: "malformed not found", status: 404, sysType: marker, id: "NotFound", detail: "Contentful returned HTTP 404. The provider could not read the response."},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			body := testJSON(map[string]any{
				"sys":     map[string]string{"type": test.sysType, "id": test.id},
				"message": marker,
				"details": map[string]any{"errors": test.errors},
			})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.status)
				_, _ = io.WriteString(w, body)
			}))
			t.Cleanup(server.Close)
			client, err := cm.NewClient(server.URL, cm.NewAccessTokenSecuritySource("test-token"))
			require.NoError(t, err)

			installation := appInstallationResource{providerData: ContentfulProviderData{client: client}}
			plan := appInstallationTestPlan(t, map[string]string{"secret": testJSON(marker)})
			state := tfsdk.State(appInstallationTestPlan(t, map[string]string{"secret": `"previous"`}))

			var logs bytes.Buffer

			ctx := tflogtest.RootLogger(t.Context(), &logs)
			check := func(operation, summary, detail string, diags diag.Diagnostics, warning bool) {
				t.Helper()
				require.Len(t, diags, 1)
				assert.Equal(t, !warning, diags.HasError())
				assert.Equal(t, summary, diags[0].Summary())
				assert.Equal(t, detail, diags[0].Detail())
				assert.Contains(t, logs.String(), "app_installation."+operation)
				assert.NotContains(t, logs.String(), marker)
				logs.Reset()
			}

			mutationDetail := test.detail + test.mutationHint
			putDetail := mutationDetail + test.putHint

			create := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}}
			installation.Create(ctx, resource.CreateRequest{Plan: plan}, &create)
			check("create", "Failed to create app installation", putDetail, create.Diagnostics, false)

			update := resource.UpdateResponse{State: state}
			installation.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &update)
			check("update", "Failed to update app installation", putDetail, update.Diagnostics, false)
			assert.True(t, state.Raw.Equal(update.State.Raw))

			read := resource.ReadResponse{State: state}
			installation.Read(ctx, resource.ReadRequest{State: state}, &read)
			check("read", "Failed to read app installation", test.detail, read.Diagnostics, test.absent)

			if test.absent {
				assert.True(t, read.State.Raw.IsNull())
			} else {
				assert.True(t, state.Raw.Equal(read.State.Raw))
			}

			deletion := resource.DeleteResponse{State: state}
			installation.Delete(ctx, resource.DeleteRequest{State: state}, &deletion)

			if test.absent {
				check("delete", "App installation not found", mutationDetail, deletion.Diagnostics, true)
			} else {
				check("delete", "Failed to uninstall app", mutationDetail, deletion.Diagnostics, false)
			}
		})
	}
}

func TestAppInstallationTransportErrors(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "Contentful returned HTTP 200. The Contentful request exceeded its deadline. Check the installation before retrying the operation.",
		appInstallationErrorDetail(http.MethodPut, http.StatusOK, nil, context.DeadlineExceeded))

	for _, test := range []struct {
		cause  error
		detail string
	}{
		{cause: &net.DNSError{Name: "private-host"}, detail: "The Contentful request failed during DNS resolution."},
		{cause: &tls.CertificateVerificationError{Err: io.ErrUnexpectedEOF}, detail: "The Contentful request failed TLS certificate verification."},
		{cause: os.ErrDeadlineExceeded, detail: "The Contentful request timed out."},
		{cause: context.DeadlineExceeded, detail: "The Contentful request exceeded its deadline."},
		{cause: context.Canceled, detail: "The Contentful request was canceled."},
		{cause: io.ErrUnexpectedEOF, detail: "The provider received no HTTP response. Check the Contentful endpoint and network connection."},
	} {
		err := fmt.Errorf("private transport details: %w", test.cause)
		assert.Equal(t, test.detail, appInstallationErrorDetail(http.MethodGet, 0, nil, err))
	}
}

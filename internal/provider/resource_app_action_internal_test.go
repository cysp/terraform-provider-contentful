package provider

import (
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func appActionTestResource(t *testing.T, handler http.HandlerFunc) *appActionResource {
	t.Helper()

	return &appActionResource{providerData: ContentfulProviderData{client: testManagementClient(t, handler)}}
}

func appActionTestPlan(t *testing.T, model AppActionModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: AppActionResourceSchema(t.Context())}
	require.False(t, plan.Set(t.Context(), model).HasError())

	return plan
}

func appActionCreateRequest(t *testing.T) resource.CreateRequest {
	t.Helper()

	configured := appActionTestModel()
	configured.ID = types.StringNull()
	configured.AppActionID = types.StringNull()
	planned := configured
	planned.ID = types.StringUnknown()
	planned.AppActionID = types.StringUnknown()

	return resource.CreateRequest{
		Config: tfsdk.Config(appActionTestPlan(t, configured)),
		Plan:   appActionTestPlan(t, planned),
	}
}

func TestAppActionMutationsStopAfterUncertainFailureOrRedirect(t *testing.T) {
	t.Parallel()

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		for _, status := range []int{http.StatusTooManyRequests, http.StatusTemporaryRedirect, http.StatusInternalServerError} {
			t.Run(method+strconv.Itoa(status), func(t *testing.T) {
				t.Parallel()

				count := 0

				implementation := appActionTestResource(t, func(w http.ResponseWriter, r *http.Request) {
					count++

					assert.Equal(t, method, r.Method)
					assert.Empty(t, r.Header.Values("X-Contentful-Version"))
					w.Header().Set("Content-Type", "application/json")
					w.Header().Set("Location", "/redirect")
					w.Header().Set("X-Contentful-Ratelimit-Reset", "0")

					responseStatus := status
					if status == http.StatusTooManyRequests && count > 1 {
						responseStatus = http.StatusInternalServerError
					}

					w.WriteHeader(responseStatus)
					_, _ = w.Write([]byte(testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "Failure"}})))
				})
				previous := appActionTestModel()
				previous.Name = types.StringValue("Previous")
				state := tfsdk.State(appActionTestPlan(t, previous))

				switch method {
				case http.MethodPost:
					request := appActionCreateRequest(t)
					response := resource.CreateResponse{State: tfsdk.State{Schema: request.Plan.Schema}}
					implementation.Create(t.Context(), request, &response)
					errs := response.Diagnostics.Errors()
					require.Len(t, errs, 1)
					assert.Equal(t, "Failed to create app action", errs[0].Summary())
					assert.True(t, response.State.Raw.IsNull())
				case http.MethodPut:
					plan := appActionTestPlan(t, appActionTestModel())
					response := resource.UpdateResponse{State: state}
					implementation.Update(t.Context(), resource.UpdateRequest{Plan: plan, Config: tfsdk.Config(plan), State: state}, &response)
					errs := response.Diagnostics.Errors()
					require.Len(t, errs, 1)
					assert.Equal(t, "Failed to update app action", errs[0].Summary())
					assert.True(t, state.Raw.Equal(response.State.Raw))
				case http.MethodDelete:
					response := resource.DeleteResponse{State: state}
					implementation.Delete(t.Context(), resource.DeleteRequest{State: state}, &response)
					errs := response.Diagnostics.Errors()
					require.Len(t, errs, 1)
					assert.Equal(t, "Failed to delete app action", errs[0].Summary())
					assert.True(t, state.Raw.Equal(response.State.Raw))
				}

				expected := 1
				if status == http.StatusTooManyRequests {
					expected = 2
				}

				assert.Equal(t, expected, count)
			})
		}
	}
}

func TestAppActionDeleteNotFound(t *testing.T) {
	t.Parallel()

	deleted := deleteAppActionWithError(t, http.StatusNotFound, "NotFound")
	assert.Empty(t, deleted.Diagnostics)
}

func TestAppActionDeleteForbidden(t *testing.T) {
	t.Parallel()

	deleted := deleteAppActionWithError(t, http.StatusForbidden, "AccessDenied")
	errs := deleted.Diagnostics.Errors()
	require.Len(t, errs, 1)
	assert.Equal(t, "Failed to delete app action", errs[0].Summary())
	assert.Contains(t, errs[0].Detail(), "AccessDenied")
}

func appActionResourceWithResponse(t *testing.T, method, path string, status int, body string) *appActionResource {
	t.Helper()

	var requests []string

	implementation := appActionTestResource(t, func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, err := io.WriteString(w, body)
		assert.NoError(t, err)
	})
	t.Cleanup(func() {
		assert.Equal(t, []string{method + " " + path}, requests)
	})

	return implementation
}

func deleteAppActionWithError(t *testing.T, status int, errorID string) resource.DeleteResponse {
	t.Helper()

	body := testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": errorID}})
	implementation := appActionResourceWithResponse(t, http.MethodDelete, "/organizations/org/app_definitions/app/actions/action", status, body)
	state := tfsdk.State(appActionTestPlan(t, appActionTestModel()))
	deleted := resource.DeleteResponse{State: state}
	implementation.Delete(t.Context(), resource.DeleteRequest{State: state}, &deleted)

	return deleted
}

//nolint:forcetypeassert // Fixture mutations target independently defined object shapes.
func TestAppActionCreateRejectsUnaddressableID(t *testing.T) {
	t.Parallel()

	for name, actionID := range irregularDiscoveryIDs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			body := mutateTestJSON(actionDiscoveryFixture, func(document map[string]any) { document["sys"].(map[string]any)["id"] = actionID })
			implementation := appActionResourceWithResponse(t, http.MethodPost, "/organizations/org/app_definitions/app/actions", http.StatusCreated, body)
			request := appActionCreateRequest(t)
			response := resource.CreateResponse{State: tfsdk.State{Schema: request.Plan.Schema}}
			implementation.Create(t.Context(), request, &response)
			require.Len(t, response.Diagnostics, 1)
			require.True(t, response.Diagnostics.HasError())
			assert.Equal(t, "Invalid App Action response identity", response.Diagnostics[0].Summary())
			assert.True(t, response.State.Raw.IsNull())
		})
	}
}

func TestAppActionValidateConfigUnknownValues(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		alter func(*AppActionModel)
	}{
		{"category", func(model *AppActionModel) { model.Category = types.StringUnknown() }},
		{"parameters", func(model *AppActionModel) { model.Parameters = jsontypes.NewNormalizedUnknown() }},
		{"schema", func(model *AppActionModel) {
			model.Parameters = jsontypes.NewNormalizedNull()
			model.ParametersSchema = jsontypes.NewNormalizedUnknown()
		}},
		{"executor", func(model *AppActionModel) {
			model.Type = types.StringUnknown()
			model.URL = types.StringNull()
			model.FunctionID = types.StringUnknown()
		}},
		{"builtin parameters", func(model *AppActionModel) {
			model.Category = types.StringValue("Entries.v1.0")
			model.Parameters = jsontypes.NewNormalizedUnknown()
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := appActionTestModel()
			test.alter(&model)
			model.AppActionID = types.StringNull()
			request := resource.ValidateConfigRequest{Config: tfsdk.Config(appActionTestPlan(t, model))}
			response := resource.ValidateConfigResponse{}
			implementation := &appActionResource{}
			implementation.ValidateConfig(t.Context(), request, &response)
			assert.False(t, response.Diagnostics.HasError(), response.Diagnostics)
		})
	}
}

func TestAppActionUpdateRejectsBuiltinParameterChange(t *testing.T) {
	t.Parallel()

	implementation := appActionTestResource(t, func(http.ResponseWriter, *http.Request) {
		t.Error("invalid built-in parameters must not reach Contentful")
	})
	previous := appActionTestModel()
	previous.Category = types.StringValue("Entries.v1.0")
	previous.Parameters = jsontypes.NewNormalizedNull()
	model := previous
	model.Parameters = jsontypes.NewNormalizedValue(testJSON([]any{}))
	config := model
	config.Category = types.StringValue("Custom")
	state := tfsdk.State(appActionTestPlan(t, previous))
	request := resource.UpdateRequest{Plan: appActionTestPlan(t, model), Config: tfsdk.Config(appActionTestPlan(t, config)), State: state}
	response := resource.UpdateResponse{State: state}
	implementation.Update(t.Context(), request, &response)

	require.Len(t, response.Diagnostics, 1)
	assert.Equal(t, "Built-in App Action parameters are read-only", response.Diagnostics[0].Summary())
	assert.True(t, response.State.Raw.Equal(state.Raw))
}

func TestAppActionMutationsRetryRateLimit(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		method string
		path   string
		status int
	}{
		{method: http.MethodPost, path: "/organizations/org/app_definitions/app/actions", status: http.StatusCreated},
		{method: http.MethodPut, path: "/organizations/org/app_definitions/app/actions/action", status: http.StatusOK},
		{method: http.MethodDelete, path: "/organizations/org/app_definitions/app/actions/action", status: http.StatusNoContent},
	} {
		t.Run(test.method, func(t *testing.T) {
			t.Parallel()

			expectedBody := testJSON(map[string]any{
				"name":       "Action",
				"category":   "Custom",
				"type":       "endpoint",
				"url":        "https://example.invalid/action",
				"parameters": []any{},
			})

			var bodies []string

			implementation := appActionTestResource(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.method, r.Method)
				assert.Equal(t, test.path, r.URL.RequestURI())
				assert.Empty(t, r.Header.Values("X-Contentful-Version"))

				var data []byte

				if r.Body != nil {
					var err error

					data, err = io.ReadAll(r.Body)
					assert.NoError(t, err)
				}

				bodies = append(bodies, string(data))

				w.Header().Set("Content-Type", "application/json")

				if len(bodies) == 1 {
					w.Header().Set("X-Contentful-Ratelimit-Reset", "0")
					w.WriteHeader(http.StatusTooManyRequests)
					_, err := io.WriteString(w, testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "RateLimitExceeded"}, "message": "rate limited"}))
					assert.NoError(t, err)

					return
				}

				w.WriteHeader(test.status)

				if test.status != http.StatusNoContent {
					_, err := io.WriteString(w, actionDiscoveryFixture)
					assert.NoError(t, err)
				}
			})

			identitySchema := resourceIdentitySchema(appActionIdentityAttributeNames())
			identity := &tfsdk.ResourceIdentity{
				Schema: identitySchema,
				Raw:    tftypes.NewValue(identitySchema.Type().TerraformType(t.Context()), nil),
			}

			switch test.method {
			case http.MethodPost:
				request := appActionCreateRequest(t)
				response := resource.CreateResponse{State: tfsdk.State{Schema: request.Plan.Schema}, Identity: identity}
				implementation.Create(t.Context(), request, &response)
				require.False(t, response.Diagnostics.HasError(), response.Diagnostics)

				var created AppActionModel
				require.Empty(t, response.State.Get(t.Context(), &created))
				assert.Equal(t, "org/app/action", created.ID.ValueString())
				assert.Equal(t, "action", created.AppActionID.ValueString())
				assert.Equal(t, "Action", created.Name.ValueString())
			case http.MethodPut:
				previous := appActionTestModel()
				previous.Name = types.StringValue("Previous action")
				state := tfsdk.State(appActionTestPlan(t, previous))
				plan := appActionTestPlan(t, appActionTestModel())
				response := resource.UpdateResponse{State: state, Identity: identity}
				implementation.Update(t.Context(), resource.UpdateRequest{State: state, Plan: plan, Config: tfsdk.Config(plan)}, &response)
				require.False(t, response.Diagnostics.HasError(), response.Diagnostics)

				var updated AppActionModel
				require.Empty(t, response.State.Get(t.Context(), &updated))
				assert.Equal(t, "Action", updated.Name.ValueString())
			case http.MethodDelete:
				state := tfsdk.State(appActionTestPlan(t, appActionTestModel()))
				response := resource.DeleteResponse{State: state}
				implementation.Delete(t.Context(), resource.DeleteRequest{State: state}, &response)
				require.False(t, response.Diagnostics.HasError(), response.Diagnostics)
			}

			require.Len(t, bodies, 2)

			if test.method == http.MethodDelete {
				assert.Empty(t, bodies[0])
			} else {
				assert.JSONEq(t, expectedBody, bodies[0])
			}

			assert.Equal(t, bodies[0], bodies[1])
		})
	}
}

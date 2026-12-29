package provider_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type previewEnvironmentPlanCheckFunc func(context.Context, plancheck.CheckPlanRequest, *plancheck.CheckPlanResponse)

func (f previewEnvironmentPlanCheckFunc) CheckPlan(ctx context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	f(ctx, req, resp)
}

func previewEnvironmentResourceConfig(name, previewEnvironmentID string, contentTypeIDs ...string) string {
	var configurations strings.Builder
	for _, contentTypeID := range contentTypeIDs {
		fmt.Fprintf(&configurations, `
    %q = {
      url = %q
    }`, contentTypeID, "https://preview.example.invalid/"+contentTypeID+"/{entry.sys.id}")
	}

	selectedID := ""
	if previewEnvironmentID != "" {
		selectedID = fmt.Sprintf("  preview_environment_id = %q\n", previewEnvironmentID)
	}

	return fmt.Sprintf(`
resource "contentful_preview_environment" "test" {
  space_id = "0p38pssr0fi3"
  name     = %q
%s
  content_type_configurations = {%s
  }
}
`, name, selectedID, configurations.String())
}

func capturePreviewEnvironmentID(ids *[]string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith(
		"contentful_preview_environment.test",
		"preview_environment_id",
		func(value string) error {
			*ids = append(*ids, value)

			return nil
		},
	)
}

func registerLivePreviewEnvironmentCleanup(t *testing.T, ids *[]string) {
	t.Helper()

	if os.Getenv("TF_ACC") == "" || os.Getenv("TF_ACC_MOCKED") != "" {
		return
	}

	t.Cleanup(func() {
		if len(*ids) == 0 {
			return
		}

		err := cleanupPreviewEnvironments(context.WithoutCancel(t.Context()), livePreviewEnvironmentClient(t), *ids)
		require.NoError(t, err)
	})
}

var (
	errEmptyPreviewEnvironmentID = errors.New("empty preview environment ID during cleanup")
	errPreviewEnvironmentDelete  = errors.New("unexpected preview environment cleanup DELETE result")
)

func cleanupPreviewEnvironments(ctx context.Context, client *cm.Client, ids []string) error {
	var failures error

	seen := make(map[string]struct{}, len(ids))
	for _, previewEnvironmentID := range ids {
		if _, ok := seen[previewEnvironmentID]; ok {
			continue
		}

		seen[previewEnvironmentID] = struct{}{}

		if previewEnvironmentID == "" {
			failures = errors.Join(failures, errEmptyPreviewEnvironmentID)

			continue
		}

		// A failed deletion must not consume another platform's cleanup budget.
		attempt, cancel := context.WithTimeout(ctx, time.Minute)
		err := cleanupPreviewEnvironment(attempt, client, previewEnvironmentID)

		cancel()

		if err != nil {
			failures = errors.Join(failures, fmt.Errorf("cleanup of content preview platform %q: %w", previewEnvironmentID, err))
		}
	}

	return failures
}

func cleanupPreviewEnvironment(ctx context.Context, client *cm.Client, previewEnvironmentID string) error {
	const spaceID = "0p38pssr0fi3"

	response, err := client.DeletePreviewEnvironment(ctx, cm.DeletePreviewEnvironmentParams{
		SpaceID:              spaceID,
		PreviewEnvironmentID: previewEnvironmentID,
	})
	if err != nil {
		return fmt.Errorf("%w: %T", errPreviewEnvironmentDelete, err)
	}

	if _, deleted := response.(*cm.NoContent); !deleted {
		status, ok := response.(cm.StatusCodeResponse)
		if !ok || status.GetStatusCode() != http.StatusNotFound {
			return fmt.Errorf("%w: %s", errPreviewEnvironmentDelete, previewEnvironmentResult(response))
		}
	}

	return waitForPreviewEnvironmentDeletion(ctx, client, spaceID, previewEnvironmentID)
}

func previewEnvironmentResult(response any) string {
	switch result := response.(type) {
	case cm.StatusCodeResponse:
		return fmt.Sprintf("HTTP %d (%T)", result.GetStatusCode(), result)
	case *cm.PreviewEnvironment:
		return "HTTP 200 (PreviewEnvironment)"
	default:
		return fmt.Sprintf("%T", response)
	}
}

func waitForPreviewEnvironmentDeletion(ctx context.Context, client *cm.Client, spaceID, previewEnvironmentID string) error {
	last := "no completed request"

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for HTTP 404 (last GET: %s): %w", last, ctx.Err())
		case <-time.After(time.Second):
		}

		response, err := client.GetPreviewEnvironment(ctx, cm.GetPreviewEnvironmentParams{
			SpaceID:              spaceID,
			PreviewEnvironmentID: previewEnvironmentID,
		})
		if err != nil {
			if ctx.Err() == nil {
				last = fmt.Sprintf("request failed (%T)", err)
			}

			continue
		}

		if status, ok := response.(cm.StatusCodeResponse); ok && status.GetStatusCode() == http.StatusNotFound {
			return nil
		}

		last = previewEnvironmentResult(response)
	}
}

//nolint:paralleltest
func TestAccPreviewEnvironmentResourceLifecycle(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	name := "acctest_preview_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")
	configVariables := config.Variables{
		"space_id": config.StringVariable("0p38pssr0fi3"),
		"name":     config.StringVariable(name),
	}

	identity := statecheck.CompareValue(compare.ValuesSame())

	var cleanupIDs []string
	registerLivePreviewEnvironmentCleanup(t, &cleanupIDs)

	updatedConfig := config.StaticDirectory("testdata/TestAccPreviewEnvironmentResourceLifecycle/2")
	clearedConfig := config.StaticDirectory("testdata/TestAccPreviewEnvironmentResourceLifecycle/5")

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestStepDirectory(),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_preview_environment.test", plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity.AddStateValue("contentful_preview_environment.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("preview_environment_id"), knownvalue.StringRegexp(regexp.MustCompile(`(?s)^.+$`))),
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("description"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("content_type_configurations"), knownvalue.MapExact(map[string]knownvalue.Check{
						"page": knownvalue.ObjectExact(map[string]knownvalue.Check{
							"url": knownvalue.StringExact("https://preview.example.invalid/{env_id}/pages/{entry.sys.id}"),
						}),
					})),
				},
				Check: capturePreviewEnvironmentID(&cleanupIDs),
			},
			{
				ConfigDirectory: updatedConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_preview_environment.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity.AddStateValue("contentful_preview_environment.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("name"), knownvalue.StringExact(name+" updated")),
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("description"), knownvalue.StringExact("updated description")),
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("content_type_configurations"), knownvalue.MapExact(map[string]knownvalue.Check{
						"author": knownvalue.ObjectExact(map[string]knownvalue.Check{
							"url": knownvalue.StringExact("https://preview.example.invalid/{env_id}/authors/{entry.sys.id}"),
						}),
					})),
				},
				Check: capturePreviewEnvironmentID(&cleanupIDs),
			},
			{
				ConfigDirectory: updatedConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_preview_environment.test", plancheck.ResourceActionNoop),
					},
				},
			},
			{
				ConfigDirectory: config.TestStepDirectory(),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_preview_environment.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity.AddStateValue("contentful_preview_environment.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("content_type_configurations"), knownvalue.MapSizeExact(2)),
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("content_type_configurations").AtMapKey("page").AtMapKey("url"), knownvalue.StringExact("https://preview.example.invalid/{env_id}/pages/{entry.sys.id}?replacement=true")),
				},
				Check: capturePreviewEnvironmentID(&cleanupIDs),
			},
			{
				ConfigDirectory: clearedConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_preview_environment.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity.AddStateValue("contentful_preview_environment.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("content_type_configurations"), knownvalue.MapSizeExact(0)),
				},
			},
			{
				ConfigDirectory:   clearedConfig,
				ConfigVariables:   configVariables,
				ResourceName:      "contentful_preview_environment.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

//nolint:paralleltest
func TestAccPreviewEnvironmentResourceSelectedID(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	previewEnvironmentID := "acctest-preview-" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")
	cleanupIDs := []string{previewEnvironmentID}
	registerLivePreviewEnvironmentCleanup(t, &cleanupIDs)

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"space_id":               config.StringVariable("0p38pssr0fi3"),
					"name":                   config.StringVariable(previewEnvironmentID),
					"preview_environment_id": config.StringVariable(previewEnvironmentID),
					"include_page":           config.BoolVariable(true),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("preview_environment_id"), knownvalue.StringExact(previewEnvironmentID)),
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("content_type_configurations"), knownvalue.MapSizeExact(1)),
				},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"space_id":               config.StringVariable("0p38pssr0fi3"),
					"name":                   config.StringVariable(previewEnvironmentID + " updated"),
					"preview_environment_id": config.StringVariable(previewEnvironmentID),
					"include_page":           config.BoolVariable(false),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_preview_environment.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("content_type_configurations"), knownvalue.MapSizeExact(0)),
				},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"space_id":               config.StringVariable("0p38pssr0fi3"),
					"name":                   config.StringVariable(previewEnvironmentID + " updated"),
					"preview_environment_id": config.StringVariable(previewEnvironmentID),
					"include_page":           config.BoolVariable(false),
				},
				ResourceName:      "contentful_preview_environment.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

//nolint:paralleltest
func TestAccPreviewEnvironmentResourceRejectsEmptyContentTypeID(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      previewEnvironmentResourceConfig("Preview", "", ""),
				ExpectError: regexp.MustCompile(`content_type_configurations\[""\].*length must be at least 1`),
			},
		},
	})
}

func TestAccPreviewEnvironmentResourceMapOrderIsIgnored(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	resourceName := "acctest_preview_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")
	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: previewEnvironmentResourceConfig(resourceName, "", "page", "author"),
			},
			{
				Config: previewEnvironmentResourceConfig(resourceName, "", "author", "page"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_preview_environment.test", plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

//nolint:paralleltest
func TestAccPreviewEnvironmentResourceOutOfBandDeletionRecreates(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	resourceName := "acctest_preview_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")
	testConfig := previewEnvironmentResourceConfig(resourceName, "", "page")

	var cleanupIDs []string
	registerLivePreviewEnvironmentCleanup(t, &cleanupIDs)

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testConfig,
				Check:  capturePreviewEnvironmentID(&cleanupIDs),
			},
			{
				PreConfig: func() {
					require.Len(t, cleanupIDs, 1)
					require.NotEmpty(t, cleanupIDs[0])
					deletePreviewEnvironmentOutOfBand(t, server, "0p38pssr0fi3", cleanupIDs[0])
				},
				Config: testConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_preview_environment.test", plancheck.ResourceActionCreate),
					},
				},
				Check: capturePreviewEnvironmentID(&cleanupIDs),
			},
		},
	})
}

//nolint:paralleltest
func TestAccPreviewEnvironmentResourceStaleVersionConflict(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	previewEnvironmentID := "acctest-preview-" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")
	cleanupIDs := []string{previewEnvironmentID}
	registerLivePreviewEnvironmentCleanup(t, &cleanupIDs)
	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{Config: previewEnvironmentResourceConfig(previewEnvironmentID, previewEnvironmentID, "page")},
			{
				Config: previewEnvironmentResourceConfig(previewEnvironmentID+" updated", previewEnvironmentID, "page"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_preview_environment.test", plancheck.ResourceActionUpdate),
						previewEnvironmentPlanCheckFunc(func(ctx context.Context, _ plancheck.CheckPlanRequest, _ *plancheck.CheckPlanResponse) {
							incrementPreviewEnvironmentVersionOutOfBand(ctx, t, server, "0p38pssr0fi3", previewEnvironmentID)
						}),
					},
				},
				ExpectError: regexp.MustCompile(`(?s)Failed to update content preview platform.*Error: Conflict\b`),
			},
		},
	})
}

func deletePreviewEnvironmentOutOfBand(t *testing.T, server *cmt.Server, spaceID, previewEnvironmentID string) {
	t.Helper()

	if os.Getenv("TF_ACC_MOCKED") != "" {
		server.DeletePreviewEnvironment(spaceID, previewEnvironmentID)

		return
	}

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	client := livePreviewEnvironmentClient(t)
	response, err := client.DeletePreviewEnvironment(ctx, cm.DeletePreviewEnvironmentParams{
		SpaceID:              spaceID,
		PreviewEnvironmentID: previewEnvironmentID,
	})
	require.NoError(t, err)

	_, ok := response.(*cm.NoContent)
	require.True(t, ok, "unexpected out-of-band delete response: %T", response)

	require.NoError(t, waitForPreviewEnvironmentDeletion(ctx, client, spaceID, previewEnvironmentID), "out-of-band deletion of content preview platform %q", previewEnvironmentID)
}

func incrementPreviewEnvironmentVersionOutOfBand(ctx context.Context, t *testing.T, server *cmt.Server, spaceID, previewEnvironmentID string) {
	t.Helper()

	var client *cm.Client
	if os.Getenv("TF_ACC_MOCKED") != "" {
		client = newTestCMAClient(t, server)
	} else {
		client = livePreviewEnvironmentClient(t)
	}

	getResponse, err := client.GetPreviewEnvironment(ctx, cm.GetPreviewEnvironmentParams{
		SpaceID:              spaceID,
		PreviewEnvironmentID: previewEnvironmentID,
	})
	require.NoError(t, err)

	previewEnvironment, ok := getResponse.(*cm.PreviewEnvironment)
	require.True(t, ok, "unexpected out-of-band read response: %T", getResponse)

	updateResponse, err := client.PutPreviewEnvironment(ctx, &cm.PreviewEnvironmentData{
		Name:           previewEnvironment.Name + " out-of-band",
		Description:    previewEnvironment.Description,
		Configurations: []cm.PreviewEnvironmentConfigurationData{},
	}, cm.PutPreviewEnvironmentParams{
		SpaceID:              spaceID,
		PreviewEnvironmentID: previewEnvironmentID,
		XContentfulVersion:   previewEnvironment.Sys.Version,
	})
	require.NoError(t, err)

	updated, ok := updateResponse.(*cm.PreviewEnvironment)
	require.True(t, ok, "unexpected out-of-band update response: %T", updateResponse)
	require.Greater(t, updated.Sys.Version, previewEnvironment.Sys.Version)
}

func livePreviewEnvironmentClient(t *testing.T) *cm.Client {
	t.Helper()

	accessToken := os.Getenv("CONTENTFUL_MANAGEMENT_ACCESS_TOKEN")
	require.NotEmpty(t, accessToken, "CONTENTFUL_MANAGEMENT_ACCESS_TOKEN must be set for live acceptance tests")

	client, err := cm.NewClient(
		cm.DefaultServerURL,
		cm.NewAccessTokenSecuritySource(accessToken),
		cm.WithClient(cm.NewTransportClient(http.DefaultClient, "terraform-provider-contentful/acceptance-test")),
	)
	require.NoError(t, err)

	return client
}

func TestAccPreviewEnvironmentResourceGeneratedIDReplacement(t *testing.T) {
	t.Parallel()

	for _, createBeforeDestroy := range []bool{false, true} {
		t.Run(fmt.Sprintf("create_before_destroy=%t", createBeforeDestroy), func(t *testing.T) {
			t.Parallel()

			server := newTestCMAServer(t)
			server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

			configuration := fmt.Sprintf(`
resource "contentful_preview_environment" "test" {
  space_id = "0p38pssr0fi3"
  name = "Preview"
  content_type_configurations = {
    page = { url = "https://preview.invalid/page" }
  }
  lifecycle {
    create_before_destroy = %t
  }
}
`, createBeforeDestroy)

			action := plancheck.ResourceActionDestroyBeforeCreate
			if createBeforeDestroy {
				action = plancheck.ResourceActionCreateBeforeDestroy
			}

			var ids []string

			recorder := newCMARequestRecorder(t, server)
			testAccMockedResource(t, recorder, resource.TestCase{
				Steps: []resource.TestStep{
					{Config: configuration, Check: capturePreviewEnvironmentID(&ids)},
					{
						Config: configuration,
						Taint:  []string{"contentful_preview_environment.test"},
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction("contentful_preview_environment.test", action),
							plancheck.ExpectUnknownValue("contentful_preview_environment.test", tfjsonpath.New("preview_environment_id")),
							plancheck.ExpectUnknownValue("contentful_preview_environment.test", tfjsonpath.New("id")),
						}},
						Check: capturePreviewEnvironmentID(&ids),
					},
				},
			})
			require.Len(t, ids, 2)
			require.NotEqual(t, ids[0], ids[1])

			const collection = "/spaces/0p38pssr0fi3/preview_environments"

			expected := []string{"POST " + collection, "DELETE " + collection + "/" + ids[0], "POST " + collection, "DELETE " + collection + "/" + ids[1]}
			if createBeforeDestroy {
				expected[1], expected[2] = expected[2], expected[1]
			}

			writes := recorder.mutations()

			mutations := make([]string, len(writes))
			for i, request := range writes {
				mutations[i] = request.method + " " + request.path
			}

			assert.Equal(t, expected, mutations)
		})
	}
}

func TestAccPreviewEnvironmentResourceVersionedConfigurationDelta(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	handler := newCMARequestRecorder(t, server)

	createdConfig := previewEnvironmentResourceConfig("Preview", "preview", "page")
	renamedConfig := previewEnvironmentResourceConfig("Renamed", "preview", "page")
	changedURLConfig := strings.ReplaceAll(renamedConfig, "https://preview.example.invalid/page/{entry.sys.id}", "https://preview.invalid/changed")

	testAccMockedResource(t, handler, resource.TestCase{
		Steps: []resource.TestStep{
			{Config: createdConfig},
			{
				Config: renamedConfig,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("name"), knownvalue.StringExact("Renamed")),
				},
			},
			{
				Config: changedURLConfig,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("content_type_configurations"), knownvalue.MapExact(map[string]knownvalue.Check{
						"page": knownvalue.ObjectExact(map[string]knownvalue.Check{"url": knownvalue.StringExact("https://preview.invalid/changed")}),
					})),
				},
			},
			{
				Config: previewEnvironmentResourceConfig("Renamed", "preview"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_preview_environment.test", tfjsonpath.New("content_type_configurations"), knownvalue.MapExact(map[string]knownvalue.Check{})),
				},
			},
		},
	})

	writes := handler.mutations()

	mutations := make([]string, len(writes))
	for i, request := range writes {
		mutations[i] = request.method + " " + request.path + " version=" + request.version
	}

	require.Equal(t, []string{
		"PUT /spaces/0p38pssr0fi3/preview_environments/preview version=0",
		"PUT /spaces/0p38pssr0fi3/preview_environments/preview version=0",
		"PUT /spaces/0p38pssr0fi3/preview_environments/preview version=1",
		"PUT /spaces/0p38pssr0fi3/preview_environments/preview version=1",
		"DELETE /spaces/0p38pssr0fi3/preview_environments/preview version=",
	}, mutations)

	assert.JSONEq(t, testJSON(map[string]any{
		"name":        "Preview",
		"description": "",
		"configurations": []any{
			map[string]any{
				"entityType": "ContentType",
				"entityId":   "page",
				"url":        "https://preview.example.invalid/page/{entry.sys.id}",
				"enabled":    true,
			},
		},
	}), string(writes[0].body))
	assert.JSONEq(t, testJSON(map[string]any{"name": "Renamed", "description": "", "configurations": []any{}}), string(writes[1].body))
	assert.JSONEq(t, testJSON(map[string]any{
		"name":        "Renamed",
		"description": "",
		"configurations": []any{
			map[string]any{
				"entityType": "ContentType",
				"entityId":   "page",
				"url":        "https://preview.invalid/changed",
				"enabled":    true,
			},
		},
	}), string(writes[2].body))
	assert.JSONEq(t, testJSON(map[string]any{
		"name":        "Renamed",
		"description": "",
		"configurations": []any{
			map[string]any{
				"entityType": "ContentType",
				"entityId":   "page",
				"url":        "https://preview.invalid/changed",
				"enabled":    false,
			},
		},
	}), string(writes[3].body))
	assert.Empty(t, string(writes[4].body))
}

package provider_test

import (
	"maps"
	"net/http"
	"regexp"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

func TestAccTagResourceImport(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	server.SetTag("0p38pssr0fi3", "test", "example", cm.TagRequest{
		Sys: cm.TagRequestSys{
			Type:       cm.TagRequestSysTypeTag,
			Visibility: cm.NewOptString("private"),
		},
		Name: "Example",
	})

	configVariables := config.Variables{
		"space_id":       config.StringVariable("0p38pssr0fi3"),
		"environment_id": config.StringVariable("test"),
		"tag_id":         config.StringVariable("example"),
		"name":           config.StringVariable("Example"),
		"visibility":     config.StringVariable("private"),
	}

	tagConfig := config.StaticDirectory("testdata/tag_resource")

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory:    tagConfig,
				ConfigVariables:    configVariables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigDirectory:  tagConfig,
				ConfigVariables:  configVariables,
				ResourceName:     "contentful_tag.test",
				ImportState:      true,
				ImportStateId:    "0p38pssr0fi3/test/example",
				ImportStateCheck: testAccImportAttributes(map[string]string{"id": "0p38pssr0fi3/test/example", "space_id": "0p38pssr0fi3", "environment_id": "test", "tag_id": "example", "name": "Example", "visibility": "private"}),
			},
		},
	})
}

//nolint:paralleltest
func TestAccTagResourceImportNotFound(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"space_id":       config.StringVariable("0p38pssr0fi3"),
		"environment_id": config.StringVariable("test"),
		"tag_id":         config.StringVariable("nonexistent"),
		"name":           config.StringVariable("Missing"),
		"visibility":     config.StringVariable("private"),
	}

	tagConfig := config.StaticDirectory("testdata/tag_resource")

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory:    tagConfig,
				ConfigVariables:    configVariables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigDirectory: tagConfig,
				ConfigVariables: configVariables,
				ResourceName:    "contentful_tag.test",
				ImportState:     true,
				ImportStateId:   "0p38pssr0fi3/test/nonexistent",
				ExpectError:     regexp.MustCompile(`Cannot import non-existent remote object`),
			},
		},
	})
}

//nolint:paralleltest
func TestAccTagResourceCreateUpdate(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	tagID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"space_id":       config.StringVariable("0p38pssr0fi3"),
		"environment_id": config.StringVariable("test"),
		"tag_id":         config.StringVariable(tagID),
		"name":           config.StringVariable(tagID),
	}

	configVariables1 := maps.Clone(configVariables)

	configVariables2 := maps.Clone(configVariables)
	configVariables2["name"] = config.StringVariable(tagID + " (updated)")

	configVariables3 := maps.Clone(configVariables)
	configVariables3["visibility"] = config.StringVariable("public")

	tagConfig := config.StaticDirectory("testdata/tag_resource")

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: tagConfig,
				ConfigVariables: configVariables1,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_tag.test", tfjsonpath.New("name"), knownvalue.StringExact(tagID)),
					statecheck.ExpectKnownValue("contentful_tag.test", tfjsonpath.New("visibility"), knownvalue.StringExact("private")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_tag.test", plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ConfigDirectory: tagConfig,
				ConfigVariables: configVariables2,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_tag.test", tfjsonpath.New("name"), knownvalue.StringExact(tagID+" (updated)")),
					statecheck.ExpectKnownValue("contentful_tag.test", tfjsonpath.New("visibility"), knownvalue.StringExact("private")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_tag.test", plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ConfigDirectory: tagConfig,
				ConfigVariables: configVariables3,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_tag.test", tfjsonpath.New("name"), knownvalue.StringExact(tagID)),
					statecheck.ExpectKnownValue("contentful_tag.test", tfjsonpath.New("visibility"), knownvalue.StringExact("public")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_tag.test", plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

func TestAccTagResourceTimeoutOnlyUpdatePreservesConcurrentRename(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "master")
	requests := &taxonomyRequestBodyRecorder{next: server}

	const address = "contentful_tag.test"

	testAccMockedResource(t, requests, resource.TestCase{Steps: []resource.TestStep{
		{ConfigDirectory: config.TestNameDirectory()},
		{
			ConfigDirectory: config.TestNameDirectory(),
			ConfigVariables: config.Variables{"timeouts": config.ObjectVariable(map[string]config.Variable{"update": config.StringVariable("3m")})},
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
					afterPlan(func() {
						requests.reset()

						result, err := server.Handler().PutTag(t.Context(), &cm.TagRequest{Name: "external", Sys: cm.TagRequestSys{Type: cm.TagRequestSysTypeTag}}, cm.PutTagParams{
							SpaceID: "space", EnvironmentID: "master", TagID: "tag", XContentfulVersion: cm.NewOptInt(1),
						})
						require.NoError(t, err)
						require.IsType(t, &cm.TagStatusCode{}, result)
					}),
				},
				PostApplyPostRefresh: []plancheck.PlanCheck{
					testAccPriorState{check: statecheck.ExpectKnownValue(address, tfjsonpath.New("name"), knownvalue.StringExact("external"))},
				},
			},
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(address, tfjsonpath.New("timeouts").AtMapKey("update"), knownvalue.StringExact("3m")),
			},
			ExpectNonEmptyPlan: true, // The next plan corrects the external rename.
			PostApplyFunc:      func() { require.Empty(t, requests.matchingRequests(http.MethodPut, "")) },
		},
		{
			ConfigDirectory: config.TestNameDirectory(),
			PostApplyFunc: func() {
				puts := requests.matchingRequests(http.MethodPut, "")
				require.Len(t, puts, 1)
				require.Equal(t, "2", puts[0].version)
			},
		},
	}})
}

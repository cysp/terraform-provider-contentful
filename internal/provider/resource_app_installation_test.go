package provider_test

import (
	"maps"
	"regexp"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

//nolint:paralleltest
func TestAccAppInstallationResourceImport(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	server.SetAppDefinition("organization-id", "1WkQ2J9LERPtbMTdUfSHka", cm.AppDefinitionData{
		Name: "Test App",
	})

	configVariables := config.Variables{
		"space_id":          config.StringVariable("0p38pssr0fi3"),
		"environment_id":    config.StringVariable("master"),
		"app_definition_id": config.StringVariable("1WkQ2J9LERPtbMTdUfSHka"),
	}

	minimalConfig := config.StaticDirectory("testdata/app_installation_resource/minimal")

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: minimalConfig,
				ConfigVariables: configVariables,
			},
			{
				ConfigDirectory:   minimalConfig,
				ConfigVariables:   configVariables,
				ResourceName:      "contentful_app_installation.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: minimalConfig,
				ConfigVariables: configVariables,
				ResourceName:    "contentful_app_installation.test",
				ImportState:     true,
				ImportStateId:   "a",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
			{
				ConfigDirectory: minimalConfig,
				ConfigVariables: configVariables,
				ResourceName:    "contentful_app_installation.test",
				ImportState:     true,
				ImportStateId:   "a/b",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
			{
				ConfigDirectory: minimalConfig,
				ConfigVariables: configVariables,
				ResourceName:    "contentful_app_installation.test",
				ImportState:     true,
				ImportStateId:   "a/b/c/d",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
		},
	})
}

//nolint:paralleltest
func TestAccAppInstallationResourceImportNotFound(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"space_id":          config.StringVariable("0p38pssr0fi3"),
		"environment_id":    config.StringVariable("test"),
		"app_definition_id": config.StringVariable("nonexistent"),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/app_installation_resource/minimal"),
				ConfigVariables: configVariables,
				ResourceName:    "contentful_app_installation.test",
				ImportState:     true,
				ImportStateId:   "0p38pssr0fi3/test/nonexistent",
				ExpectError:     regexp.MustCompile(`Cannot import non-existent remote object`),
			},
		},
	})
}

//nolint:paralleltest
func TestAccAppInstallationResourceCreateNotFound(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"space_id":          config.StringVariable("0p38pssr0fi3"),
		"environment_id":    config.StringVariable("master"),
		"app_definition_id": config.StringVariable("nonexistent"),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/app_installation_resource/minimal"),
				ConfigVariables: configVariables,
				ExpectError:     regexp.MustCompile(`Failed to create app installation`),
			},
		},
	})
}

//nolint:paralleltest
func TestAccAppInstallationResourceUpdate(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	server.SetAppDefinition("organization-id", "1WkQ2J9LERPtbMTdUfSHka", cm.AppDefinitionData{
		Name: "Test App",
	})

	configVariables := config.Variables{
		"space_id":          config.StringVariable("0p38pssr0fi3"),
		"environment_id":    config.StringVariable("master"),
		"app_definition_id": config.StringVariable("1WkQ2J9LERPtbMTdUfSHka"),
	}

	stepVariables1 := maps.Clone(configVariables)

	stepVariables2 := maps.Clone(configVariables)
	stepVariables2["parameters"] = config.MapVariable(map[string]config.Variable{"foo": config.StringVariable(`"bar"`)})

	stepVariables3 := maps.Clone(configVariables)

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: stepVariables1,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_app_installation.test", tfjsonpath.New("id"), knownvalue.StringExact("0p38pssr0fi3/master/1WkQ2J9LERPtbMTdUfSHka")),
					statecheck.ExpectKnownValue("contentful_app_installation.test", tfjsonpath.New("parameters"), knownvalue.Null()),
				},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: stepVariables2,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_app_installation.test", tfjsonpath.New("id"), knownvalue.StringExact("0p38pssr0fi3/master/1WkQ2J9LERPtbMTdUfSHka")),
					statecheck.ExpectKnownValue("contentful_app_installation.test", tfjsonpath.New("parameters"), knownvalue.MapExact(map[string]knownvalue.Check{"foo": knownvalue.StringExact(`"bar"`)})),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_app_installation.test", plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: stepVariables3,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_app_installation.test", tfjsonpath.New("id"), knownvalue.StringExact("0p38pssr0fi3/master/1WkQ2J9LERPtbMTdUfSHka")),
					statecheck.ExpectKnownValue("contentful_app_installation.test", tfjsonpath.New("parameters"), knownvalue.Null()),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_app_installation.test", plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

//nolint:paralleltest
func TestAccAppInstallationResourceDeleted(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	server.SetAppDefinition("organization-id", "1WkQ2J9LERPtbMTdUfSHka", cm.AppDefinitionData{
		Name: "Test App",
	})

	configVariables := config.Variables{
		"space_id":          config.StringVariable("0p38pssr0fi3"),
		"environment_id":    config.StringVariable("master"),
		"app_definition_id": config.StringVariable("1WkQ2J9LERPtbMTdUfSHka"),
	}

	minimalConfig := config.StaticDirectory("testdata/app_installation_resource/minimal")

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: minimalConfig,
				ConfigVariables: configVariables,
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/app_installation_resource/import_duplicate"),
				ConfigVariables: configVariables,
			},
			{
				ConfigDirectory:    minimalConfig,
				ConfigVariables:    configVariables,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_app_installation.test", plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

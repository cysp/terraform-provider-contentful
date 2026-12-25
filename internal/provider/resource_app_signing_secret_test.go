package provider_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	testAppSigningSecretImportPath   = "/organizations/organization-id/app_definitions/app-definition-id/signing_secret"
	testAppSigningSecretValue        = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaAb09+/=_-"
	testAppSigningSecretUpdatedValue = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbZy87-/=_+"
	testAppSigningSecretRemoteValue  = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccQr65+=_/-"
)

func TestAccAppSigningSecretResourceLifecycle(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.SetAppDefinition("organization-id", "app-definition-id", cm.AppDefinitionData{
		Name: "Test App",
	})

	secretConfig := config.StaticDirectory("testdata/app_signing_secret_resource")

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: secretConfig,
				ConfigVariables: config.Variables{
					"organization_id":      config.StringVariable("organization-id"),
					"app_definition_id":    config.StringVariable("app-definition-id"),
					"signing_secret_value": config.StringVariable(testAppSigningSecretValue),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectSensitiveValue("contentful_app_signing_secret.test", tfjsonpath.New("value")),
					statecheck.ExpectKnownValue("contentful_app_signing_secret.test", tfjsonpath.New("value"), knownvalue.StringExact(testAppSigningSecretValue)),
				},
			},
			{
				ConfigDirectory: secretConfig,
				ConfigVariables: config.Variables{
					"organization_id":      config.StringVariable("organization-id"),
					"app_definition_id":    config.StringVariable("app-definition-id"),
					"signing_secret_value": config.StringVariable(testAppSigningSecretUpdatedValue),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectSensitiveValue("contentful_app_signing_secret.test", tfjsonpath.New("value")),
					statecheck.ExpectKnownValue("contentful_app_signing_secret.test", tfjsonpath.New("value"), knownvalue.StringExact(testAppSigningSecretUpdatedValue)),
				},
			},
			{
				PreConfig: func() {
					server.SetAppSigningSecret("organization-id", "app-definition-id", cm.AppSigningSecretRequestData{
						Value: testAppSigningSecretRemoteValue,
					})
				},
				ConfigDirectory: secretConfig,
				ConfigVariables: config.Variables{
					"organization_id":      config.StringVariable("organization-id"),
					"app_definition_id":    config.StringVariable("app-definition-id"),
					"signing_secret_value": config.StringVariable(testAppSigningSecretUpdatedValue),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_app_signing_secret.test", plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectSensitiveValue("contentful_app_signing_secret.test", tfjsonpath.New("value")),
					statecheck.ExpectKnownValue("contentful_app_signing_secret.test", tfjsonpath.New("value"), knownvalue.StringExact(testAppSigningSecretUpdatedValue)),
				},
			},
		},
	})
}

func TestAccAppSigningSecretResourceRejectsInvalidValueBeforeContentfulMutation(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"too short":         strings.Repeat("s", 63),
		"too long":          strings.Repeat("s", 65),
		"invalid character": strings.Repeat("s", 63) + "!",
	}

	for name, value := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			server := newTestCMAServer(t)
			server.SetAppDefinition("organization-id", "app-definition-id", cm.AppDefinitionData{Name: "Test App"})

			recorder := &appSigningSecretPutRecorder{handler: server, expectedPath: testAppSigningSecretImportPath}

			resourceConfig := fmt.Sprintf(`
resource "contentful_app_signing_secret" "test" {
  organization_id   = "organization-id"
  app_definition_id = "app-definition-id"
  value             = %q
}
`, value)

			testAccMockedResource(t, recorder, resource.TestCase{Steps: []resource.TestStep{{
				Config:      resourceConfig,
				ExpectError: regexp.MustCompile(`Invalid app signing secret value`),
			}}})

			recorder.requireValues(t)
		})
	}
}

func TestAccAppSigningSecretResourceImport(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"organization_id":      config.StringVariable("organization-id"),
		"app_definition_id":    config.StringVariable("app-definition-id"),
		"signing_secret_value": config.StringVariable(testAppSigningSecretValue),
	}

	server.SetAppDefinition("organization-id", "app-definition-id", cm.AppDefinitionData{
		Name: "Test App",
	})

	server.SetAppSigningSecret("organization-id", "app-definition-id", cm.AppSigningSecretRequestData{
		Value: testAppSigningSecretRemoteValue,
	})

	recorder := &appSigningSecretPutRecorder{handler: server, expectedPath: testAppSigningSecretImportPath}

	secretConfig := config.StaticDirectory("testdata/app_signing_secret_resource")

	testAccMockedResource(t, recorder, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory:    secretConfig,
				ConfigVariables:    configVariables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigDirectory:    secretConfig,
				ConfigVariables:    configVariables,
				ImportState:        true,
				ImportStateId:      "organization-id/app-definition-id",
				ImportStatePersist: true,
				ResourceName:       "contentful_app_signing_secret.test",
				ImportStateCheck:   testAccImportAttributes(map[string]string{"id": "organization-id/app-definition-id"}),
			},
			{
				PreConfig:       func() { recorder.requireValues(t) },
				ConfigDirectory: secretConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						testAccPriorState{check: statecheck.ExpectKnownValue("contentful_app_signing_secret.test", tfjsonpath.New("value"), knownvalue.Null())},
						plancheck.ExpectResourceAction("contentful_app_signing_secret.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_app_signing_secret.test", tfjsonpath.New("id"), knownvalue.StringExact("organization-id/app-definition-id")),
					statecheck.ExpectKnownValue("contentful_app_signing_secret.test", tfjsonpath.New("value"), knownvalue.StringExact(testAppSigningSecretValue)),
				},
			},
			{
				PreConfig:       func() { recorder.requireValues(t, testAppSigningSecretValue) },
				ConfigDirectory: secretConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_app_signing_secret.test", plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})

	recorder.requireValues(t, testAppSigningSecretValue)
}

func TestAccAppSigningSecretResourceImportBlockWritesConfiguredValue(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.SetAppDefinition("organization-id", "app-definition-id", cm.AppDefinitionData{
		Name: "Test App",
	})
	server.SetAppSigningSecret("organization-id", "app-definition-id", cm.AppSigningSecretRequestData{
		Value: testAppSigningSecretRemoteValue,
	})

	recorder := &appSigningSecretPutRecorder{handler: server, expectedPath: testAppSigningSecretImportPath}

	testAccMockedResource(t, recorder, resource.TestCase{
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
import {
  id = "organization-id/app-definition-id"
  to = contentful_app_signing_secret.test
}

resource "contentful_app_signing_secret" "test" {
  organization_id   = "organization-id"
  app_definition_id = "app-definition-id"
  value             = %q
}
`, testAppSigningSecretValue),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("contentful_app_signing_secret.test", plancheck.ResourceActionUpdate),
				},
				PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
			},
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue("contentful_app_signing_secret.test", tfjsonpath.New("value"), knownvalue.StringExact(testAppSigningSecretValue)),
			},
		}},
	})

	recorder.requireValues(t, testAppSigningSecretValue)
}

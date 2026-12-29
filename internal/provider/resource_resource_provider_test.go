package provider_test

import (
	"net/http"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

func TestAccResourceProviderResourceLifecycle(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.SetAppDefinition("organization-id", "app-definition-id", cm.AppDefinitionData{
		Name: "Test App",
	})

	testAccMockedResource(t, server, resource.TestCase{
		CheckDestroy: func(_ *terraform.State) error {
			response, err := server.Handler().GetResourceProvider(t.Context(), cm.GetResourceProviderParams{OrganizationID: "organization-id", AppDefinitionID: "app-definition-id"})
			require.NoError(t, err)

			status, ok := response.(cm.StatusCodeResponse)
			require.True(t, ok, "unexpected response after destroy: %T", response)
			require.Equal(t, http.StatusNotFound, status.GetStatusCode())

			return nil
		},
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/resource_provider"),
				ConfigVariables: resourceProviderConfigVariables("resourceProvider"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_resource_provider.test", tfjsonpath.New("id"), knownvalue.StringExact("organization-id/app-definition-id")),
					statecheck.ExpectKnownValue("contentful_resource_provider.test", tfjsonpath.New("function_id"), knownvalue.StringExact("resourceProvider")),
				},
			},
			{
				ConfigDirectory:  config.StaticDirectory("testdata/resource_provider"),
				ConfigVariables:  resourceProviderConfigVariables("resourceProviderTwo"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("contentful_resource_provider.test", plancheck.ResourceActionUpdate)}},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_resource_provider.test", tfjsonpath.New("id"), knownvalue.StringExact("organization-id/app-definition-id")),
					statecheck.ExpectKnownValue("contentful_resource_provider.test", tfjsonpath.New("function_id"), knownvalue.StringExact("resourceProviderTwo")),
				},
			},
			{
				ConfigDirectory:   config.StaticDirectory("testdata/resource_provider"),
				ConfigVariables:   resourceProviderConfigVariables("resourceProviderTwo"),
				ImportState:       true,
				ImportStateVerify: true,
				ResourceName:      "contentful_resource_provider.test",
			},
		},
	})
}

func TestAccResourceProviderResourceImport(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.SetAppDefinition("organization-id", "app-definition-id", cm.AppDefinitionData{
		Name: "Test App",
	})

	server.SetResourceProvider("organization-id", "app-definition-id", cm.ResourceProviderRequest{
		Sys:      cm.NewResourceProviderRequestSys("resource-provider"),
		Type:     cm.ResourceProviderRequestTypeFunction,
		Function: cm.NewFunctionLink("function-id"),
	})

	recorder := newCMARequestRecorder(t, server)
	testAccMockedResource(t, recorder, resource.TestCase{
		Steps: []resource.TestStep{{
			ConfigDirectory: config.StaticDirectory("testdata/resource_provider"),
			ConfigVariables: resourceProviderConfigVariables("resourceProviderTwo"),
			ResourceName:    "contentful_resource_provider.test",
			ImportState:     true,
			ImportStateId:   "organization-id/app-definition-id",
			ImportStateCheck: testAccImportAttributes(map[string]string{
				"id":                   "organization-id/app-definition-id",
				"resource_provider_id": "resource-provider",
				"function_id":          "function-id",
			}),
		}},
	})
	require.Empty(t, recorder.mutations(), "import must not overwrite an existing provider")
}

func resourceProviderConfigVariables(functionID string) config.Variables {
	return config.Variables{
		"organization_id":   config.StringVariable("organization-id"),
		"app_definition_id": config.StringVariable("app-definition-id"),
		"function_id":       config.StringVariable(functionID),
	}
}

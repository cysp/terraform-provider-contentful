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
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

func TestAccTimeoutOnlyUpdatePreservesExternalChanges(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "master")
	server.SetAppDefinition("org", "app", cm.AppDefinitionData{
		Name: "Test", Src: cm.NewOptString("https://planned.example.invalid/"), Locations: []cm.AppDefinitionLocationsItem{{Location: "app-config"}},
	})
	requests := &taxonomyRequestBodyRecorder{next: server}

	fields := []struct {
		address  string
		path     tfjsonpath.Path
		external string
	}{
		{"contentful_app_definition.test", tfjsonpath.New("src"), "https://external.example.invalid/"},
		{"contentful_resource_provider.test", tfjsonpath.New("function_id"), "external"},
		{"contentful_resource_type.test", tfjsonpath.New("default_field_mapping").AtMapKey("title"), "{ /external }"},
		{livePreviewVariablesAddress, tfjsonpath.New("variables"), testJSON(map[string]any{"example": "external"})},
	}

	updates := make([]plancheck.PlanCheck, 0, len(fields)+1)
	refreshed := make([]plancheck.PlanCheck, 0, len(fields))
	timeouts := make([]statecheck.StateCheck, 0, len(fields))

	for _, field := range fields {
		updates = append(updates, plancheck.ExpectResourceAction(field.address, plancheck.ResourceActionUpdate))
		refreshed = append(refreshed, testAccPriorState{check: statecheck.ExpectKnownValue(field.address, field.path, knownvalue.StringExact(field.external))})
		timeouts = append(timeouts, statecheck.ExpectKnownValue(field.address, tfjsonpath.New("timeouts").AtMapKey("update"), knownvalue.StringExact("3m")))
	}

	editAfterPlan := afterPlan(func() {
		requests.reset()
		server.SetAppDefinition("org", "app", cm.AppDefinitionData{
			Name: "Test", Src: cm.NewOptString("https://external.example.invalid/"), Locations: []cm.AppDefinitionLocationsItem{{Location: "app-config"}},
		})
		server.SetResourceProvider("org", "app", cm.ResourceProviderRequest{
			Sys: cm.NewResourceProviderRequestSys("provider"), Type: cm.ResourceProviderRequestTypeFunction, Function: cm.NewFunctionLink("external"),
		})
		result, err := server.Handler().PutResourceType(t.Context(), &cm.ResourceTypeData{
			Name: "Test", DefaultFieldMapping: cm.ResourceTypeDefaultFieldMapping{Title: "{ /external }"},
		}, cm.PutResourceTypeParams{OrganizationID: "org", AppDefinitionID: "app", ResourceTypeID: "provider:type"})
		require.NoError(t, err)
		require.IsType(t, &cm.ResourceTypeStatusCode{}, result)

		// The replacement starts at version 1, the same version as the saved plan.
		deleted, err := server.Handler().DeleteLivePreviewVariables(t.Context(), cm.DeleteLivePreviewVariablesParams{SpaceID: "space", EnvironmentID: "master"})
		require.NoError(t, err)
		require.IsType(t, &cm.NoContent{}, deleted)
		document, err := server.Handler().PutLivePreviewVariables(t.Context(), &cm.LivePreviewVariablesData{Variables: []byte(testJSON(map[string]any{"example": "external"}))}, cm.PutLivePreviewVariablesParams{SpaceID: "space", EnvironmentID: "master"})
		require.NoError(t, err)
		require.IsType(t, &cm.LivePreviewVariables{}, document)
	})

	testAccMockedResource(t, requests, resource.TestCase{Steps: []resource.TestStep{
		{ConfigDirectory: config.TestNameDirectory()},
		{
			ConfigDirectory:    config.TestNameDirectory(),
			ConfigVariables:    config.Variables{"timeouts": config.ObjectVariable(map[string]config.Variable{"update": config.StringVariable("3m")})},
			ConfigPlanChecks:   resource.ConfigPlanChecks{PreApply: append(updates, editAfterPlan), PostApplyPostRefresh: refreshed},
			ConfigStateChecks:  timeouts,
			ExpectNonEmptyPlan: true, // Refresh sees the four intervening edits.
			PostApplyFunc:      func() { require.Empty(t, requests.matchingRequests(http.MethodPut, "")) },
		},
		{
			// Removing the timeout also applies the four corrections now in the plan.
			ConfigDirectory:  config.TestNameDirectory(),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: updates},
			PostApplyFunc:    func() { require.Len(t, requests.matchingRequests(http.MethodPut, ""), 4) },
		},
	}})
}

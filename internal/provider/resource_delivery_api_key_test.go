package provider_test

import (
	"maps"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const deliveryAPIKeyResourceDirectory = "testdata/delivery_api_key_resource"

//nolint:paralleltest
func TestAccDeliveryAPIKeyResourceImportNotFound(t *testing.T) {
	parallelWhenMocked(t)

	const spaceID = "0p38pssr0fi3"

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment(spaceID, "master")

	// Plan the import with the dependent Preview API Key lookup in the graph.
	testAccMockableResource(t, server, resource.TestCase{Steps: []resource.TestStep{{
		ConfigDirectory: config.StaticDirectory(deliveryAPIKeyResourceDirectory),
		ConfigVariables: config.Variables{
			"space_id":                   config.StringVariable(spaceID),
			"test_delivery_api_key_name": config.StringVariable("Missing key"),
		},
		ResourceName:    "contentful_delivery_api_key.test",
		ImportState:     true,
		ImportStateKind: resource.ImportBlockWithID,
		ImportStateId:   spaceID + "/nonexistent",
		ExpectError:     regexp.MustCompile(`Cannot import non-existent remote object`),
	}}})
}

//nolint:paralleltest
func TestAccDeliveryAPIKeyResourceLifecycle(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	apiKeyName := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"space_id":                   config.StringVariable("0p38pssr0fi3"),
		"environment_id":             config.StringVariable("test"),
		"test_delivery_api_key_name": config.StringVariable(apiKeyName),
	}

	updatedVariables := maps.Clone(configVariables)
	updatedVariables["test_delivery_api_key_name"] = config.StringVariable(apiKeyName + " updated")

	identity := statecheck.CompareValue(compare.ValuesSame())
	deliveryToken := statecheck.CompareValue(compare.ValuesSame())
	previewToken := statecheck.CompareValue(compare.ValuesSame())

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory(deliveryAPIKeyResourceDirectory),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_delivery_api_key.test", plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity.AddStateValue("contentful_delivery_api_key.test", tfjsonpath.New("id")),
					statecheck.ExpectSensitiveValue("contentful_delivery_api_key.test", tfjsonpath.New("access_token")),
					statecheck.ExpectSensitiveValue("data.contentful_preview_api_key.test", tfjsonpath.New("access_token")),
					statecheck.CompareValuePairs("contentful_delivery_api_key.test", tfjsonpath.New("preview_api_key_id"), "data.contentful_preview_api_key.test", tfjsonpath.New("preview_api_key_id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("contentful_delivery_api_key.test", tfjsonpath.New("access_token"), knownvalue.StringRegexp(regexp.MustCompile(`.+`))),
					statecheck.ExpectKnownValue("data.contentful_preview_api_key.test", tfjsonpath.New("access_token"), knownvalue.StringRegexp(regexp.MustCompile(`.+`))),
					deliveryToken.AddStateValue("contentful_delivery_api_key.test", tfjsonpath.New("access_token")),
					previewToken.AddStateValue("data.contentful_preview_api_key.test", tfjsonpath.New("access_token")),
				},
			},
			{
				ConfigDirectory:   config.StaticDirectory(deliveryAPIKeyResourceDirectory),
				ConfigVariables:   configVariables,
				ResourceName:      "contentful_delivery_api_key.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.StaticDirectory(deliveryAPIKeyResourceDirectory),
				ConfigVariables: updatedVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_delivery_api_key.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity.AddStateValue("contentful_delivery_api_key.test", tfjsonpath.New("id")),
					statecheck.ExpectSensitiveValue("contentful_delivery_api_key.test", tfjsonpath.New("access_token")),
					statecheck.ExpectSensitiveValue("data.contentful_preview_api_key.test", tfjsonpath.New("access_token")),
					statecheck.CompareValuePairs("contentful_delivery_api_key.test", tfjsonpath.New("preview_api_key_id"), "data.contentful_preview_api_key.test", tfjsonpath.New("preview_api_key_id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("contentful_delivery_api_key.test", tfjsonpath.New("name"), knownvalue.StringExact(apiKeyName+" updated")),
					deliveryToken.AddStateValue("contentful_delivery_api_key.test", tfjsonpath.New("access_token")),
					previewToken.AddStateValue("data.contentful_preview_api_key.test", tfjsonpath.New("access_token")),
				},
			},
		},
	})
}

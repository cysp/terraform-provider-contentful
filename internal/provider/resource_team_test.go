package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccTeamResourceLifecycle(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	identity := statecheck.CompareValue(compare.ValuesSame())

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable("2zuSjSO4A0e6GKBrhJRe2m"),
					"team_name":       config.StringVariable("Test Team"),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity.AddStateValue("contentful_team.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("contentful_team.test", tfjsonpath.New("description"), knownvalue.StringExact("")),
				},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable("2zuSjSO4A0e6GKBrhJRe2m"),
					"team_name":       config.StringVariable("Test Team Updated"),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_team.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity.AddStateValue("contentful_team.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("contentful_team.test", tfjsonpath.New("description"), knownvalue.StringExact("")),
				},
			},
		},
	})
}

func TestAccTeamResourceImport(t *testing.T) {
	t.Parallel()

	const (
		address       = "contentful_team.test"
		configuration = `
resource "contentful_team" "test" {
  organization_id = "org"
  name            = "Test Team"
}
`
	)

	for _, test := range []struct {
		name     string
		remote   cm.NilString
		imported *string
		action   plancheck.ResourceActionType
	}{
		{"empty description", cm.NewNilString(""), new(""), plancheck.ResourceActionNoop},
		{"existing description", cm.NewNilString("Existing description"), new("Existing description"), plancheck.ResourceActionUpdate},
		{"null description", cm.NewNilStringNull(), nil, plancheck.ResourceActionUpdate},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			server := newTestCMAServer(t)
			server.SetTeam("org", "team-id", cm.TeamData{Name: "Test Team", Description: test.remote})

			attributes := map[string]string{
				"id": "org/team-id", "organization_id": "org", "team_id": "team-id", "name": "Test Team",
			}

			var absent []string
			if test.imported == nil {
				absent = []string{"description"}
			} else {
				attributes["description"] = *test.imported
			}

			testAccMockedResource(t, server, resource.TestCase{
				Steps: []resource.TestStep{
					{
						Config:             configuration,
						ResourceName:       address,
						ImportState:        true,
						ImportStateId:      "org/team-id",
						ImportStateCheck:   testAccImportAttributes(attributes, absent...),
						ImportStatePersist: true,
					},
					{
						Config: configuration,
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(address, test.action),
						}},
						ConfigStateChecks: []statecheck.StateCheck{
							statecheck.ExpectKnownValue(address, tfjsonpath.New("team_id"), knownvalue.StringExact("team-id")),
							statecheck.ExpectKnownValue(address, tfjsonpath.New("description"), knownvalue.StringExact("")),
						},
					},
				},
			})
		})
	}
}

package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// These acceptance tests deliberately use the mocked Contentful service. They
// validate Terraform behavior and the subset of the published HTTP contract
// consumed by the provider, not live authorization or visibility of
// SCIM-managed teams.

func TestAccTeamsDataSourceRead(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	organizationID := "2zuSjSO4A0e6GKBrhJRe2m"

	server.SetTeam(organizationID, "team-b", cm.TeamData{
		Name:        "Second Team",
		Description: cm.NewNilStringNull(),
	})
	server.SetTeam(organizationID, "team-a", cm.TeamData{
		Name:        "First Team",
		Description: cm.NewNilString(""),
	})

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/teams_data_source"),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationID),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.contentful_teams.test", tfjsonpath.New("id"), knownvalue.StringExact(organizationID)),
					statecheck.ExpectKnownValue("data.contentful_teams.test", tfjsonpath.New("organization_id"), knownvalue.StringExact(organizationID)),
					statecheck.ExpectKnownValue("data.contentful_teams.test", tfjsonpath.New("teams"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{"team_id": knownvalue.StringExact("team-a"), "name": knownvalue.StringExact("First Team"), "description": knownvalue.StringExact("")}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{"team_id": knownvalue.StringExact("team-b"), "name": knownvalue.StringExact("Second Team"), "description": knownvalue.Null()}),
					})),
				},
			},
		},
	})
}

func TestAccTeamsDataSourceEmpty(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	organizationID := "2zuSjSO4A0e6GKBrhJRe2m"

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/teams_data_source"),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationID),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.contentful_teams.test", tfjsonpath.New("id"), knownvalue.StringExact(organizationID)),
					statecheck.ExpectKnownValue("data.contentful_teams.test", tfjsonpath.New("teams"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

func TestAccTeamsDataSourceAssignment(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	organizationID := "2zuSjSO4A0e6GKBrhJRe2m"

	server.RegisterSpaceEnvironment("space-id", "master")
	server.SetTeam(organizationID, "team-id", cm.TeamData{
		Name:        "SCIM Managed Team",
		Description: cm.NewNilString("Managed outside Terraform."),
	})
	server.SetTeam(organizationID, "unrelated-team-a", cm.TeamData{
		Name: "Duplicate Unrelated Team",
	})
	server.SetTeam(organizationID, "unrelated-team-b", cm.TeamData{
		Name: "Duplicate Unrelated Team",
	})

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationID),
					"space_id":        config.StringVariable("space-id"),
					"team_name":       config.StringVariable("SCIM Managed Team"),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_team_space_membership.test", tfjsonpath.New("team_id"), knownvalue.StringExact("team-id")),
					statecheck.ExpectKnownValue("contentful_team_space_membership.test", tfjsonpath.New("space_id"), knownvalue.StringExact("space-id")),
				},
			},
		},
	})
}

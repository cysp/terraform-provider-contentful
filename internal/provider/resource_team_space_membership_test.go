package provider_test

import (
	"net/http"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccTeamSpaceMembershipResourceLifecycle(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("space-id", "master")

	identity := statecheck.CompareValue(compare.ValuesSame())

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/team_space_membership_resource"),
				ConfigVariables: teamSpaceMembershipConfigVariables("space-id", "team-id", true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_team_space_membership.test", plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity.AddStateValue("contentful_team_space_membership.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("contentful_team_space_membership.test", tfjsonpath.New("admin"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("contentful_team_space_membership.test", tfjsonpath.New("team_id"), knownvalue.StringExact("team-id")),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/team_space_membership_resource"),
				ConfigVariables: teamSpaceMembershipConfigVariables("space-id", "team-id", false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_team_space_membership.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity.AddStateValue("contentful_team_space_membership.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("contentful_team_space_membership.test", tfjsonpath.New("admin"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("contentful_team_space_membership.test", tfjsonpath.New("team_id"), knownvalue.StringExact("team-id")),
				},
			},
		},
	})
}

func TestAccTeamSpaceMembershipResourceTimeoutUpdate(t *testing.T) {
	t.Parallel()

	const (
		address  = "contentful_team_space_membership.test"
		endpoint = "/spaces/space/team_space_memberships/membership"
	)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "master")
	server.SetTeamSpaceMembership("space", "membership", "team", cm.TeamSpaceMembershipData{Admin: true, Roles: []cm.RoleLink{}})
	requests := &taxonomyRequestBodyRecorder{next: server}

	testAccMockedResource(t, requests, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory:    config.TestNameDirectory(),
				ResourceName:       address,
				ImportState:        true,
				ImportStateId:      "space/membership",
				ImportStatePersist: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"timeouts": config.ObjectVariable(map[string]config.Variable{"update": config.StringVariable("3m")}),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(address, tfjsonpath.New("admin"), knownvalue.Bool(true)),
						afterPlan(func() {
							server.SetTeamSpaceMembership("space", "membership", "team", cm.TeamSpaceMembershipData{Admin: false, Roles: []cm.RoleLink{}})
						}),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, tfjsonpath.New("timeouts").AtMapKey("update"), knownvalue.StringExact("3m")),
					statecheck.ExpectKnownValue(address, tfjsonpath.New("admin"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(address, tfjsonpath.New("id"), knownvalue.StringExact("space/membership")),
					statecheck.ExpectIdentity(address, map[string]knownvalue.Check{
						"space_id":                 knownvalue.StringExact("space"),
						"team_space_membership_id": knownvalue.StringExact("membership"),
					}),
				},
				PostApplyFunc: func() {
					assert.Empty(t, requests.matchingRequests(http.MethodPut, ""))
				},
			},
			{
				RefreshState: true,
				Check:        resource.TestCheckResourceAttr(address, "admin", "false"),
			},
			{
				// Removing the timeout alongside a role edit still requires a PUT.
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{"roles": config.ListVariable(config.StringVariable("editor"))},
				PostApplyFunc: func() {
					puts := requests.matchingRequests(http.MethodPut, "")
					require.Len(t, puts, 1)
					assert.Equal(t, endpoint, puts[0].path)
					assert.Empty(t, puts[0].version)
					assert.JSONEq(t, testJSON(map[string]any{
						"admin": false,
						"roles": []any{map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Role", "id": "editor"}}},
					}), string(puts[0].body))
				},
			},
		},
	})
}

func TestAccTeamSpaceMembershipResourceImport(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("space-id", "master")

	server.SetTeamSpaceMembership("space-id", "team-space-membership-id", "team-id", cm.TeamSpaceMembershipData{
		Admin: true,
		Roles: []cm.RoleLink{},
	})

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/team_space_membership_resource"),
				ResourceName:    "contentful_team_space_membership.test",
				ImportState:     true,
				ImportStateId:   "space-id/team-space-membership-id",
				ConfigVariables: teamSpaceMembershipConfigVariables("space-id", "team-id", true),
				ImportStateCheck: testAccImportAttributes(map[string]string{
					"id":                       "space-id/team-space-membership-id",
					"space_id":                 "space-id",
					"team_space_membership_id": "team-space-membership-id",
					"team_id":                  "team-id",
					"admin":                    "true",
					"roles.#":                  "0",
				}),
			},
		},
	})
}

func teamSpaceMembershipConfigVariables(spaceID, teamID string, admin bool) config.Variables {
	return config.Variables{
		"space_id": config.StringVariable(spaceID),
		"team_id":  config.StringVariable(teamID),
		"admin":    config.BoolVariable(admin),
	}
}

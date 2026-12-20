package provider_test

import (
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

//nolint:tparallel // The parent sets the provider namespace for both fixture runs.
func TestAccEntryResourceLegacyStateDoesNotAuthorizePublication(t *testing.T) {
	t.Setenv(resource.EnvTfAccProviderNamespace, "cysp")
	testAccLegacyStateRefreshModes(t, func(t *testing.T, noRefresh bool) {
		t.Helper()

		fixture := entryUpgradeFixture(t, "managed", `{"en-US":"one"}`, true)
		step := legacyPublicationStep("testdata/entry-state-upgrade", "contentful_entry.test", noRefresh)
		step.ConfigStateChecks = append(step.ConfigStateChecks, statecheck.ExpectKnownValue("contentful_entry.test", tfjsonpath.New("fields").AtMapKey("managed").AtMapKey("en-US"), knownvalue.StringExact(`"one"`)))
		step.PostApplyFunc = func() { requireNoEntryMutations(t, fixture.recorder) }

		testAccMockedResource(t, fixture.recorder, resource.TestCase{
			AdditionalCLIOptions: &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: noRefresh}},
			Steps:                []resource.TestStep{step},
		})
	})
}

func entryUpgradeFixture(t *testing.T, field, translations string, published bool) *entryTestFixture {
	t.Helper()

	fixture := newEntryAcceptanceFixture(t)
	fixture.server.SetEntry("space", "environment", "article", "entry", cm.EntryRequest{
		Fields:   cm.NewOptEntryFields(cm.EntryFields{field: []byte(translations)}),
		Metadata: cm.NewOptEntryMetadata(cm.EntryMetadata{Concepts: []cm.TaxonomyConceptLink{}, Tags: []cm.TagLink{}}),
	})

	if published {
		result, err := fixture.server.Handler().PublishEntry(t.Context(), cm.PublishEntryParams{
			SpaceID: "space", EnvironmentID: "environment", EntryID: "entry", XContentfulVersion: 1,
		})
		require.NoError(t, err)
		require.IsType(t, &cm.EntryStatusCode{}, result)
	}

	return fixture
}

//nolint:tparallel // The parent sets the provider namespace for both fixture runs.
func TestAccEntryResourceLocalizedStateUpgrade(t *testing.T) {
	t.Setenv(resource.EnvTfAccProviderNamespace, "cysp")
	testAccLegacyStateRefreshModes(t, func(t *testing.T, noRefresh bool) {
		t.Helper()

		const (
			address      = "contentful_entry.test"
			translations = `{"en-US":"hello","fr-FR":"salut"}`
		)

		upgraded := []statecheck.StateCheck{
			statecheck.ExpectKnownValue(address, tfjsonpath.New("fields"), knownvalue.MapExact(map[string]knownvalue.Check{
				"explicit": knownvalue.Null(),
				"title":    knownvalue.MapExact(map[string]knownvalue.Check{"en-US": knownvalue.StringExact(`"hello"`), "fr-FR": knownvalue.StringExact(`"salut"`)}),
			})),
			statecheck.ExpectKnownValue(address, tfjsonpath.New("published_version"), knownvalue.Int64Exact(1)),
		}

		t.Run("published", func(t *testing.T) {
			t.Parallel()

			const directory = "testdata/entry-published-upgrade"

			fixture := entryUpgradeFixture(t, "title", translations, true)
			testAccMockedResource(t, fixture.recorder, resource.TestCase{
				AdditionalCLIOptions: &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: noRefresh}},
				Steps: []resource.TestStep{
					{
						ConfigDirectory:   config.StaticDirectory(directory),
						ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionNoop)}},
						ConfigStateChecks: upgraded,
						PostApplyFunc:     func() { requireNoEntryMutations(t, fixture.recorder) },
					},
					{
						ConfigFile:      config.StaticFile(directory + "/resource.tf"),
						ConfigVariables: config.Variables{"title": config.StringVariable("hi")},
						PostApplyFunc: func() {
							draft, publish := requireEntryUpdateThenPublish(t, fixture.recorder.snapshot())
							require.Equal(t, "2", draft.version)
							require.Equal(t, "3", publish.version)
							require.JSONEq(t, `{"en-US":"hi","fr-FR":"salut"}`, string(draft.fields["title"]))
							require.JSONEq(t, "null", string(draft.fields["explicit"]))
							require.NotContains(t, draft.fields, "omitted")
						},
					},
				},
			})
		})

		t.Run("pending", func(t *testing.T) {
			t.Parallel()

			fixture := entryUpgradeFixture(t, "title", translations, false)
			testAccMockedResource(t, fixture.recorder, resource.TestCase{
				AdditionalCLIOptions: &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: noRefresh}},
				Steps: []resource.TestStep{{
					ConfigDirectory:   config.StaticDirectory("testdata/entry-pending-upgrade"),
					ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)}},
					ConfigStateChecks: upgraded,
					PostApplyFunc: func() {
						requests := fixture.recorder.snapshot()
						require.Len(t, requests, 1)
						requireEntryPublish(t, requests[0], entryTestPublishPath)
						require.Equal(t, "1", requests[0].version)
					},
				}},
			})
		})
	})
}

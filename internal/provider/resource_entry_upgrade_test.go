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

//nolint:tparallel // Both fixture runs use the cysp namespace from the released state.
func TestAccEntryResourceLegacyStateDoesNotAuthorizePublication(t *testing.T) {
	t.Setenv(resource.EnvTfAccProviderNamespace, "cysp")

	const address = "contentful_entry.test"

	publishedVersion := tfjsonpath.New("published_version")
	translation := tfjsonpath.New("fields").AtMapKey("managed").AtMapKey("en-US")

	for name, test := range map[string]struct {
		noRefresh bool
		expected  knownvalue.Check
	}{
		"without refresh": {noRefresh: true, expected: knownvalue.Null()},
		"with refresh":    {expected: knownvalue.Int64Exact(1)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fixture := newEntryAcceptanceFixture(t)
			fixture.server.SetEntry("space", "environment", "article", "entry", cm.EntryRequest{
				Fields:   cm.NewOptEntryFields(cm.EntryFields{"managed": []byte(testJSON(map[string]any{"en-US": "one"}))}),
				Metadata: cm.NewOptEntryMetadata(cm.EntryMetadata{Concepts: []cm.TaxonomyConceptLink{}, Tags: []cm.TagLink{}}),
			})
			published, err := fixture.server.Handler().PublishEntry(t.Context(), cm.PublishEntryParams{
				SpaceID: "space", EnvironmentID: "environment", EntryID: "entry", XContentfulVersion: 1,
			})
			require.NoError(t, err)
			require.IsType(t, &cm.EntryStatusCode{}, published)

			testAccMockedResource(t, fixture.recorder, resource.TestCase{
				AdditionalCLIOptions: &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: test.noRefresh}},
				Steps: []resource.TestStep{{
					ConfigDirectory: config.StaticDirectory("testdata/entry-state-upgrade"),
					ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionNoop),
						plancheck.ExpectKnownValue(address, publishedVersion, test.expected),
					}},
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue(address, publishedVersion, test.expected),
						statecheck.ExpectKnownValue(address, translation, knownvalue.StringExact(`"one"`)),
					},
					PostApplyFunc: func() { requireNoEntryMutations(t, fixture.recorder) },
				}},
			})
		})
	}
}

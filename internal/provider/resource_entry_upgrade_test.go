package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
)

//nolint:tparallel // The parent sets the provider namespace for both fixture runs.
func TestAccEntryResourceLegacyStateDoesNotAuthorizePublication(t *testing.T) {
	t.Setenv(resource.EnvTfAccProviderNamespace, "cysp")
	testAccLegacyStateRefreshModes(t, func(t *testing.T, noRefresh bool) {
		t.Helper()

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

		step := legacyPublicationStep("testdata/entry-state-upgrade", "contentful_entry.test", noRefresh)
		step.PostApplyFunc = func() { requireNoEntryMutations(t, fixture.recorder) }

		testAccMockedResource(t, fixture.recorder, resource.TestCase{
			AdditionalCLIOptions: &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: noRefresh}},
			Steps:                []resource.TestStep{step},
		})
	})
}

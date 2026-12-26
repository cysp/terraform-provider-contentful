package provider_test

import (
	"net/http"
	"sync/atomic"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccEntryResourceImportedPendingDraftIsNotPublished(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "environment")
	server.SetEntry("space", "environment", "article", "entry", cm.EntryRequest{
		Fields: cm.NewOptEntryFields(cm.EntryFields{"managed": jx.Raw(testJSON(map[string]any{"en-US": "one"}))}),
		Metadata: cm.NewOptEntryMetadata(cm.EntryMetadata{
			Concepts: []cm.TaxonomyConceptLink{},
			Tags:     []cm.TagLink{},
		}),
	})

	publishResponse, publishErr := server.Handler().PublishEntry(t.Context(), cm.PublishEntryParams{
		SpaceID: "space", EnvironmentID: "environment", EntryID: "entry", XContentfulVersion: 1,
	})
	require.NoError(t, publishErr)
	require.IsType(t, &cm.EntryStatusCode{}, publishResponse)

	published := getTestEntry(t, server)
	require.True(t, published.Sys.PublishedVersion.IsSet())

	putResponse, putErr := server.Handler().PutEntry(t.Context(), &cm.EntryRequest{
		Fields: published.Fields, Metadata: published.Metadata,
	}, cm.PutEntryParams{
		SpaceID: "space", EnvironmentID: "environment", EntryID: "entry", XContentfulVersion: cm.NewOptInt(published.Sys.Version),
	})
	require.NoError(t, putErr)
	require.IsType(t, &cm.EntryStatusCode{}, putResponse)

	draft := getTestEntry(t, server)
	require.Greater(t, draft.Sys.Version, published.Sys.Version)
	require.Equal(t, published.Sys.PublishedVersion, draft.Sys.PublishedVersion)

	counter := &entryImportMutationCounter{handler: server}
	additionalCLIOptions := &resource.AdditionalCLIOptions{}
	config := `
resource "contentful_entry" "test" {
  space_id        = "space"
  environment_id  = "environment"
  entry_id        = "entry"
  content_type_id = "article"
  fields = { managed = jsonencode({ "en-US" = "one" }) }
}
`

	testAccMockedResource(t, counter, resource.TestCase{AdditionalCLIOptions: additionalCLIOptions, Steps: []resource.TestStep{
		{
			Config:             config,
			ResourceName:       "contentful_entry.test",
			ImportState:        true,
			ImportStateId:      "space/environment/entry",
			ImportStatePersist: true,
		},
		{
			Config: config,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
			}},
			Check: func(*terraform.State) error {
				assert.Zero(t, counter.mutations.Load(), "import and refresh must only read the Entry")
				entry := getTestEntry(t, server)
				require.Equal(t, draft.Sys.Version, entry.Sys.Version)
				require.Equal(t, draft.Sys.PublishedVersion, entry.Sys.PublishedVersion)

				return nil
			},
		},
		{
			PreConfig: func() {
				additionalCLIOptions.Plan.NoRefresh = true
			},
			Config: config,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
			}},
			Check: func(*terraform.State) error {
				assert.Zero(t, counter.mutations.Load(), "import and Read must not serialize publication authority")
				require.Equal(t, draft.Sys.Version, getTestEntry(t, server).Sys.Version)

				return nil
			},
		},
	}})
}

type entryImportMutationCounter struct {
	handler   http.Handler
	mutations atomic.Int64
}

func (c *entryImportMutationCounter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		c.mutations.Add(1)
	}

	c.handler.ServeHTTP(w, r)
}

package provider_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"
)

func TestAccEntryPublicationActions(t *testing.T) {
	t.Parallel()
	fixture := newEntryAcceptanceFixture(t)
	draft := func(value string) string {
		return strings.Replace(managedEntryConfig(value), "  fields =", "  publish_on_write = false\n  fields =", 1)
	}
	trigger := func(kind, name, entryID string, version int) string {
		versionAttribute := ""
		if version > 0 {
			versionAttribute = fmt.Sprintf("version = %d", version)
		}

		return fmt.Sprintf(`
action "contentful_entry_%[1]s" "%[2]s" {
 config {
 space_id = "space"
 environment_id = "environment"
 entry_id = "%[3]s"
 %[4]s
 }
}
resource "terraform_data" "%[2]s" {
 lifecycle {
 action_trigger {
 events = [after_create]
 actions = [action.contentful_entry_%[1]s.%[2]s]
 }
 }
}
`, kind, name, entryID, versionAttribute)
	}
	check := func(version, published int) resource.TestCheckFunc {
		return func(_ *terraform.State) error {
			entry := getTestEntry(t, fixture.server)
			require.Equal(t, version, entry.Sys.Version)
			value, set := entry.Sys.PublishedVersion.Get()
			require.Equal(t, published > 0, set)
			require.Equal(t, published, value)

			return nil
		}
	}
	testAccMockedResource(t, fixture.recorder, resource.TestCase{Steps: []resource.TestStep{
		{Config: draft("one"), Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr("contentful_entry.test", "version", "1"), check(1, 0))},
		{Config: draft("two"), Check: check(2, 0)},
		{PreConfig: func() {
			entry := getTestEntry(t, fixture.server)
			response, err := fixture.server.Handler().PutEntry(t.Context(), &cm.EntryRequest{Fields: entry.Fields, Metadata: entry.Metadata}, cm.PutEntryParams{
				SpaceID: "space", EnvironmentID: "environment", EntryID: "entry", XContentfulVersion: cm.NewOptInt(2),
			})
			require.NoError(t, err)
			require.IsType(t, &cm.EntryStatusCode{}, response)
			fixture.recorder.reset()
		}, Config: draft("two") + trigger("publish", "stale", "entry", 2), ExpectError: regexp.MustCompile("VersionMismatch")},
		{PreConfig: func() {
			require.NoError(t, check(3, 0)(nil))

			requests := fixture.recorder.snapshot()
			require.Len(t, requests, 1)
			requireEntryPublish(t, requests[0], entryTestPublishPath)
			require.Equal(t, []string{"2"}, requests[0].versionValues)
		}, Config: draft("two") + trigger("publish", "reviewed", "entry", 3), Check: check(4, 3)},
		{Config: draft("two") + trigger("unpublish", "unpublish", "entry", 0), Check: check(5, 0)},
		{Config: draft("two") + trigger("unpublish", "again", "entry", 0), Check: check(5, 0)},
		{Config: draft("two") + trigger("unpublish", "missing", "absent", 0), ExpectError: regexp.MustCompile("NotFound")},
	}})
}

func TestAccEntryResourceDisablingPublishOnWriteCancelsPendingPublication(t *testing.T) {
	t.Parallel()
	fixture := newEntryAcceptanceFixture(t)
	failure := &entryRejectedPublishAdapter{delegate: fixture.server}
	fixture.recorder.delegate = failure
	configured := managedEntryConfig("one")
	publicationDisabled := strings.Replace(configured, "  fields =", "  publish_on_write = false\n  fields =", 1)
	unchanged := func(_ *terraform.State) error {
		requireNoEntryMutations(t, fixture.recorder)
		entry := getTestEntry(t, fixture.server)
		require.Equal(t, 1, entry.Sys.Version)
		require.False(t, entry.Sys.PublishedVersion.IsSet())

		return nil
	}
	testAccMockedResource(t, fixture.recorder, resource.TestCase{Steps: []resource.TestStep{
		{PreConfig: failure.shot.arm, Config: configured, ExpectNonEmptyPlan: true},
		{PreConfig: fixture.recorder.reset, Config: publicationDisabled, Check: unchanged},
		{Config: configured, Check: unchanged},
		{Config: managedEntryConfig("two"), Check: resource.TestCheckResourceAttr("contentful_entry.test", "published_version", "2")},
	}})
}

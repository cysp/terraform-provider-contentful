package provider_test

import (
	"fmt"
	"regexp"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

func TestAccEntryResourceIgnoreChangesPreservesRemoteFieldLifecycle(t *testing.T) {
	t.Parallel()

	fixture := newEntryAcceptanceFixture(t)
	server, recorder := fixture.server, fixture.recorder

	const remoteTranslation = "re\u0301dige\u0301"

	config := func(managed, extra string) string {
		return fmt.Sprintf(`
resource "contentful_entry" "test" {
  space_id        = "space"
  environment_id  = "environment"
  entry_id        = "entry"
  content_type_id = "article"
  fields = {
    managed = { "en-US" = jsonencode(%q) }
    %s
  }

  lifecycle {
    ignore_changes = [fields["external"], fields["managed"]["fr-FR"]]
  }
}
`, managed, extra)
	}

	testAccMockedResource(t, recorder, resource.TestCase{Steps: []resource.TestStep{
		{
			Config: config("one", ""),
			Check: func(*terraform.State) error {
				update, _ := requireEntryUpdateThenPublish(t, recorder.snapshot())
				require.JSONEq(t, testJSON(map[string]any{"en-US": "one"}), string(update.fields["managed"]))
				require.NotContains(t, update.fields, "external")

				return nil
			},
		},
		{
			PreConfig: func() {
				entry := getTestEntry(t, server)
				response, putErr := server.Handler().PutEntry(t.Context(), &cm.EntryRequest{
					Fields: cm.NewOptEntryFields(cm.EntryFields{
						"managed":  jx.Raw(testJSON(map[string]any{"en-US": "one", "fr-FR": remoteTranslation})),
						"external": jx.Raw(testJSON(map[string]any{"en-US": map[string]string{"é": "remote", "e\u0301": "cafe\u0301"}})),
					}),
					Metadata: entry.Metadata,
				}, cm.PutEntryParams{
					SpaceID: "space", EnvironmentID: "environment", EntryID: "entry", XContentfulVersion: cm.NewOptInt(entry.Sys.Version),
				})
				require.NoError(t, putErr)
				require.IsType(t, &cm.EntryStatusCode{}, response)
				recorder.reset()
			},
			Config: config("one", ""),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
			}},
			Check: func(*terraform.State) error {
				requireNoEntryMutations(t, recorder)
				entry := getTestEntry(t, server)
				require.True(t, entry.Sys.PublishedVersion.IsSet())
				require.Less(t, entry.Sys.PublishedVersion.Or(0), entry.Sys.Version)

				return nil
			},
		},
		{
			// A v0 Terraform-null field could remain in the configuration after
			// upgrade. Recording it must not publish the editor's draft.
			Config: config("one", "optional = null"),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionUpdate),
			}},
			PostApplyFunc: func() { requireNoEntryMutations(t, recorder) },
		},
		{
			PreConfig: recorder.reset,
			Config:    config("two", ""),
			Check: func(*terraform.State) error {
				update, _ := requireEntryUpdateThenPublish(t, recorder.snapshot())
				require.JSONEq(t, testJSON(map[string]any{"en-US": "two", "fr-FR": remoteTranslation}), string(update.fields["managed"]))
				require.JSONEq(t, `{"en-US":{"\u00e9":"remote","e\u0301":"cafe\u0301"}}`, string(update.fields["external"]))

				return nil
			},
		},
		{
			PreConfig: func() {
				entry := getTestEntry(t, server)
				response, putErr := server.Handler().PutEntry(t.Context(), &cm.EntryRequest{
					Fields: cm.NewOptEntryFields(cm.EntryFields{
						"managed": jx.Raw(testJSON(map[string]any{"en-US": "two"})),
					}),
					Metadata: entry.Metadata,
				}, cm.PutEntryParams{
					SpaceID: "space", EnvironmentID: "environment", EntryID: "entry", XContentfulVersion: cm.NewOptInt(entry.Sys.Version),
				})
				require.NoError(t, putErr)
				require.IsType(t, &cm.EntryStatusCode{}, response)
				recorder.reset()
			},
			Config: config("three", ""),
			Check: func(*terraform.State) error {
				update, _ := requireEntryUpdateThenPublish(t, recorder.snapshot())
				require.JSONEq(t, testJSON(map[string]any{"en-US": "three"}), string(update.fields["managed"]))
				require.NotContains(t, update.fields, "external")

				return nil
			},
		},
	}})
}

func TestAccEntryResourceContentTypeDefaultLifecycle(t *testing.T) {
	t.Parallel()

	fixture := newEntryAcceptanceFixture(t)
	server, recorder := fixture.server, fixture.recorder
	defaulting := &entryCreateDefaultingAdapter{delegate: server, errorSink: fixture.errorSink}
	recorder.delegate = defaulting
	configIgnoringDefault := func(managed string) string {
		return fmt.Sprintf(`
resource "contentful_entry" "test" {
  space_id        = "space"
  environment_id  = "environment"
  entry_id        = "entry"
  content_type_id = "article"
  fields = {
    managed = { "en-US" = jsonencode(%q) }
  }

  lifecycle {
    ignore_changes = [fields["defaulted"]]
  }
}
`, managed)
	}
	configOmittingDefault := func(managed string) string {
		return fmt.Sprintf(`
resource "contentful_entry" "test" {
  space_id        = "space"
  environment_id  = "environment"
  entry_id        = "entry"
  content_type_id = "article"
  fields = {
    managed = { "en-US" = jsonencode(%q) }
  }
}
`, managed)
	}

	testAccMockedResource(t, recorder, resource.TestCase{Steps: []resource.TestStep{
		{
			Config: configIgnoringDefault("one"),
			Check: func(*terraform.State) error {
				update, _ := requireEntryUpdateThenPublish(t, recorder.snapshot())
				require.JSONEq(t, testJSON(map[string]any{"en-US": "one"}), string(update.fields["managed"]))
				require.NotContains(t, update.fields, "defaulted", "the HTTP adapter must apply the default after recording Terraform's request")

				entry := getTestEntry(t, server)
				require.JSONEq(t, testJSON(map[string]any{"en-US": "content-type default"}), string(entry.Fields.Value["defaulted"]))
				require.True(t, entry.Sys.PublishedVersion.IsSet())
				require.Less(t, entry.Sys.PublishedVersion.Or(0), entry.Sys.Version)

				return nil
			},
		},
		{
			PreConfig: recorder.reset,
			Config:    configIgnoringDefault("two"),
			Check: func(*terraform.State) error {
				update, _ := requireEntryUpdateThenPublish(t, recorder.snapshot())
				require.JSONEq(t, testJSON(map[string]any{"en-US": "two"}), string(update.fields["managed"]))
				require.JSONEq(t, testJSON(map[string]any{"en-US": "content-type default"}), string(update.fields["defaulted"]))

				return nil
			},
		},
		{
			PreConfig: recorder.reset,
			Config:    configOmittingDefault("two"),
			Check: func(*terraform.State) error {
				update, _ := requireEntryUpdateThenPublish(t, recorder.snapshot())
				require.JSONEq(t, testJSON(map[string]any{"en-US": "two"}), string(update.fields["managed"]))
				require.NotContains(t, update.fields, "defaulted")

				entry := getTestEntry(t, server)
				require.NotContains(t, entry.Fields.Value, "defaulted")
				require.True(t, entry.Sys.PublishedVersion.IsSet())
				require.Less(t, entry.Sys.PublishedVersion.Or(0), entry.Sys.Version)

				return nil
			},
		},
		{
			PreConfig: recorder.reset,
			Config:    configOmittingDefault("two"),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
			}},
			Check: func(*terraform.State) error {
				requireNoEntryMutations(t, recorder)

				return nil
			},
		},
	}})
}

func TestAccEntryResourceNullFieldLifecycle(t *testing.T) {
	t.Parallel()

	fixture := newEntryAcceptanceFixture(t)
	server, recorder := fixture.server, fixture.recorder
	config := func(managedValue string, includeNullLocale, includeAdditionalRawNull bool) string {
		nullLocale := ""
		if includeNullLocale {
			nullLocale = "fr-FR = null"
		}

		additionalRawNull := ""
		if includeAdditionalRawNull {
			additionalRawNull = "additional_raw_null = { \"en-US\" = jsonencode(null) }"
		}

		return fmt.Sprintf(`
resource "contentful_entry" "test" {
  space_id        = "space"
  environment_id  = "environment"
  entry_id        = "entry"
  content_type_id = "article"
  fields = {
    managed  = %s
    raw_null = { "en-US" = jsonencode(null) }
    arrays = { "en-US" = jsonencode([]), "de-DE" = null, %s }
    explicit = null
    %s
  }
}
`, managedValue, nullLocale, additionalRawNull)
	}
	managed := `{ "en-US" = jsonencode("one"), "fr-FR" = null }`

	testAccMockedResource(t, recorder, resource.TestCase{Steps: []resource.TestStep{
		{
			Config: config(managed, true, false),
			Check: func(*terraform.State) error {
				update, _ := requireEntryUpdateThenPublish(t, recorder.snapshot())
				require.JSONEq(t, testJSON(map[string]any{"en-US": "one"}), string(update.fields["managed"]))
				require.JSONEq(t, "null", string(update.fields["explicit"]))
				require.JSONEq(t, `{"en-US":[]}`, string(update.fields["arrays"]))
				require.JSONEq(t, testJSON(map[string]any{"en-US": nil}), string(update.fields["raw_null"]))
				require.NotContains(t, update.fields, "additional_raw_null")

				return nil
			},
		},
		{
			PreConfig: recorder.reset,
			Config:    config(managed, false, false),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionUpdate),
				plancheck.ExpectKnownValue("contentful_entry.test", tfjsonpath.New("published_version"), knownvalue.NotNull()),
			}},
			Check: func(*terraform.State) error {
				requireNoEntryMutations(t, recorder, "removing an omitted Terraform null must not write or publish an Entry")

				return nil
			},
		},
		{
			PreConfig: recorder.reset,
			Config:    config(managed, false, false),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
			}},
			Check: func(*terraform.State) error {
				requireNoEntryMutations(t, recorder)

				return nil
			},
		},
		{
			PreConfig: recorder.reset,
			Config:    config(managed, false, true),
			Check: func(*terraform.State) error {
				update, _ := requireEntryUpdateThenPublish(t, recorder.snapshot())
				require.JSONEq(t, testJSON(map[string]any{"en-US": "one"}), string(update.fields["managed"]))
				require.JSONEq(t, testJSON(map[string]any{"en-US": nil}), string(update.fields["raw_null"]))
				require.JSONEq(t, testJSON(map[string]any{"en-US": nil}), string(update.fields["additional_raw_null"]))

				return nil
			},
		},
		{
			PreConfig: recorder.reset,
			Config:    config("null", false, true),
			Check: func(*terraform.State) error {
				update, _ := requireEntryUpdateThenPublish(t, recorder.snapshot())
				require.JSONEq(t, "null", string(update.fields["managed"]))
				require.JSONEq(t, testJSON(map[string]any{"en-US": nil}), string(update.fields["raw_null"]))
				require.JSONEq(t, testJSON(map[string]any{"en-US": nil}), string(update.fields["additional_raw_null"]))

				entry := getTestEntry(t, server)
				require.NotContains(t, entry.Fields.Value, "managed")
				require.JSONEq(t, `{"en-US":null}`, string(entry.Fields.Value["raw_null"]))
				require.JSONEq(t, `{"en-US":null}`, string(entry.Fields.Value["additional_raw_null"]))
				require.True(t, entry.Sys.PublishedVersion.IsSet())
				require.Less(t, entry.Sys.PublishedVersion.Or(0), entry.Sys.Version)

				return nil
			},
		},
		{
			PreConfig: recorder.reset,
			Config:    config("null", false, true),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
			}},
			Check: func(*terraform.State) error {
				requireNoEntryMutations(t, recorder)

				return nil
			},
		},
	}})
}

func TestAccEntryResourceUpdateRejectsResponseOnlyField(t *testing.T) {
	t.Parallel()

	fixture := newEntryAcceptanceFixture(t)
	server, recorder := fixture.server, fixture.recorder
	fault := &entryAdditionalUpdateFieldAdapter{delegate: server, errorSink: fixture.errorSink}
	recorder.delegate = fault
	config := managedEntryConfig

	testAccMockedResource(t, recorder, resource.TestCase{Steps: []resource.TestStep{
		{Config: config("one")},
		{
			PreConfig: func() {
				recorder.reset()
				fault.shot.arm()
			},
			Config:      config("two"),
			ExpectError: regexp.MustCompile(`Unexpected entry fields`),
		},
		{
			PreConfig: func() {
				requests := recorder.snapshot()
				require.Len(t, requests, 1, "the contradictory update response must prevent publication")
				requireEntryUpdate(t, requests[0])
				require.Equal(t, "2", requests[0].version)
				require.JSONEq(t, testJSON(map[string]any{"en-US": "two"}), string(requests[0].fields["managed"]))
				require.NotContains(t, requests[0].fields, "response-only")
				recorder.reset()
			},
			Config: config("two"),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
			}},
			Check: func(*terraform.State) error {
				requireNoEntryMutations(t, recorder)

				return nil
			},
		},
	}})
}

func TestAccEntryResourceUpdatePublishRejectsResponseOnlyField(t *testing.T) {
	t.Parallel()

	fixture := newEntryAcceptanceFixture(t)
	server, recorder := fixture.server, fixture.recorder
	fault := &entryAdditionalPublishFieldAdapter{delegate: server, errorSink: fixture.errorSink}
	recorder.delegate = fault
	config := managedEntryConfig

	testAccMockedResource(t, recorder, resource.TestCase{Steps: []resource.TestStep{
		{Config: config("one")},
		{
			PreConfig: func() {
				recorder.reset()
				fault.shot.arm()
			},
			Config:      config("two"),
			ExpectError: regexp.MustCompile(`Unexpected entry fields`),
		},
		{
			PreConfig: func() {
				requireEntryUpdateThenPublish(t, recorder.snapshot())
				recorder.reset()
			},
			Config: config("two"),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
			}},
			Check: func(*terraform.State) error {
				requireNoEntryMutations(t, recorder)

				return nil
			},
		},
	}})
}

func TestAccEntryResourceMetadataReadReorderingDoesNotDrift(t *testing.T) {
	t.Parallel()

	fixture := newEntryAcceptanceFixture(t)
	server, recorder := fixture.server, fixture.recorder
	reorderedRead := &entryReorderedMetadataReadAdapter{delegate: server, errorSink: fixture.errorSink}
	recorder.delegate = reorderedRead
	config := `
resource "contentful_entry" "test" {
  space_id        = "space"
  environment_id  = "environment"
  entry_id        = "entry"
  content_type_id = "article"
  fields          = { managed = { "en-US" = jsonencode("one") } }
  metadata        = { tags = ["first", "second"] }
}
`

	testAccMockedResource(t, recorder, resource.TestCase{Steps: []resource.TestStep{
		{Config: config},
		{
			PreConfig: recorder.reset,
			Config:    config,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
			}},
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue("contentful_entry.test", tfjsonpath.New("metadata").AtMapKey("tags"), knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("first"), knownvalue.StringExact("second")})),
			},
			Check: func(*terraform.State) error {
				requireNoEntryMutations(t, recorder, "response reordering must not write or publish an Entry")

				return nil
			},
		},
	}})
}

func TestAccEntryResourceMetadataConfigReorderingIsRepresentationOnly(t *testing.T) {
	t.Parallel()

	fixture := newEntryAcceptanceFixture(t)
	server, recorder := fixture.server, fixture.recorder
	config := func(first, second string) string {
		return fmt.Sprintf(`
resource "contentful_entry" "test" {
  space_id        = "space"
  environment_id  = "environment"
  entry_id        = "entry"
  content_type_id = "article"
  fields          = { managed = { "en-US" = jsonencode("one") } }
  metadata        = { tags = [%q, %q] }
}
`, first, second)
	}

	testAccMockedResource(t, recorder, resource.TestCase{Steps: []resource.TestStep{
		{Config: config("first", "second")},
		{
			PreConfig: recorder.reset,
			Config:    config("second", "first"),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionUpdate),
			}},
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue("contentful_entry.test", tfjsonpath.New("metadata").AtMapKey("tags"), knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("second"), knownvalue.StringExact("first")})),
			},
			Check: func(*terraform.State) error {
				requireNoEntryMutations(t, recorder, "reordering metadata must not write or publish an Entry")

				entry := getTestEntry(t, server)
				metadata, ok := entry.Metadata.Get()
				require.True(t, ok)
				require.Equal(t, "first", metadata.Tags[0].Sys.ID)
				require.Equal(t, "second", metadata.Tags[1].Sys.ID)

				return nil
			},
		},
	}})
}

func TestAccEntryResourceMetadataRejectsDuplicateAssignments(t *testing.T) {
	t.Parallel()

	fixture := newEntryAcceptanceFixture(t)
	config := func(attributeName string) string {
		return fmt.Sprintf(`
resource "contentful_entry" "test" {
  space_id        = "space"
  environment_id  = "environment"
  entry_id        = "entry"
  content_type_id = "article"
  fields          = { managed = { "en-US" = jsonencode("one") } }
  metadata        = { %s = ["duplicate", "duplicate"] }
}
`, attributeName)
	}

	testAccMockedResource(t, fixture.recorder, resource.TestCase{Steps: []resource.TestStep{
		{Config: config("concepts"), ExpectError: regexp.MustCompile(`Duplicate List Value`)},
		{Config: config("tags"), ExpectError: regexp.MustCompile(`Duplicate List Value`)},
	}})

	requireNoEntryMutations(t, fixture.recorder, "invalid duplicate metadata must not mutate an Entry")
}

package provider_test

import (
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

func newEntryRegistryFixture(t *testing.T) (*entryTestFixture, *httptest.Server) {
	t.Helper()

	fixture := newEntryAcceptanceFixture(t)
	server := httptest.NewServer(fixture.recorder)
	t.Cleanup(server.Close)
	t.Setenv("CONTENTFUL_URL", server.URL)
	t.Setenv("CONTENTFUL_MANAGEMENT_ACCESS_TOKEN", "CFPAT-12345")

	return fixture, server
}

const entryRegistryConfig = `
terraform {
  required_providers {
    contentful = { source = "cysp/contentful" }
  }
}

resource "contentful_entry" "test" {
  space_id        = "space"
  environment_id  = "environment"
  entry_id        = "entry"
  content_type_id = "article"
  fields = { title = %s }
}
`

func TestAccEntryResourceRegistryV034LocalizedFields(t *testing.T) {
	skipWhenNotMocked(t)
	t.Setenv(resource.EnvTfAccProviderNamespace, "cysp")

	const address = "contentful_entry.test"

	fixture, server := newEntryRegistryFixture(t)
	factories := makeTestAccProtoV6ProviderFactories(testProviderOptionsWithHTTPServer(server)...)

	resource.Test(t, validateAcceptanceTestCase(t, resource.TestCase{
		// A GET must not supply the private version for the first post-upgrade update.
		AdditionalCLIOptions: &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: true}},
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"contentful": {
						Source:            "registry.terraform.io/cysp/contentful",
						VersionConstraint: "= 0.3.4",
					},
				},
				Config: fmt.Sprintf(entryRegistryConfig, `jsonencode({ "en-US" = "hello", "fr-FR" = "salut" })`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, tfjsonpath.New("fields").AtMapKey("title"), knownvalue.StringExact(`{"en-US":"hello","fr-FR":"salut"}`)),
					statecheck.ExpectKnownValue(address, tfjsonpath.New("published_version"), knownvalue.Int64Exact(1)),
				},
			},
			{
				PreConfig:                fixture.recorder.reset,
				Config:                   fmt.Sprintf(entryRegistryConfig, `{ "en-US" = jsonencode("hello"), "fr-FR" = jsonencode("salut") }`),
				ProtoV6ProviderFactories: factories,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionNoop),
				}},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, tfjsonpath.New("fields").AtMapKey("title").AtMapKey("fr-FR"), knownvalue.StringExact(`"salut"`)),
					statecheck.ExpectKnownValue(address, tfjsonpath.New("published_version"), knownvalue.Int64Exact(1)),
				},
				PostApplyFunc: func() { requireNoEntryMutations(t, fixture.recorder) },
			},
			{
				PreConfig:                fixture.recorder.reset,
				Config:                   fmt.Sprintf(entryRegistryConfig, `{ "en-US" = jsonencode("hi"), "fr-FR" = jsonencode("salut") }`),
				ProtoV6ProviderFactories: factories,
				PostApplyFunc: func() {
					draft, publish := requireEntryUpdateThenPublish(t, fixture.recorder.snapshot())
					require.Equal(t, "2", draft.version)
					require.Equal(t, "3", publish.version)
					require.JSONEq(t, `{"en-US":"hi","fr-FR":"salut"}`, string(draft.fields["title"]))
				},
			},
		},
	}))
}

func TestAccEntryResourceRegistryV040PendingPublication(t *testing.T) {
	skipWhenNotMocked(t)
	t.Setenv(resource.EnvTfAccProviderNamespace, "cysp")

	const address = "contentful_entry.test"

	fixture, server := newEntryRegistryFixture(t)
	fault := &entryRejectedPublishAdapter{delegate: fixture.server}
	fixture.recorder.delegate = fault

	// A confirmed draft still needs publication. Upgrading its fields must
	// retain the exact pending version without a refresh or a new draft.
	resource.Test(t, validateAcceptanceTestCase(t, resource.TestCase{
		AdditionalCLIOptions: &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: true}},
		Steps: []resource.TestStep{
			{
				PreConfig: fault.shot.arm,
				ExternalProviders: map[string]resource.ExternalProvider{
					"contentful": {
						Source:            "registry.terraform.io/cysp/contentful",
						VersionConstraint: "= 0.4.0",
					},
				},
				Config:             fmt.Sprintf(entryRegistryConfig, `jsonencode({ "en-US" = "hello", "fr-FR" = null })`),
				ExpectNonEmptyPlan: true, // The rejected publication schedules recovery.
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, tfjsonpath.New("published_version"), knownvalue.Null()),
				},
				PostApplyFunc: func() {
					_, publish := requireEntryUpdateThenPublish(t, fixture.recorder.snapshot())
					require.Equal(t, "1", publish.version)
				},
			},
			{
				PreConfig:                fixture.recorder.reset,
				Config:                   fmt.Sprintf(entryRegistryConfig, `{ "en-US" = jsonencode("hello"), "fr-FR" = jsonencode(null) }`),
				ProtoV6ProviderFactories: makeTestAccProtoV6ProviderFactories(testProviderOptionsWithHTTPServer(server)...),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
				}},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, tfjsonpath.New("fields").AtMapKey("title").AtMapKey("fr-FR"), knownvalue.StringExact("null")),
					statecheck.ExpectKnownValue(address, tfjsonpath.New("published_version"), knownvalue.Int64Exact(1)),
				},
				PostApplyFunc: func() {
					requests := fixture.recorder.snapshot()
					require.Len(t, requests, 1)
					requireEntryPublish(t, requests[0], entryTestPublishPath)
					require.Equal(t, "1", requests[0].version)
				},
			},
		},
	}))
}

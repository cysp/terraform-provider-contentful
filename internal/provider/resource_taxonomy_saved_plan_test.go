package provider_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccTaxonomySavedPlanPreservesIgnoredRelationshipDeletion(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		config        string
		attach        func(context.Context, *cmt.Server) error
		path          string
		relationships []string
	}{
		"concept": {
			config: `resource "contentful_taxonomy_concept" "test" {
  organization_id = "organization-id"
  concept_id      = "furniture"
  pref_label      = { "en-US" = %q }
  lifecycle { ignore_changes = [broader_concept_ids] }
}`,
			attach: attachRemoteConceptToConcept, path: "/taxonomy/concepts/furniture",
			relationships: []string{"broader_concept_ids"},
		},
		"scheme": {
			config: `resource "contentful_taxonomy_concept_scheme" "test" {
  organization_id   = "organization-id"
  concept_scheme_id = "products"
  pref_label        = { "en-US" = %q }
  lifecycle { ignore_changes = [concept_ids, top_concept_ids] }
}`,
			attach: attachRemoteConceptToScheme, path: "/taxonomy/concept-schemes/products",
			relationships: []string{"concept_ids", "top_concept_ids"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			runtime := newTerraformTestRuntime(t)
			ctx := t.Context()
			server := newTestCMAServer(t)
			recorder := &taxonomyRequestBodyRecorder{next: server}
			api := httptest.NewServer(recorder)
			t.Cleanup(api.Close)
			runtime.providerURL = api.URL
			run := func(args ...string) string {
				t.Helper()

				output, err := runtime.run(ctx, args...)
				require.NoError(t, err, output)

				return output
			}

			createTarget := func(label string) {
				t.Helper()

				response, err := server.Handler().PutTaxonomyConcept(ctx,
					&cm.TaxonomyConceptRequest{PrefLabel: cm.LocalizedString{"en-US": label}},
					cm.PutTaxonomyConceptParams{OrganizationID: "organization-id", TaxonomyConceptID: "remote"},
				)
				require.NoError(t, err)
				require.IsType(t, &cm.TaxonomyConcept{}, response)
			}

			createTarget("Original")
			runtime.writeConfig(t, fmt.Sprintf(test.config, "Old"))
			run("apply", "-auto-approve", "-input=false", "-no-color")
			require.NoError(t, test.attach(ctx, server))

			runtime.writeConfig(t, fmt.Sprintf(test.config, "New"))
			run("plan", "-out=update.tfplan", "-input=false", "-no-color")

			// Reusing the ID makes a stale link valid again without changing the referring resource's version.
			require.NoError(t, deleteTaxonomyConceptRemote(ctx, server, "organization-id", "remote"))
			createTarget("Replacement")
			recorder.reset()

			output, err := runtime.run(ctx, "apply", "-input=false", "-no-color", "update.tfplan")

			assert.Empty(t, recorder.matchingRequests(http.MethodGet, ""), "saved apply must not preflight the update")

			patches := recorder.matchingRequests(http.MethodPatch, test.path)
			require.Len(t, patches, 1, output)
			assert.Equal(t, "2", patches[0].version)
			assert.JSONEq(t, testJSON([]map[string]any{
				{"op": "add", "path": "/prefLabel", "value": map[string]string{"en-US": "New"}},
			}), string(patches[0].body))
			require.Error(t, err, output)

			// Inspect the state saved with the diagnostic before a refresh can repair it.
			var state tfjson.State
			require.NoError(t, json.Unmarshal([]byte(run("show", "-json")), &state))
			require.NotNil(t, state.Values)
			require.NotNil(t, state.Values.RootModule)
			require.Len(t, state.Values.RootModule.Resources, 1)
			instance := state.Values.RootModule.Resources[0]
			assert.False(t, instance.Tainted)
			assert.Equal(t, map[string]any{"en-US": "New"}, instance.AttributeValues["pref_label"])

			for _, attribute := range test.relationships {
				assert.Contains(t, output, attribute+" response differed meaningfully")
				assert.Equal(t, []any{}, instance.AttributeValues[attribute])
			}

			run("plan", "-detailed-exitcode", "-input=false", "-no-color")

			// Disable refresh so neither it nor a fallback GET can hide a lost recovery version.
			recorder.reset()
			run("destroy", "-refresh=false", "-auto-approve", "-input=false", "-no-color")
			assert.Empty(t, recorder.matchingRequests(http.MethodGet, ""))

			deletes := recorder.matchingRequests(http.MethodDelete, test.path)
			require.Len(t, deletes, 1)
			assert.Equal(t, "3", deletes[0].version)
		})
	}
}

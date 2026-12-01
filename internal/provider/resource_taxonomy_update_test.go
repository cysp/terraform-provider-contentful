package provider_test

import (
	"maps"
	"net/http"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaxonomyResourceUpdatePatchesWithPriorVersion(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		typeName, idAttribute, id, endpoint string
		schema                              schema.Schema
		response                            any
	}{
		{
			typeName: "contentful_taxonomy_concept", idAttribute: "concept_id", id: "furniture",
			endpoint: "/organizations/org/taxonomy/concepts/furniture", schema: provider.TaxonomyConceptResourceSchema(t.Context()),
			response: &cm.TaxonomyConcept{
				Sys:       cm.TaxonomyConceptSys{Type: "TaxonomyConcept", ID: "furniture", Organization: cm.NewOrganizationLink("org"), Version: 18},
				PrefLabel: cm.LocalizedString{"en-US": "Updated"},
			},
		},
		{
			typeName: "contentful_taxonomy_concept_scheme", idAttribute: "concept_scheme_id", id: "products",
			endpoint: "/organizations/org/taxonomy/concept-schemes/products", schema: provider.TaxonomyConceptSchemeResourceSchema(t.Context()),
			response: &cm.TaxonomyConceptScheme{
				Sys:       cm.TaxonomyConceptSchemeSys{Type: "TaxonomyConceptScheme", ID: "products", Organization: cm.NewOrganizationLink("org"), Version: 18},
				PrefLabel: cm.LocalizedString{"en-US": "Updated"},
			},
		},
	} {
		t.Run(test.typeName, func(t *testing.T) {
			t.Parallel()

			recorder := &taxonomyRequestBodyRecorder{next: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(testJSON(test.response)))
			})}
			protocol := configuredProtocolServer(t, recorder)
			config := map[string]any{"organization_id": "org", test.idAttribute: test.id, "pref_label": map[string]string{"en-US": "Updated"}}
			configuration := mutationEndpointDynamicValue(t, test.schema, config)
			attributes := maps.Clone(config)
			attributes["id"] = "org/" + test.id
			planned := mutationEndpointDynamicValue(t, test.schema, attributes)
			attributes["pref_label"] = map[string]string{"en-US": "Original"}
			prior := mutationEndpointDynamicValue(t, test.schema, attributes)

			applied, err := protocol.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
				TypeName: test.typeName, Config: &configuration, PriorState: &prior, PlannedState: &planned, PlannedPrivate: privateVersionBytes(t, 17),
			})
			require.NoError(t, err)
			require.Empty(t, applied.Diagnostics)

			recorder.mu.Lock()
			defer recorder.mu.Unlock()

			require.Len(t, recorder.requests, 1)
			request := recorder.requests[0]
			assert.Equal(t, http.MethodPatch, request.method)
			assert.Equal(t, test.endpoint, request.path)
			assert.Equal(t, "17", request.version)
			assert.JSONEq(t, testJSON([]map[string]any{{
				"op": "add", "path": "/prefLabel", "value": map[string]string{"en-US": "Updated"},
			}}), string(request.body))
		})
	}
}

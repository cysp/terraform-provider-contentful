package provider_test

import (
	"io"
	"maps"
	"net/http"
	"slices"
	"sync"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type taxonomyLabelEdit struct {
	typeName, endpoint, idAttribute, id string
	priorLabel, updatedLabel            string
	schema                              schema.Schema
	configuredCollections               map[string]any
	priorComputed                       map[string]any
	response                            any
}

func TestTaxonomyResourceUpdatePatchesWithPriorVersion(t *testing.T) {
	t.Parallel()

	for _, test := range []taxonomyLabelEdit{
		{
			typeName: "contentful_taxonomy_concept", idAttribute: "concept_id", id: "furniture",
			endpoint: "/organizations/organization-id/taxonomy/concepts/furniture", schema: provider.TaxonomyConceptResourceSchema(t.Context()),
			priorLabel: "Furniture", updatedLabel: "Home furniture",
			priorComputed: map[string]any{
				"alt_labels": map[string][]string{"en-US": {}}, "hidden_labels": map[string][]string{"en-US": {}},
				"notations": []string{}, "broader_concept_ids": []string{}, "related_concept_ids": []string{}, "concept_scheme_ids": []string{},
			},
			response: &cm.TaxonomyConcept{
				Sys:       cm.TaxonomyConceptSys{Type: "TaxonomyConcept", ID: "furniture", Organization: cm.NewOrganizationLink("organization-id"), Version: 18},
				PrefLabel: cm.LocalizedString{"en-US": "Home furniture"},
			},
		},
		{
			typeName: "contentful_taxonomy_concept_scheme", idAttribute: "concept_scheme_id", id: "products",
			endpoint: "/organizations/organization-id/taxonomy/concept-schemes/products", schema: provider.TaxonomyConceptSchemeResourceSchema(t.Context()),
			priorLabel: "Products", updatedLabel: "Home products",
			configuredCollections: map[string]any{"top_concept_ids": []string{}, "concept_ids": []string{}},
			priorComputed:         map[string]any{"total_concepts": 0},
			response: &cm.TaxonomyConceptScheme{
				Sys:       cm.TaxonomyConceptSchemeSys{Type: "TaxonomyConceptScheme", ID: "products", Organization: cm.NewOrganizationLink("organization-id"), Version: 18},
				PrefLabel: cm.LocalizedString{"en-US": "Home products"},
			},
		},
	} {
		for scenario, attempts := range map[string]int{"direct": 1, "rate limited": 2} {
			t.Run(test.typeName+"/"+scenario, func(t *testing.T) {
				t.Parallel()

				type request struct {
					method, target string
					versions       []string
					body           string
					readErr        error
				}

				var history struct {
					mu       sync.Mutex
					requests []request
				}

				response := []byte(testJSON(test.response))
				protocol := configuredProtocolServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, err := io.ReadAll(r.Body)

					history.mu.Lock()
					history.requests = append(history.requests, request{
						method: r.Method, target: r.URL.RequestURI(), versions: slices.Clone(r.Header.Values("X-Contentful-Version")),
						body: string(body), readErr: err,
					})
					attempt := len(history.requests)
					history.mu.Unlock()

					if attempts == 2 && attempt == 1 {
						w.Header().Set("Retry-After", "0")
						w.WriteHeader(http.StatusTooManyRequests)

						return
					}

					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write(response)
				}))
				edit := test.planUpdate(t, protocol)

				history.mu.Lock()
				history.requests = nil
				history.mu.Unlock()

				applied, err := protocol.ApplyResourceChange(t.Context(), edit)
				require.NoError(t, err)
				require.Empty(t, applied.Diagnostics)

				history.mu.Lock()
				defer history.mu.Unlock()

				require.Len(t, history.requests, attempts)

				for _, got := range history.requests {
					require.NoError(t, got.readErr)
					assert.Equal(t, http.MethodPatch, got.method)
					assert.Equal(t, test.endpoint, got.target)
					assert.Equal(t, []string{"17"}, got.versions)
					assert.JSONEq(t, testJSON([]map[string]any{{
						"op": "add", "path": "/prefLabel", "value": map[string]string{"en-US": test.updatedLabel},
					}}), got.body)
				}
			})
		}
	}
}

func (edit taxonomyLabelEdit) planUpdate(t *testing.T, protocol tfprotov6.ProviderServer) *tfprotov6.ApplyResourceChangeRequest {
	t.Helper()

	identity := map[string]any{"organization_id": "organization-id", edit.idAttribute: edit.id}
	config := maps.Clone(identity)
	maps.Copy(config, edit.configuredCollections)
	config["pref_label"] = map[string]string{"en-US": edit.updatedLabel}
	configuration := mutationEndpointDynamicValue(t, edit.schema, config)

	attributes := maps.Clone(config)
	attributes["id"] = "organization-id/" + edit.id
	maps.Copy(attributes, edit.priorComputed)
	proposed := mutationEndpointDynamicValue(t, edit.schema, attributes)
	attributes["pref_label"] = map[string]string{"en-US": edit.priorLabel}
	prior := mutationEndpointDynamicValue(t, edit.schema, attributes)

	plan, err := protocol.PlanResourceChange(t.Context(), &tfprotov6.PlanResourceChangeRequest{
		TypeName: edit.typeName, Config: &configuration, PriorState: &prior, ProposedNewState: &proposed,
		PriorPrivate:  privateVersionBytes(t, 17),
		PriorIdentity: &tfprotov6.ResourceIdentityData{IdentityData: &tfprotov6.DynamicValue{JSON: []byte(testJSON(identity))}},
	})
	require.NoError(t, err)
	require.Empty(t, plan.Diagnostics)

	return &tfprotov6.ApplyResourceChangeRequest{
		TypeName: edit.typeName, Config: &configuration, PriorState: &prior,
		PlannedState: plan.PlannedState, PlannedPrivate: plan.PlannedPrivate, PlannedIdentity: plan.PlannedIdentity,
	}
}

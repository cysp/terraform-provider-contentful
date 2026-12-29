//nolint:testpackage // Resource lifecycle methods are intentionally tested through their package-local implementations.
package provider

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaxonomyConceptUpdateRequestConversionErrorStopsBeforeAPIRequest(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	prior := taxonomyConceptUpdatePlan()
	prior.ConceptSchemeIDs = types.SetValueMust(types.StringType, nil)
	model := taxonomyConceptUpdatePlan()
	model.AltLabels = types.MapValueMust(types.ListType{ElemType: types.StringType}, map[string]attr.Value{
		"en-US": types.ListUnknown(types.StringType),
	})

	assertTaxonomyUpdateRequestConversionErrorStopsBeforeAPIRequest(
		t,
		prior,
		model,
		path.Root("alt_labels").AtMapKey("en-US"),
		TaxonomyConceptResourceSchema(ctx),
		func(client *cm.Client, request resource.UpdateRequest, response *resource.UpdateResponse) {
			implementation := taxonomyConceptResource{providerData: ContentfulProviderData{client: client}}
			implementation.Update(ctx, request, response)
		},
	)
}

func TestTaxonomyConceptSchemeUpdateRequestConversionErrorStopsBeforeAPIRequest(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	prior := taxonomyConceptSchemeUpdatePlan()
	prior.TotalConcepts = types.Int64Value(0)
	resourceSchema := TaxonomyConceptSchemeResourceSchema(ctx)
	update := func(client *cm.Client, request resource.UpdateRequest, response *resource.UpdateResponse) {
		implementation := taxonomyConceptSchemeResource{providerData: ContentfulProviderData{client: client}}
		implementation.Update(ctx, request, response)
	}

	t.Run("unknown top concept ID", func(t *testing.T) {
		t.Parallel()

		model := taxonomyConceptSchemeUpdatePlan()
		model.TopConceptIDs = types.ListValueMust(types.StringType, []attr.Value{types.StringUnknown()})

		assertTaxonomyUpdateRequestConversionErrorStopsBeforeAPIRequest(t, prior, model, path.Root("top_concept_ids").AtListIndex(0), resourceSchema, update)
	})

	t.Run("unknown URI", func(t *testing.T) {
		t.Parallel()

		model := taxonomyConceptSchemeUpdatePlan()
		model.URI = types.StringUnknown()

		assertTaxonomyUpdateRequestConversionErrorStopsBeforeAPIRequest(t, prior, model, path.Root("uri"), resourceSchema, update)
	})
}

func assertTaxonomyUpdateRequestConversionErrorStopsBeforeAPIRequest(
	t *testing.T,
	prior, model any,
	wantPath path.Path,
	resourceSchema schema.Schema,
	update func(*cm.Client, resource.UpdateRequest, *resource.UpdateResponse),
) {
	t.Helper()

	ctx := t.Context()
	client, requestCount := mutationRequestCountingClient(t)

	plan := tfsdk.Plan{Schema: resourceSchema}
	require.False(t, plan.Set(ctx, model).HasError())

	state := tfsdk.State{Schema: resourceSchema}
	require.False(t, state.Set(ctx, prior).HasError())

	config := tfsdk.Config{Schema: resourceSchema}
	config.Raw = plan.Raw

	response := resource.UpdateResponse{State: state}
	update(client, resource.UpdateRequest{Config: config, Plan: plan, State: state}, &response)

	assert.Zero(t, requestCount.Load())
	assert.Equal(t, []string{wantPath.String()}, attributeDiagnosticPaths(t, response.Diagnostics))
	assert.True(t, state.Raw.Equal(response.State.Raw))
}

func taxonomyConceptUpdatePlan() TaxonomyConceptModel {
	listType := types.ListType{ElemType: types.StringType}

	return TaxonomyConceptModel{
		IDIdentityModel:   NewIDIdentityModelFromMultipartID("organization", "concept"),
		OrganizationID:    types.StringValue("organization"),
		ConceptID:         types.StringValue("concept"),
		URI:               types.StringNull(),
		PrefLabel:         types.MapValueMust(types.StringType, map[string]attr.Value{"en-US": types.StringValue("Concept")}),
		AltLabels:         types.MapNull(listType),
		HiddenLabels:      types.MapNull(listType),
		Notations:         types.ListNull(types.StringType),
		Note:              types.MapNull(types.StringType),
		ChangeNote:        types.MapNull(types.StringType),
		Definition:        types.MapNull(types.StringType),
		EditorialNote:     types.MapNull(types.StringType),
		Example:           types.MapNull(types.StringType),
		HistoryNote:       types.MapNull(types.StringType),
		ScopeNote:         types.MapNull(types.StringType),
		BroaderConceptIDs: types.ListNull(types.StringType),
		RelatedConceptIDs: types.ListNull(types.StringType),
		ConceptSchemeIDs:  types.SetUnknown(types.StringType),
		Timeouts:          TimeoutsNull(),
	}
}

func taxonomyConceptSchemeUpdatePlan() TaxonomyConceptSchemeModel {
	return TaxonomyConceptSchemeModel{
		IDIdentityModel: NewIDIdentityModelFromMultipartID("organization", "scheme"),
		OrganizationID:  types.StringValue("organization"),
		ConceptSchemeID: types.StringValue("scheme"),
		URI:             types.StringNull(),
		PrefLabel:       types.MapValueMust(types.StringType, map[string]attr.Value{"en-US": types.StringValue("Scheme")}),
		Definition:      types.MapNull(types.StringType),
		TopConceptIDs:   types.ListNull(types.StringType),
		ConceptIDs:      types.ListNull(types.StringType),
		TotalConcepts:   types.Int64Unknown(),
		Timeouts:        TimeoutsNull(),
	}
}

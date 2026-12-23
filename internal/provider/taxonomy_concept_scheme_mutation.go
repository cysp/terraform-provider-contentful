package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type preparedTaxonomyConceptSchemeMutation struct {
	plan TaxonomyConceptSchemeModel
}

func prepareTaxonomyConceptSchemeMutation(config, plan TaxonomyConceptSchemeModel) (preparedTaxonomyConceptSchemeMutation, diag.Diagnostics) {
	diags := diag.Diagnostics{}
	validateTaxonomyCollection(config.TopConceptIDs, plan.TopConceptIDs, path.Root("top_concept_ids"), &diags)
	validateTaxonomyCollection(config.ConceptIDs, plan.ConceptIDs, path.Root("concept_ids"), &diags)

	return preparedTaxonomyConceptSchemeMutation{plan: plan}, diags
}

func (prepared preparedTaxonomyConceptSchemeMutation) PatchFromState(ctx context.Context, state TaxonomyConceptSchemeModel) (cm.TaxonomyPatch, diag.Diagnostics) {
	desired, desiredDiags := prepared.planRequest(ctx)
	diags := diag.Diagnostics{}
	diags.Append(desiredDiags...)

	if diags.HasError() {
		return nil, diags
	}

	current, currentDiags := prepared.request(ctx, state)
	diags.Append(currentDiags...)

	if diags.HasError() {
		return nil, diags
	}

	patch, err := taxonomyPatch(&current, &desired)
	if err != nil {
		diags.Append(taxonomyPatchErrorDiagnostics("taxonomy concept scheme", err)...)
	}

	return patch, diags
}

func (prepared preparedTaxonomyConceptSchemeMutation) NoopState(state TaxonomyConceptSchemeModel) TaxonomyConceptSchemeModel {
	data := state
	data.IDIdentityModel = prepared.plan.IDIdentityModel
	data.TaxonomyConceptSchemeIdentityModel = prepared.plan.TaxonomyConceptSchemeIdentityModel
	data.Timeouts = prepared.plan.Timeouts

	return prepared.withPlannedValues(data)
}

func (prepared preparedTaxonomyConceptSchemeMutation) ProjectResponse(ctx context.Context, response cm.TaxonomyConceptScheme) (TaxonomyConceptSchemeModel, diag.Diagnostics, diag.Diagnostics, bool) {
	data, responseDiags := NewTaxonomyConceptSchemeModelFromResponse(ctx, response)

	data.Timeouts = prepared.plan.Timeouts
	if responseDiags.HasError() {
		return data, responseDiags, nil, false
	}

	const resourceName = "taxonomy concept scheme"

	consistencyDiags := diag.Diagnostics{}
	checkTaxonomyMutationIdentity(resourceName, path.Root("organization_id"), prepared.plan.OrganizationID, data.OrganizationID, &consistencyDiags)
	checkTaxonomyMutationIdentity(resourceName, path.Root("concept_scheme_id"), prepared.plan.ConceptSchemeID, data.ConceptSchemeID, &consistencyDiags)
	identityConfirmed := !consistencyDiags.HasError()

	data.OrganizationID, data.ConceptSchemeID = prepared.plan.OrganizationID, prepared.plan.ConceptSchemeID
	data.IDIdentityModel = NewIDIdentityModelFromMultipartID(prepared.plan.OrganizationID.ValueString(), prepared.plan.ConceptSchemeID.ValueString())

	compareTaxonomyMutationValue(resourceName, "uri", prepared.plan.URI, data.URI, &consistencyDiags)
	compareTaxonomyMutationValue(resourceName, "pref_label", prepared.plan.PrefLabel, data.PrefLabel, &consistencyDiags)
	compareTaxonomyNullableLocalizedStringMutationValue(resourceName, "definition", prepared.plan.Definition, data.Definition, &consistencyDiags)

	if taxonomyKnownPlanValue(prepared.plan.TopConceptIDs) {
		compareTaxonomyMutationValue(resourceName, "top_concept_ids", prepared.plan.TopConceptIDs, data.TopConceptIDs, &consistencyDiags)
	}

	if taxonomyKnownPlanValue(prepared.plan.ConceptIDs) {
		compareTaxonomyMutationValue(resourceName, "concept_ids", prepared.plan.ConceptIDs, data.ConceptIDs, &consistencyDiags)
	}

	if !consistencyDiags.HasError() {
		data = prepared.withPlannedValues(data)
	}

	return data, responseDiags, consistencyDiags, identityConfirmed
}

func (prepared preparedTaxonomyConceptSchemeMutation) withPlannedValues(data TaxonomyConceptSchemeModel) TaxonomyConceptSchemeModel {
	data.URI = prepared.plan.URI
	data.PrefLabel = prepared.plan.PrefLabel
	data.Definition = prepared.plan.Definition

	if taxonomyKnownPlanValue(prepared.plan.TopConceptIDs) {
		data.TopConceptIDs = prepared.plan.TopConceptIDs
	}

	if taxonomyKnownPlanValue(prepared.plan.ConceptIDs) {
		data.ConceptIDs = prepared.plan.ConceptIDs
	}

	return data
}

func (prepared preparedTaxonomyConceptSchemeMutation) planRequest(ctx context.Context) (cm.TaxonomyConceptSchemeRequest, diag.Diagnostics) {
	return prepared.request(ctx, prepared.plan)
}

func (prepared preparedTaxonomyConceptSchemeMutation) request(ctx context.Context, model TaxonomyConceptSchemeModel) (cm.TaxonomyConceptSchemeRequest, diag.Diagnostics) {
	if !taxonomyKnownPlanValue(prepared.plan.TopConceptIDs) {
		model.TopConceptIDs = types.ListNull(types.StringType)
	}

	if !taxonomyKnownPlanValue(prepared.plan.ConceptIDs) {
		model.ConceptIDs = types.ListNull(types.StringType)
	}

	return model.ToRequest(ctx)
}

func newTaxonomyConceptSchemeRefreshState(ctx context.Context, prior TaxonomyConceptSchemeModel, response cm.TaxonomyConceptScheme) (TaxonomyConceptSchemeModel, diag.Diagnostics) {
	data, diags := NewTaxonomyConceptSchemeModelFromResponse(ctx, response)
	if diags.HasError() {
		return data, diags
	}

	data.Definition = taxonomyNullableLocalizedStringAfterRefresh(prior.Definition, data.Definition)
	data.Timeouts = prior.Timeouts

	return data, diags
}

package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type taxonomyConceptSchemeConfiguredCollections struct {
	topConceptIDs bool
	conceptIDs    bool
}

type preparedTaxonomyConceptSchemeMutation struct {
	plan       TaxonomyConceptSchemeModel
	configured taxonomyConceptSchemeConfiguredCollections
}

func prepareTaxonomyConceptSchemeMutation(config, plan TaxonomyConceptSchemeModel) (preparedTaxonomyConceptSchemeMutation, diag.Diagnostics) {
	prepared := preparedTaxonomyConceptSchemeMutation{plan: plan}
	diags := diag.Diagnostics{}
	prepared.configured.topConceptIDs = taxonomyCollectionConfigured(config.TopConceptIDs, plan.TopConceptIDs, path.Root("top_concept_ids"), &diags)
	prepared.configured.conceptIDs = taxonomyCollectionConfigured(config.ConceptIDs, plan.ConceptIDs, path.Root("concept_ids"), &diags)

	return prepared, diags
}

func (prepared preparedTaxonomyConceptSchemeMutation) PatchFromState(ctx context.Context, state TaxonomyConceptSchemeModel) (cm.TaxonomyPatch, diag.Diagnostics) {
	desired, desiredDiags := prepared.planRequest(ctx)
	diags := diag.Diagnostics{}
	diags.Append(desiredDiags...)

	if diags.HasError() {
		return nil, diags
	}

	current, currentDiags := prepared.stateRequest(ctx, state)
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
	data.URI = prepared.plan.URI
	data.PrefLabel = prepared.plan.PrefLabel

	data.Definition = prepared.plan.Definition
	if taxonomyKnownPlanValue(prepared.plan.TopConceptIDs) {
		data.TopConceptIDs = prepared.plan.TopConceptIDs
	}

	if taxonomyKnownPlanValue(prepared.plan.ConceptIDs) {
		data.ConceptIDs = prepared.plan.ConceptIDs
	}

	data.Timeouts = prepared.plan.Timeouts

	return data
}

func (prepared preparedTaxonomyConceptSchemeMutation) ProjectResponse(ctx context.Context, response cm.TaxonomyConceptScheme) (TaxonomyConceptSchemeModel, diag.Diagnostics, diag.Diagnostics, bool) {
	data, responseDiags := NewTaxonomyConceptSchemeModelFromResponse(ctx, response)

	data.Timeouts = prepared.plan.Timeouts
	if responseDiags.HasError() {
		return data, responseDiags, nil, false
	}

	consistencyDiags := diag.Diagnostics{}
	mismatch := taxonomyMutationIdentityConsistency("taxonomy concept scheme", path.Root("organization_id"), prepared.plan.OrganizationID, data.OrganizationID, &consistencyDiags)
	mismatch = taxonomyMutationIdentityConsistency("taxonomy concept scheme", path.Root("concept_scheme_id"), prepared.plan.ConceptSchemeID, data.ConceptSchemeID, &consistencyDiags) || mismatch
	identityConfirmed := !mismatch
	data.OrganizationID, data.ConceptSchemeID = prepared.plan.OrganizationID, prepared.plan.ConceptSchemeID
	data.IDIdentityModel = NewIDIdentityModelFromMultipartID(prepared.plan.OrganizationID.ValueString(), prepared.plan.ConceptSchemeID.ValueString())

	candidate := data

	compare := func(name string, valuePath path.Path, planned, remote attr.Value) bool {
		if compareTaxonomyMutationValue("taxonomy concept scheme", name, valuePath, planned, remote, &consistencyDiags) {
			return true
		}

		mismatch = true

		return false
	}
	compareNullableLocalizedString := func(name string, valuePath path.Path, planned, remote types.Map) bool {
		if compareTaxonomyNullableLocalizedStringMutationValue("taxonomy concept scheme", name, valuePath, planned, remote, &consistencyDiags) {
			return true
		}

		mismatch = true

		return false
	}

	if compare("uri", path.Root("uri"), prepared.plan.URI, data.URI) {
		candidate.URI = prepared.plan.URI
	}

	if compare("pref_label", path.Root("pref_label"), prepared.plan.PrefLabel, data.PrefLabel) {
		candidate.PrefLabel = prepared.plan.PrefLabel
	}

	if compareNullableLocalizedString("definition", path.Root("definition"), prepared.plan.Definition, data.Definition) {
		candidate.Definition = prepared.plan.Definition
	}

	if taxonomyKnownPlanValue(prepared.plan.TopConceptIDs) {
		if compare("top_concept_ids", path.Root("top_concept_ids"), prepared.plan.TopConceptIDs, data.TopConceptIDs) {
			candidate.TopConceptIDs = prepared.plan.TopConceptIDs
		}
	}

	if taxonomyKnownPlanValue(prepared.plan.ConceptIDs) {
		if compare("concept_ids", path.Root("concept_ids"), prepared.plan.ConceptIDs, data.ConceptIDs) {
			candidate.ConceptIDs = prepared.plan.ConceptIDs
		}
	}

	if !mismatch {
		data = candidate
	}

	return data, responseDiags, consistencyDiags, identityConfirmed
}

func (prepared preparedTaxonomyConceptSchemeMutation) planRequest(ctx context.Context) (cm.TaxonomyConceptSchemeRequest, diag.Diagnostics) {
	model := prepared.plan
	if !prepared.configured.topConceptIDs && !taxonomyKnownPlanValue(model.TopConceptIDs) {
		model.TopConceptIDs = types.ListNull(types.StringType)
	}

	if !prepared.configured.conceptIDs && !taxonomyKnownPlanValue(model.ConceptIDs) {
		model.ConceptIDs = types.ListNull(types.StringType)
	}

	return taxonomyConceptSchemeRequestFromModel(ctx, model)
}

func (prepared preparedTaxonomyConceptSchemeMutation) stateRequest(ctx context.Context, state TaxonomyConceptSchemeModel) (cm.TaxonomyConceptSchemeRequest, diag.Diagnostics) {
	if !prepared.configured.topConceptIDs {
		state.TopConceptIDs = types.ListNull(types.StringType)
	}

	if !prepared.configured.conceptIDs {
		state.ConceptIDs = types.ListNull(types.StringType)
	}

	return taxonomyConceptSchemeRequestFromModel(ctx, state)
}

func taxonomyConceptSchemeRequestFromModel(ctx context.Context, model TaxonomyConceptSchemeModel) (cm.TaxonomyConceptSchemeRequest, diag.Diagnostics) {
	request, diags := model.ToRequest(ctx)
	if diags.HasError() {
		return cm.TaxonomyConceptSchemeRequest{}, diags
	}

	if model.TopConceptIDs.IsNull() {
		request.TopConcepts = nil
	}

	if model.ConceptIDs.IsNull() {
		request.Concepts = nil
	}

	return request, nil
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

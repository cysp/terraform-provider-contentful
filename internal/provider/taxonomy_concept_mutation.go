package provider

import (
	"context"
	"fmt"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type preparedTaxonomyConceptMutation struct {
	plan TaxonomyConceptModel
}

func prepareTaxonomyConceptMutation(config, plan TaxonomyConceptModel) (preparedTaxonomyConceptMutation, diag.Diagnostics) {
	diags := diag.Diagnostics{}
	validateTaxonomyCollection(config.AltLabels, plan.AltLabels, path.Root("alt_labels"), &diags)
	validateTaxonomyCollection(config.HiddenLabels, plan.HiddenLabels, path.Root("hidden_labels"), &diags)
	validateTaxonomyCollection(config.Notations, plan.Notations, path.Root("notations"), &diags)
	validateTaxonomyCollection(config.BroaderConceptIDs, plan.BroaderConceptIDs, path.Root("broader_concept_ids"), &diags)
	validateTaxonomyCollection(config.RelatedConceptIDs, plan.RelatedConceptIDs, path.Root("related_concept_ids"), &diags)

	return preparedTaxonomyConceptMutation{plan: plan}, diags
}

func (prepared preparedTaxonomyConceptMutation) PatchFromState(ctx context.Context, state TaxonomyConceptModel) (cm.TaxonomyPatch, diag.Diagnostics) {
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

	// Adding empty lists for preferred locales can make different Terraform
	// maps encode identically. Exclude a changed map from the
	// comparison baseline so the patch includes its desired value. Equivalent
	// maps still need the wire comparison when preferred locales change.
	if taxonomyKnownPlanValue(prepared.plan.AltLabels) {
		equal, _ := taxonomyLabelMapsEquivalentAt(prepared.plan.AltLabels, state.AltLabels, prepared.plan.PrefLabel, path.Root("alt_labels"))
		if !equal {
			current.AltLabels.Reset()
		}
	}

	if taxonomyKnownPlanValue(prepared.plan.HiddenLabels) {
		equal, _ := taxonomyLabelMapsEquivalentAt(prepared.plan.HiddenLabels, state.HiddenLabels, prepared.plan.PrefLabel, path.Root("hidden_labels"))
		if !equal {
			current.HiddenLabels.Reset()
		}
	}

	patch, err := taxonomyPatch(&current, &desired)
	if err != nil {
		diags.Append(taxonomyPatchErrorDiagnostics("taxonomy concept", err)...)
	}

	return patch, diags
}

func (prepared preparedTaxonomyConceptMutation) NoopState(state TaxonomyConceptModel) TaxonomyConceptModel {
	data := state
	data.IDIdentityModel = prepared.plan.IDIdentityModel
	data.TaxonomyConceptIdentityModel = prepared.plan.TaxonomyConceptIdentityModel
	data.Timeouts = prepared.plan.Timeouts

	return prepared.withPlannedValues(data)
}

func (prepared preparedTaxonomyConceptMutation) ProjectResponse(ctx context.Context, response cm.TaxonomyConcept) (TaxonomyConceptModel, diag.Diagnostics, diag.Diagnostics, bool) {
	data, responseDiags := NewTaxonomyConceptModelFromResponse(ctx, response)

	data.Timeouts = prepared.plan.Timeouts
	if responseDiags.HasError() {
		return data, responseDiags, nil, false
	}

	const resourceName = "taxonomy concept"

	consistencyDiags := diag.Diagnostics{}
	checkTaxonomyMutationIdentity(resourceName, path.Root("organization_id"), prepared.plan.OrganizationID, data.OrganizationID, &consistencyDiags)
	checkTaxonomyMutationIdentity(resourceName, path.Root("concept_id"), prepared.plan.ConceptID, data.ConceptID, &consistencyDiags)
	identityConfirmed := !consistencyDiags.HasError()

	data.OrganizationID, data.ConceptID = prepared.plan.OrganizationID, prepared.plan.ConceptID
	data.IDIdentityModel = NewIDIdentityModelFromMultipartID(prepared.plan.OrganizationID.ValueString(), prepared.plan.ConceptID.ValueString())

	compareTaxonomyMutationValue(resourceName, "uri", prepared.plan.URI, data.URI, &consistencyDiags)
	compareTaxonomyMutationValue(resourceName, "pref_label", prepared.plan.PrefLabel, data.PrefLabel, &consistencyDiags)

	if taxonomyKnownPlanValue(prepared.plan.AltLabels) {
		compareTaxonomyLabelMutationValue("alt_labels", prepared.plan.AltLabels, data.AltLabels, prepared.plan.PrefLabel, &consistencyDiags)
	}

	if taxonomyKnownPlanValue(prepared.plan.HiddenLabels) {
		compareTaxonomyLabelMutationValue("hidden_labels", prepared.plan.HiddenLabels, data.HiddenLabels, prepared.plan.PrefLabel, &consistencyDiags)
	}

	if taxonomyKnownPlanValue(prepared.plan.Notations) {
		compareTaxonomyMutationValue(resourceName, "notations", prepared.plan.Notations, data.Notations, &consistencyDiags)
	}

	for _, field := range []struct {
		name            string
		planned, remote types.Map
	}{
		{"note", prepared.plan.Note, data.Note},
		{"change_note", prepared.plan.ChangeNote, data.ChangeNote},
		{"definition", prepared.plan.Definition, data.Definition},
		{"editorial_note", prepared.plan.EditorialNote, data.EditorialNote},
		{"example", prepared.plan.Example, data.Example},
		{"history_note", prepared.plan.HistoryNote, data.HistoryNote},
		{"scope_note", prepared.plan.ScopeNote, data.ScopeNote},
	} {
		compareTaxonomyNullableLocalizedStringMutationValue(resourceName, field.name, field.planned, field.remote, &consistencyDiags)
	}

	if taxonomyKnownPlanValue(prepared.plan.BroaderConceptIDs) {
		compareTaxonomyMutationValue(resourceName, "broader_concept_ids", prepared.plan.BroaderConceptIDs, data.BroaderConceptIDs, &consistencyDiags)
	}

	if taxonomyKnownPlanValue(prepared.plan.RelatedConceptIDs) {
		compareTaxonomyMutationValue(resourceName, "related_concept_ids", prepared.plan.RelatedConceptIDs, data.RelatedConceptIDs, &consistencyDiags)
	}

	if !consistencyDiags.HasError() {
		data = prepared.withPlannedValues(data)
	}

	return data, responseDiags, consistencyDiags, identityConfirmed
}

func (prepared preparedTaxonomyConceptMutation) withPlannedValues(data TaxonomyConceptModel) TaxonomyConceptModel {
	data.URI = prepared.plan.URI
	data.PrefLabel = prepared.plan.PrefLabel
	data.Note = prepared.plan.Note
	data.ChangeNote = prepared.plan.ChangeNote
	data.Definition = prepared.plan.Definition
	data.EditorialNote = prepared.plan.EditorialNote
	data.Example = prepared.plan.Example
	data.HistoryNote = prepared.plan.HistoryNote
	data.ScopeNote = prepared.plan.ScopeNote

	if taxonomyKnownPlanValue(prepared.plan.AltLabels) {
		data.AltLabels = prepared.plan.AltLabels
	}

	if taxonomyKnownPlanValue(prepared.plan.HiddenLabels) {
		data.HiddenLabels = prepared.plan.HiddenLabels
	}

	if taxonomyKnownPlanValue(prepared.plan.Notations) {
		data.Notations = prepared.plan.Notations
	}

	if taxonomyKnownPlanValue(prepared.plan.BroaderConceptIDs) {
		data.BroaderConceptIDs = prepared.plan.BroaderConceptIDs
	}

	if taxonomyKnownPlanValue(prepared.plan.RelatedConceptIDs) {
		data.RelatedConceptIDs = prepared.plan.RelatedConceptIDs
	}

	return data
}

func (prepared preparedTaxonomyConceptMutation) planRequest(ctx context.Context) (cm.TaxonomyConceptRequest, diag.Diagnostics) {
	return prepared.request(ctx, prepared.plan)
}

func (prepared preparedTaxonomyConceptMutation) request(ctx context.Context, model TaxonomyConceptModel) (cm.TaxonomyConceptRequest, diag.Diagnostics) {
	if !taxonomyKnownPlanValue(prepared.plan.AltLabels) {
		model.AltLabels = types.MapNull(types.ListType{ElemType: types.StringType})
	}

	if !taxonomyKnownPlanValue(prepared.plan.HiddenLabels) {
		model.HiddenLabels = types.MapNull(types.ListType{ElemType: types.StringType})
	}

	if !taxonomyKnownPlanValue(prepared.plan.Notations) {
		model.Notations = types.ListNull(types.StringType)
	}

	if !taxonomyKnownPlanValue(prepared.plan.BroaderConceptIDs) {
		model.BroaderConceptIDs = types.ListNull(types.StringType)
	}

	if !taxonomyKnownPlanValue(prepared.plan.RelatedConceptIDs) {
		model.RelatedConceptIDs = types.ListNull(types.StringType)
	}

	return model.ToRequest(ctx)
}

func newTaxonomyConceptRefreshState(ctx context.Context, prior TaxonomyConceptModel, response cm.TaxonomyConcept) (TaxonomyConceptModel, diag.Diagnostics) {
	data, diags := NewTaxonomyConceptModelFromResponse(ctx, response)
	if diags.HasError() {
		return data, diags
	}

	data.AltLabels = taxonomyLabelMapAfterRefresh(prior.AltLabels, data.AltLabels, data.PrefLabel)
	data.HiddenLabels = taxonomyLabelMapAfterRefresh(prior.HiddenLabels, data.HiddenLabels, data.PrefLabel)
	data.Note = taxonomyNullableLocalizedStringAfterRefresh(prior.Note, data.Note)
	data.ChangeNote = taxonomyNullableLocalizedStringAfterRefresh(prior.ChangeNote, data.ChangeNote)
	data.Definition = taxonomyNullableLocalizedStringAfterRefresh(prior.Definition, data.Definition)
	data.EditorialNote = taxonomyNullableLocalizedStringAfterRefresh(prior.EditorialNote, data.EditorialNote)
	data.Example = taxonomyNullableLocalizedStringAfterRefresh(prior.Example, data.Example)
	data.HistoryNote = taxonomyNullableLocalizedStringAfterRefresh(prior.HistoryNote, data.HistoryNote)
	data.ScopeNote = taxonomyNullableLocalizedStringAfterRefresh(prior.ScopeNote, data.ScopeNote)
	data.Timeouts = prior.Timeouts

	return data, diags
}

func compareTaxonomyLabelMutationValue(attributeName string, planned, remote, prefLabel types.Map, diags *diag.Diagnostics) {
	equal, differencePath := taxonomyLabelMapsEquivalentAt(planned, remote, prefLabel, path.Root(attributeName))
	if !equal {
		diags.AddAttributeError(differencePath, "Unexpected Contentful taxonomy concept response", fmt.Sprintf("The %s response differed meaningfully from the Terraform plan.", attributeName))
	}
}

package provider

import (
	"context"
	"fmt"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type taxonomyConceptConfiguredCollections struct {
	altLabels         bool
	hiddenLabels      bool
	notations         bool
	broaderConceptIDs bool
	relatedConceptIDs bool
}

type preparedTaxonomyConceptMutation struct {
	plan       TaxonomyConceptModel
	configured taxonomyConceptConfiguredCollections
}

// Record which collections were configured separately from their planned values.
// A collection omitted from configuration can still have a known planned value.
func prepareTaxonomyConceptMutation(config, plan TaxonomyConceptModel) (preparedTaxonomyConceptMutation, diag.Diagnostics) {
	prepared := preparedTaxonomyConceptMutation{plan: plan}
	diags := diag.Diagnostics{}
	prepared.configured.altLabels = taxonomyCollectionConfigured(config.AltLabels, plan.AltLabels, path.Root("alt_labels"), &diags)
	prepared.configured.hiddenLabels = taxonomyCollectionConfigured(config.HiddenLabels, plan.HiddenLabels, path.Root("hidden_labels"), &diags)
	prepared.configured.notations = taxonomyCollectionConfigured(config.Notations, plan.Notations, path.Root("notations"), &diags)
	prepared.configured.broaderConceptIDs = taxonomyCollectionConfigured(config.BroaderConceptIDs, plan.BroaderConceptIDs, path.Root("broader_concept_ids"), &diags)
	prepared.configured.relatedConceptIDs = taxonomyCollectionConfigured(config.RelatedConceptIDs, plan.RelatedConceptIDs, path.Root("related_concept_ids"), &diags)

	return prepared, diags
}

func (prepared preparedTaxonomyConceptMutation) PatchFromState(ctx context.Context, state TaxonomyConceptModel) (cm.TaxonomyPatch, diag.Diagnostics) {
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

	// Adding empty lists for preferred locales can make different Terraform
	// maps encode identically. Exclude a changed, configured map from the
	// comparison baseline so the patch includes its desired value. Equivalent
	// maps still need the wire comparison when preferred locales change.
	if prepared.configured.altLabels {
		equal, _ := taxonomyLabelMapsEquivalentAt(prepared.plan.AltLabels, state.AltLabels, prepared.plan.PrefLabel, path.Root("alt_labels"))
		if !equal {
			current.AltLabels.Reset()
		}
	}

	if prepared.configured.hiddenLabels {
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

	data.Timeouts = prepared.plan.Timeouts

	return data
}

func (prepared preparedTaxonomyConceptMutation) ProjectResponse(ctx context.Context, response cm.TaxonomyConcept) (TaxonomyConceptModel, diag.Diagnostics, diag.Diagnostics, bool) {
	data, responseDiags := NewTaxonomyConceptModelFromResponse(ctx, response)

	data.Timeouts = prepared.plan.Timeouts
	if responseDiags.HasError() {
		return data, responseDiags, nil, false
	}

	consistencyDiags := diag.Diagnostics{}
	mismatch := taxonomyMutationIdentityConsistency("taxonomy concept", path.Root("organization_id"), prepared.plan.OrganizationID, data.OrganizationID, &consistencyDiags)
	mismatch = taxonomyMutationIdentityConsistency("taxonomy concept", path.Root("concept_id"), prepared.plan.ConceptID, data.ConceptID, &consistencyDiags) || mismatch
	identityConfirmed := !mismatch
	data.OrganizationID, data.ConceptID = prepared.plan.OrganizationID, prepared.plan.ConceptID
	data.IDIdentityModel = NewIDIdentityModelFromMultipartID(prepared.plan.OrganizationID.ValueString(), prepared.plan.ConceptID.ValueString())

	candidate := data

	compare := func(name string, valuePath path.Path, planned, remote attr.Value) bool {
		if compareTaxonomyMutationValue("taxonomy concept", name, valuePath, planned, remote, &consistencyDiags) {
			return true
		}

		mismatch = true

		return false
	}
	compareNullableLocalizedString := func(name string, valuePath path.Path, planned, remote types.Map) bool {
		if compareTaxonomyNullableLocalizedStringMutationValue("taxonomy concept", name, valuePath, planned, remote, &consistencyDiags) {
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

	if taxonomyKnownPlanValue(prepared.plan.AltLabels) {
		if compareTaxonomyLabelMutationValue("taxonomy concept", "alt_labels", path.Root("alt_labels"), prepared.plan.AltLabels, data.AltLabels, prepared.plan.PrefLabel, &consistencyDiags) {
			candidate.AltLabels = prepared.plan.AltLabels
		} else {
			mismatch = true
		}
	}

	if taxonomyKnownPlanValue(prepared.plan.HiddenLabels) {
		if compareTaxonomyLabelMutationValue("taxonomy concept", "hidden_labels", path.Root("hidden_labels"), prepared.plan.HiddenLabels, data.HiddenLabels, prepared.plan.PrefLabel, &consistencyDiags) {
			candidate.HiddenLabels = prepared.plan.HiddenLabels
		} else {
			mismatch = true
		}
	}

	if taxonomyKnownPlanValue(prepared.plan.Notations) && compare("notations", path.Root("notations"), prepared.plan.Notations, data.Notations) {
		candidate.Notations = prepared.plan.Notations
	}

	for _, field := range []struct {
		name            string
		planned, remote types.Map
		target          *types.Map
	}{
		{"note", prepared.plan.Note, data.Note, &candidate.Note},
		{"change_note", prepared.plan.ChangeNote, data.ChangeNote, &candidate.ChangeNote},
		{"definition", prepared.plan.Definition, data.Definition, &candidate.Definition},
		{"editorial_note", prepared.plan.EditorialNote, data.EditorialNote, &candidate.EditorialNote},
		{"example", prepared.plan.Example, data.Example, &candidate.Example},
		{"history_note", prepared.plan.HistoryNote, data.HistoryNote, &candidate.HistoryNote},
		{"scope_note", prepared.plan.ScopeNote, data.ScopeNote, &candidate.ScopeNote},
	} {
		if compareNullableLocalizedString(field.name, path.Root(field.name), field.planned, field.remote) {
			*field.target = field.planned
		}
	}

	if taxonomyKnownPlanValue(prepared.plan.BroaderConceptIDs) && compare("broader_concept_ids", path.Root("broader_concept_ids"), prepared.plan.BroaderConceptIDs, data.BroaderConceptIDs) {
		candidate.BroaderConceptIDs = prepared.plan.BroaderConceptIDs
	}

	if taxonomyKnownPlanValue(prepared.plan.RelatedConceptIDs) && compare("related_concept_ids", path.Root("related_concept_ids"), prepared.plan.RelatedConceptIDs, data.RelatedConceptIDs) {
		candidate.RelatedConceptIDs = prepared.plan.RelatedConceptIDs
	}

	if !mismatch {
		data = candidate
	}

	return data, responseDiags, consistencyDiags, identityConfirmed
}

func (prepared preparedTaxonomyConceptMutation) planRequest(ctx context.Context) (cm.TaxonomyConceptRequest, diag.Diagnostics) {
	model := prepared.plan
	if !prepared.configured.altLabels && !taxonomyKnownPlanValue(model.AltLabels) {
		model.AltLabels = types.MapNull(types.ListType{ElemType: types.StringType})
	}

	if !prepared.configured.hiddenLabels && !taxonomyKnownPlanValue(model.HiddenLabels) {
		model.HiddenLabels = types.MapNull(types.ListType{ElemType: types.StringType})
	}

	if !prepared.configured.notations && !taxonomyKnownPlanValue(model.Notations) {
		model.Notations = types.ListNull(types.StringType)
	}

	if !prepared.configured.broaderConceptIDs && !taxonomyKnownPlanValue(model.BroaderConceptIDs) {
		model.BroaderConceptIDs = types.ListNull(types.StringType)
	}

	if !prepared.configured.relatedConceptIDs && !taxonomyKnownPlanValue(model.RelatedConceptIDs) {
		model.RelatedConceptIDs = types.ListNull(types.StringType)
	}

	return model.ToRequest(ctx)
}

func (prepared preparedTaxonomyConceptMutation) stateRequest(ctx context.Context, state TaxonomyConceptModel) (cm.TaxonomyConceptRequest, diag.Diagnostics) {
	if !prepared.configured.altLabels {
		state.AltLabels = types.MapNull(types.ListType{ElemType: types.StringType})
	}

	if !prepared.configured.hiddenLabels {
		state.HiddenLabels = types.MapNull(types.ListType{ElemType: types.StringType})
	}

	if !prepared.configured.notations {
		state.Notations = types.ListNull(types.StringType)
	}

	if !taxonomyKnownPlanValue(prepared.plan.BroaderConceptIDs) {
		state.BroaderConceptIDs = types.ListNull(types.StringType)
	}

	if !taxonomyKnownPlanValue(prepared.plan.RelatedConceptIDs) {
		state.RelatedConceptIDs = types.ListNull(types.StringType)
	}

	return state.ToRequest(ctx)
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

func compareTaxonomyLabelMutationValue(resourceName, attributeName string, valuePath path.Path, planned, remote, prefLabel types.Map, diags *diag.Diagnostics) bool {
	if planned.IsUnknown() {
		diags.AddAttributeError(valuePath, "Unexpected unknown value", "The planned taxonomy value must be known before the provider can compare it with the Contentful response.")

		return false
	}

	equal, differencePath := taxonomyLabelMapsEquivalentAt(planned, remote, prefLabel, valuePath)
	if equal {
		return true
	}

	diags.AddAttributeError(differencePath, "Unexpected Contentful "+resourceName+" response", fmt.Sprintf("The %s response differed meaningfully from the Terraform plan.", attributeName))

	return false
}

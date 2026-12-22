package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func (m *SpaceEnablementsModel) ToSpaceEnablementData(_ context.Context, config SpaceEnablementsModel) (cm.SpaceEnablementData, diag.Diagnostics) {
	diags := diag.Diagnostics{}
	diags.Append(rejectUnknownPlanForConfiguredAttribute(m.CrossSpaceLinks, config.CrossSpaceLinks, path.Root("cross_space_links"))...)
	diags.Append(rejectUnknownPlanForConfiguredAttribute(m.SpaceTemplates, config.SpaceTemplates, path.Root("space_templates"))...)
	diags.Append(rejectUnknownPlanForConfiguredAttribute(m.StudioExperiences, config.StudioExperiences, path.Root("studio_experiences"))...)
	diags.Append(rejectUnknownPlanForConfiguredAttribute(m.SuggestConcepts, config.SuggestConcepts, path.Root("suggest_concepts"))...)

	if diags.HasError() {
		return cm.SpaceEnablementData{}, diags
	}

	return cm.SpaceEnablementData{
		CrossSpaceLinks:   optSpaceEnablementFieldFromBoolValue(m.CrossSpaceLinks),
		SpaceTemplates:    optSpaceEnablementFieldFromBoolValue(m.SpaceTemplates),
		StudioExperiences: optSpaceEnablementFieldFromBoolValue(m.StudioExperiences),
		SuggestConcepts:   optSpaceEnablementFieldFromBoolValue(m.SuggestConcepts),
	}, diags
}

func optSpaceEnablementFieldFromBoolValue(value types.Bool) cm.OptSpaceEnablementField {
	if value.IsNull() || value.IsUnknown() {
		return cm.OptSpaceEnablementField{}
	}

	return cm.NewOptSpaceEnablementField(cm.SpaceEnablementField{Enabled: value.ValueBool()})
}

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

	fields := cm.SpaceEnablementData{}

	setOptSpaceEnablementFieldFromBoolValue(&fields.CrossSpaceLinks, m.CrossSpaceLinks)
	setOptSpaceEnablementFieldFromBoolValue(&fields.SpaceTemplates, m.SpaceTemplates)
	setOptSpaceEnablementFieldFromBoolValue(&fields.StudioExperiences, m.StudioExperiences)
	setOptSpaceEnablementFieldFromBoolValue(&fields.SuggestConcepts, m.SuggestConcepts)

	return fields, diags
}

func setOptSpaceEnablementFieldFromBoolValue(field *cm.OptSpaceEnablementField, value types.Bool) {
	switch {
	case !value.IsUnknown() && !value.IsNull():
		field.SetTo(cm.SpaceEnablementField{
			Enabled: value.ValueBool(),
		})
	default:
		// Omit null and unknown values. Configured attributes with unknown
		// planned values were rejected before conversion.
		field.Reset()
	}
}

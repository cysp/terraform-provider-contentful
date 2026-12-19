package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

// Four states per attribute give just 256 models. Cross every Config with
// every Plan, including mismatches, unequal siblings and simultaneous errors.
func TestSpaceEnablementsRequestStateCombinations(t *testing.T) {
	t.Parallel()

	states := []struct {
		value types.Bool
		wire  cm.OptSpaceEnablementField
	}{
		{value: types.BoolNull()},
		{value: types.BoolUnknown()},
		{value: types.BoolValue(false), wire: cm.NewOptSpaceEnablementField(cm.SpaceEnablementField{Enabled: false})},
		{value: types.BoolValue(true), wire: cm.NewOptSpaceEnablementField(cm.SpaceEnablementField{Enabled: true})},
	}

	type sample struct {
		model SpaceEnablementsModel
		wire  cm.SpaceEnablementData
	}

	samples := make([]sample, 0, 256)

	for _, links := range states {
		for _, templates := range states {
			for _, studio := range states {
				for _, concepts := range states {
					samples = append(samples, sample{
						model: SpaceEnablementsModel{
							CrossSpaceLinks: links.value, SpaceTemplates: templates.value,
							StudioExperiences: studio.value, SuggestConcepts: concepts.value,
						},
						wire: cm.SpaceEnablementData{
							CrossSpaceLinks: links.wire, SpaceTemplates: templates.wire,
							StudioExperiences: studio.wire, SuggestConcepts: concepts.wire,
						},
					})
				}
			}
		}
	}

	for _, configured := range samples {
		for _, planned := range samples {
			config, plan := configured.model, planned.model
			wantPaths := []string{}

			for _, field := range []struct {
				name         string
				config, plan types.Bool
			}{
				{"cross_space_links", config.CrossSpaceLinks, plan.CrossSpaceLinks},
				{"space_templates", config.SpaceTemplates, plan.SpaceTemplates},
				{"studio_experiences", config.StudioExperiences, plan.StudioExperiences},
				{"suggest_concepts", config.SuggestConcepts, plan.SuggestConcepts},
			} {
				// Unknown Config also exercises the defensive ownership check.
				if !field.config.IsNull() && field.plan.IsUnknown() {
					wantPaths = append(wantPaths, field.name)
				}
			}

			want := planned.wire
			if len(wantPaths) > 0 {
				want = cm.SpaceEnablementData{}
			}

			actual, diags := plan.ToSpaceEnablementData(t.Context(), config)
			require.Empty(t, diags.Warnings())
			require.Equal(t, wantPaths, attributeDiagnosticPaths(t, diags), "Config %+v Plan %+v", config, plan)
			require.Equal(t, want, actual, "Config %+v Plan %+v", config, plan)
		}
	}
}

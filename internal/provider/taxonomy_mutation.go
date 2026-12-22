package provider

import (
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func taxonomyCollectionConfigured[T attr.Value](config, plan T, valuePath path.Path, diags *diag.Diagnostics) bool {
	if config.IsUnknown() {
		diags.AddAttributeError(valuePath, "Unknown configuration value", "The provider cannot determine whether this taxonomy collection was configured. Resolve the value before updating Contentful.")

		return false
	}

	if config.IsNull() {
		return false
	}

	diags.Append(rejectUnknownPlanForConfiguredAttribute(plan, config, valuePath)...)
	taxonomyRejectNullConfiguredCollection(plan, valuePath, diags)

	return true
}

func taxonomyRejectNullConfiguredCollection(value interface {
	IsNull() bool
	IsUnknown() bool
}, valuePath path.Path, diags *diag.Diagnostics,
) {
	if !value.IsNull() {
		return
	}

	diags.AddAttributeError(valuePath, "Unavailable planned value", "The planned value for a configured taxonomy collection cannot be null.")
}

func taxonomyKnownPlanValue(value interface {
	IsNull() bool
	IsUnknown() bool
},
) bool {
	return !value.IsNull() && !value.IsUnknown()
}

func compareTaxonomyMutationValue(resourceName, attributeName string, valuePath path.Path, planned, remote attr.Value, diags *diag.Diagnostics) bool {
	if planned.IsUnknown() {
		diags.AddAttributeError(valuePath, "Unexpected unknown value", "The planned taxonomy value must be known before the provider can compare it with the Contentful response.")

		return false
	}

	if planned.Equal(remote) {
		return true
	}

	diags.AddAttributeError(taxonomyMutationDifferencePath(valuePath, planned, remote), "Unexpected Contentful "+resourceName+" response", fmt.Sprintf("The %s response differed meaningfully from the Terraform plan.", attributeName))

	return false
}

func compareTaxonomyNullableLocalizedStringMutationValue(resourceName, attributeName string, valuePath path.Path, planned, remote types.Map, diags *diag.Diagnostics) bool {
	if planned.IsUnknown() {
		diags.AddAttributeError(valuePath, "Unexpected unknown value", "The planned taxonomy value must be known before the provider can compare it with the Contentful response.")

		return false
	}

	if taxonomyNullableLocalizedStringEquivalentAfterMutation(planned, remote) {
		return true
	}

	diags.AddAttributeError(taxonomyMutationDifferencePath(valuePath, planned, remote), "Unexpected Contentful "+resourceName+" response", fmt.Sprintf("The %s response differed meaningfully from the Terraform plan.", attributeName))

	return false
}

func taxonomyMutationIdentityConsistency(resourceName string, valuePath path.Path, planned, remote types.String, diags *diag.Diagnostics) bool {
	if !planned.IsNull() && !planned.IsUnknown() && !planned.Equal(remote) {
		diags.AddAttributeError(valuePath, "Unexpected Contentful "+resourceName+" response", "The response identity differed from the requested taxonomy endpoint.")

		return true
	}

	return false
}

func taxonomyMutationDifferencePath(valuePath path.Path, planned, remote attr.Value) path.Path {
	plannedList, plannedIsList := planned.(types.List)

	remoteList, remoteIsList := remote.(types.List)
	if plannedIsList && remoteIsList && !plannedList.IsNull() && !plannedList.IsUnknown() && !remoteList.IsNull() && !remoteList.IsUnknown() {
		return taxonomyListDifferencePath(valuePath, plannedList, remoteList)
	}

	plannedMap, plannedIsMap := planned.(types.Map)

	remoteMap, remoteIsMap := remote.(types.Map)
	if plannedIsMap && remoteIsMap && !plannedMap.IsNull() && !plannedMap.IsUnknown() && !remoteMap.IsNull() && !remoteMap.IsUnknown() {
		plannedElements, remoteElements := plannedMap.Elements(), remoteMap.Elements()

		for _, key := range taxonomyMapKeys(plannedElements, remoteElements) {
			plannedValue, plannedExists := plannedElements[key]

			remoteValue, remoteExists := remoteElements[key]
			if !plannedExists || !remoteExists || !plannedValue.Equal(remoteValue) {
				return valuePath.AtMapKey(key)
			}
		}
	}

	return valuePath
}

// Compare the union in a stable order so the first difference has a deterministic path.
func taxonomyMapKeys(planned, remote map[string]attr.Value) []string {
	keys := make([]string, 0, len(planned)+len(remote))
	for key := range planned {
		keys = append(keys, key)
	}

	for key := range remote {
		if _, ok := planned[key]; !ok {
			keys = append(keys, key)
		}
	}

	sort.Strings(keys)

	return keys
}

func taxonomyListDifferencePath(valuePath path.Path, planned, remote types.List) path.Path {
	plannedElements, remoteElements := planned.Elements(), remote.Elements()

	limit := min(len(plannedElements), len(remoteElements))
	for index := range limit {
		if !plannedElements[index].Equal(remoteElements[index]) {
			return valuePath.AtListIndex(index)
		}
	}

	return valuePath.AtListIndex(limit)
}

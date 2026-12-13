package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

// rejectUnknownPlanForConfiguredAttribute rejects an unresolved planned
// value when the corresponding attribute is present in resource configuration.
// A known planned value is used even when configuration omits the attribute.
func rejectUnknownPlanForConfiguredAttribute[T attr.Value](
	planned T,
	configured T,
	valuePath path.Path,
) diag.Diagnostics {
	if !planned.IsUnknown() {
		return nil
	}

	if configured.IsNull() {
		return nil
	}

	return diag.Diagnostics{diag.NewAttributeErrorDiagnostic(
		valuePath,
		"Unknown planned value for configured attribute",
		"This attribute is present in configuration, but its planned value is still unknown. The provider cannot send it to Contentful or substitute the configured value.",
	)}
}

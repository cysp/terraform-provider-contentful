package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/stretchr/testify/assert"
)

func TestMutationResponseComparisonError(t *testing.T) {
	t.Parallel()

	reconciler := mutationResponseReconciler{resourceName: "role"}
	policies := path.Root("policies")
	equivalent := reconciler.compareSemantic(policies, "role policies", "Contentful returned different role policies", false, nil, func() (bool, diag.Diagnostics) {
		return false, diag.Diagnostics{diag.NewErrorDiagnostic("Comparison failed", "VALUE_DO_NOT_ECHO")}
	})

	assert.False(t, equivalent)
	assert.Equal(t, diag.Diagnostics{diag.NewAttributeErrorDiagnostic(
		policies, "Provider could not compare role policies",
		"Contentful accepted the request, but the provider could not compare the returned value with the plan. Review the role in Contentful before applying again.",
	)}, reconciler.diagnostics)
}

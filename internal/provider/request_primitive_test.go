//nolint:testpackage // Same-package access is required to test the unexported request conversion helpers directly.
package provider

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func assertRequestValueDiagnostics(t *testing.T, diags diag.Diagnostics, rejected bool) {
	t.Helper()

	if rejected {
		assert.Equal(t, []string{"value"}, attributeDiagnosticPaths(t, diags))
	} else {
		assert.Empty(t, diags)
	}
}

func TestRequestStringPresence(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name           string
		input          types.String
		required       string
		nullable       cm.OptNilString
		omittable      cm.OptString
		rejectRequired bool
		rejectOptional bool
	}{
		{name: "known", input: types.StringValue("text"), required: "text", nullable: cm.NewOptNilString("text"), omittable: cm.NewOptString("text")},
		{name: "empty", input: types.StringValue(""), nullable: cm.NewOptNilString(""), omittable: cm.NewOptString("")},
		{name: "null", input: types.StringNull(), nullable: cm.NewOptNilStringNull(), rejectRequired: true},
		{name: "unknown", input: types.StringUnknown(), rejectRequired: true, rejectOptional: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			valuePath := path.Root("value")
			required, diags := requestRequiredString(test.input, valuePath)
			assert.Equal(t, test.required, required)
			assertRequestValueDiagnostics(t, diags, test.rejectRequired)

			nullable, diags := requestNullableString(test.input, valuePath)
			assert.Equal(t, test.nullable, nullable)
			assertRequestValueDiagnostics(t, diags, test.rejectOptional)

			omittable, diags := requestOmittableString(test.input, valuePath)
			assert.Equal(t, test.omittable, omittable)
			assertRequestValueDiagnostics(t, diags, test.rejectOptional)
		})
	}
}

func TestRequestBoolPresence(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name           string
		input          types.Bool
		required       bool
		omittable      cm.OptBool
		rejectRequired bool
		rejectOptional bool
	}{
		{name: "true", input: types.BoolValue(true), required: true, omittable: cm.NewOptBool(true)},
		{name: "false", input: types.BoolValue(false), omittable: cm.NewOptBool(false)},
		{name: "null", input: types.BoolNull(), rejectRequired: true},
		{name: "unknown", input: types.BoolUnknown(), rejectRequired: true, rejectOptional: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			valuePath := path.Root("value")
			required, diags := requestRequiredBool(test.input, valuePath)
			assert.Equal(t, test.required, required)
			assertRequestValueDiagnostics(t, diags, test.rejectRequired)

			omittable, diags := requestOmittableBool(test.input, valuePath)
			assert.Equal(t, test.omittable, omittable)
			assertRequestValueDiagnostics(t, diags, test.rejectOptional)
		})
	}
}

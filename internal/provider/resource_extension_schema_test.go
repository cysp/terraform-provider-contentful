package provider_test

import (
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

func TestExtensionSourceValidation(t *testing.T) {
	t.Parallel()

	server, err := providerserver.NewProtocol6WithError(New("test"))()
	require.NoError(t, err)

	for name, test := range map[string]struct {
		src        types.String
		srcdoc     types.String
		wantErrors bool
	}{
		"neither source is configured": {
			src:    types.StringNull(),
			srcdoc: types.StringNull(),
		},
		"empty src is invalid": {
			src:        types.StringValue(""),
			srcdoc:     types.StringNull(),
			wantErrors: true,
		},
		"empty srcdoc is an explicit valid source": {
			src:    types.StringNull(),
			srcdoc: types.StringValue(""),
		},
		"non-empty src is valid": {
			src:    types.StringValue("https://example.com/extension.js"),
			srcdoc: types.StringNull(),
		},
		"both sources are invalid": {
			src:        types.StringValue("https://example.com/extension.js"),
			srcdoc:     types.StringValue("<!doctype html>"),
			wantErrors: true,
		},
		"unknown expression defers validation until planning resolves it": {
			src:    types.StringNull(),
			srcdoc: types.StringUnknown(),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			plan := tfsdk.Plan{Schema: ExtensionResourceSchema(ctx)}
			require.Empty(t, plan.Set(ctx, extensionPlanTestModel(test.src, test.srcdoc)))
			dynamic, err := tfprotov6.NewDynamicValue(plan.Schema.Type().TerraformType(ctx), plan.Raw)
			require.NoError(t, err)

			result, err := server.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{
				TypeName: "contentful_extension", Config: &dynamic,
			})
			require.NoError(t, err)

			if !test.wantErrors {
				require.Empty(t, result.Diagnostics)

				return
			}

			require.Len(t, result.Diagnostics, 1)
			require.Equal(t, tfprotov6.DiagnosticSeverityError, result.Diagnostics[0].Severity)
			require.Equal(t, tftypes.NewAttributePath().WithAttributeName("extension").WithAttributeName("src"), result.Diagnostics[0].Attribute)
		})
	}
}

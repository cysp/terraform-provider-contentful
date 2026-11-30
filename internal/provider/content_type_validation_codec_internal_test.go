package provider

import (
	"strings"
	"testing"

	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/stretchr/testify/require"
)

// Expected writes are independent CMA fixtures, including one-sided bounds
// emitted by the portal and forms present in existing API-authored models.
func TestNativeContentTypeValidationWireFixtures(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ name, field, link, stored, want string }{
		{"portal dimensions", "Link", "Asset", `{"assetImageDimensions":{"width":{"min":320,"max":null},"height":{"min":null,"max":null}}}`, `{"assetImageDimensions":{"width":{"min":320},"height":{}}}`},
		{"portal date", "Date", "", `{"dateRange":{"after":null,"before":null,"max":"2026-03-18T14:30+05:30"}}`, `{"dateRange":{"after":null,"before":null,"max":"2026-03-18T14:30+05:30"}}`},
		{"mixed choices", "Number", "", `{"in":[2,"2",null,2,9007199254740993]}`, `{"in":[2,"2",null,2,9007199254740993]}`},
		{"numeric date and arbitrary companion", "Date", "", `{"dateRange":{"max":0,"before":{"future":[false,42]}}}`, `{"dateRange":{"max":0,"before":{"future":[false,42]}}}`},
		{"nested null message", "RichText", "", `{"nodes":{"embedded-entry-block":[{"linkContentType":"author","message":null}]}}`, `{"nodes":{"embedded-entry-block":[{"linkContentType":"author","message":null}]}}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			at := path.Root("fields").AtListIndex(0).AtName("validations")
			native, diags := NewValidationsListFromResponse(t.Context(), at, []jx.Raw{jx.Raw(test.stored)})
			require.Empty(t, diags)
			wire, diags := (validationTarget{fieldType: test.field, linkType: test.link}).nativeRequestValidations(at, native)
			require.Empty(t, diags)
			require.Len(t, wire, 1)
			require.Equal(t, NormalizeJSON([]byte(test.want)), NormalizeJSON(wire[0]))
		})
	}
}

func TestNativeContentTypeUpgradeRejectsUnrepresentableValues(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ name, raw, detail string }{
		{"future selector", `{"future":{"id":"x"}}`, "future"},
		{"unknown property", `{"size":{"min":2,"mni":3}}`, "mni"},
		{"mixed formatting names", `{"enabledMarks":["bold",12]}`, "Unexpected CMA value"},
		{"numeric precision", `{"in":[1.` + strings.Repeat("123456789", 24) + `]}`, "precision"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			old := map[string]any{"fields": []any{map[string]any{"items": map[string]any{"validations": []string{test.raw}}}}}
			resp := resource.UpgradeStateResponse{State: tfsdk.State{Schema: ContentTypeResourceSchema(t.Context())}}
			req := resource.UpgradeStateRequest{RawState: &tfprotov6.RawState{JSON: []byte(testJSON(old))}}
			upgradeContentTypeValidations(t.Context(), req, &resp)
			require.True(t, resp.Diagnostics.HasError())
			require.Contains(t, resp.Diagnostics.Errors()[0].Detail(), test.detail)
			require.Contains(t, mutationDiagnosticPaths(t, resp.Diagnostics)[0], "fields[0].items.validations[0]")
			require.Nil(t, resp.State.Raw.Type())
		})
	}
}

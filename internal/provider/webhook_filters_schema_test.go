package provider_test

import (
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

func TestWebhookFilterSchemaRequiresExactlyOneOperator(t *testing.T) {
	t.Parallel()

	root := tftypes.NewAttributePath().WithAttributeName("filters").WithElementKeyInt(0)
	not := root.WithAttributeName("not")
	outerErrors := []*tftypes.AttributePath{root.WithAttributeName("equals"), root.WithAttributeName("in"), root.WithAttributeName("regexp"), not}
	innerErrors := []*tftypes.AttributePath{not.WithAttributeName("equals"), not.WithAttributeName("in"), not.WithAttributeName("regexp")}

	equals := map[string]string{"doc": "sys.type", "value": "Entry"}
	inclusion := map[string]any{"doc": "sys.type", "values": []string{"Entry"}}
	regexp := map[string]string{"doc": "sys.type", "pattern": "Entry"}

	for name, test := range map[string]struct {
		filter map[string]any
		want   []*tftypes.AttributePath
	}{
		"outer/zero":     {filter: map[string]any{}, want: outerErrors},
		"outer/multiple": {filter: map[string]any{"equals": equals, "in": inclusion}, want: outerErrors},
		"outer/equals":   {filter: map[string]any{"equals": equals}},
		"outer/in":       {filter: map[string]any{"in": inclusion}},
		"outer/regexp":   {filter: map[string]any{"regexp": regexp}},
		"not/zero":       {filter: map[string]any{"not": map[string]any{}}, want: innerErrors},
		"not/multiple":   {filter: map[string]any{"not": map[string]any{"equals": equals, "in": inclusion}}, want: innerErrors},
		"not/equals":     {filter: map[string]any{"not": map[string]any{"equals": equals}}},
		"not/in":         {filter: map[string]any{"not": map[string]any{"in": inclusion}}},
		"not/regexp":     {filter: map[string]any{"not": map[string]any{"regexp": regexp}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			server, err := testAccProtoV6ProviderFactories["contentful"]()
			require.NoError(t, err)

			config := mutationEndpointDynamicValue(t, WebhookResourceSchema(t.Context()), map[string]any{
				"name": "Webhook", "space_id": "space", "url": "https://example.invalid/webhook",
				"topics": []string{"Entry.publish"}, "filters": []any{test.filter},
			})
			response, err := server.ValidateResourceConfig(t.Context(), &tfprotov6.ValidateResourceConfigRequest{
				TypeName: "contentful_webhook", Config: &config,
			})
			require.NoError(t, err)

			got := make([]*tftypes.AttributePath, 0, len(response.Diagnostics))
			for _, diagnostic := range response.Diagnostics {
				require.Equal(t, tfprotov6.DiagnosticSeverityError, diagnostic.Severity)
				got = append(got, diagnostic.Attribute)
			}

			require.ElementsMatch(t, test.want, got)
		})
	}
}

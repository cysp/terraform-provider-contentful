package provider_test

import (
	"maps"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

func TestTimeoutOnlyPlanAndApplyPreservePrivateVersion(t *testing.T) {
	t.Parallel()

	for _, test := range requiredPrivateVersionResourceCases(t) {
		// Entry, Content Type and Webhook also consult lifecycle or credential
		// state. Their resource-specific tests cover those decisions.
		switch test.typeName {
		case "contentful_entry", "contentful_content_type", "contentful_webhook":
			continue
		}

		if test.delete {
			continue
		}

		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int64

			server := configuredProtocolServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.WriteHeader(http.StatusBadRequest)
			}))
			prior := resourceModelDynamicValue(t, test.resourceSchema, test.model)
			typ := test.resourceSchema.Type().TerraformType(t.Context())
			raw, err := prior.Unmarshal(typ)
			require.NoError(t, err)

			var values map[string]tftypes.Value
			require.NoError(t, raw.As(&values))
			values["timeouts"], err = tftypes.ValueFromJSONWithOpts([]byte(testJSON(map[string]string{"update": "3m"})), values["timeouts"].Type(), tftypes.ValueFromJSONOpts{})
			require.NoError(t, err)

			want := tftypes.NewValue(typ, values)
			proposed, err := tfprotov6.NewDynamicValue(typ, want)
			require.NoError(t, err)

			configValues := maps.Clone(values)

			for name, attribute := range test.resourceSchema.GetAttributes() {
				if attribute.IsComputed() && !attribute.IsOptional() {
					configValues[name] = tftypes.NewValue(values[name].Type(), nil)
				}
			}

			config, err := tfprotov6.NewDynamicValue(typ, tftypes.NewValue(typ, configValues))
			require.NoError(t, err)

			for _, private := range []map[string][]byte{
				{"unrelated": []byte("true")},
				{"unrelated": []byte("true"), "version": []byte(testJSON("invalid"))},
			} {
				encoded := []byte(testJSON(private))
				plan, err := server.PlanResourceChange(t.Context(), &tfprotov6.PlanResourceChangeRequest{
					TypeName: test.typeName, PriorState: &prior, ProposedNewState: &proposed, Config: &config, PriorPrivate: encoded,
				})
				require.NoError(t, err)
				require.Empty(t, plan.Diagnostics)
				require.Empty(t, plan.RequiresReplace)
				result, err := server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
					TypeName: test.typeName, PriorState: &prior, PlannedState: plan.PlannedState, Config: &config, PlannedPrivate: plan.PlannedPrivate,
				})
				require.NoError(t, err)

				if len(result.Diagnostics) > 0 {
					t.Fatalf("apply: %s: %s", result.Diagnostics[0].Summary, result.Diagnostics[0].Detail)
				}

				require.JSONEq(t, string(encoded), string(result.Private))
				got, err := result.NewState.Unmarshal(typ)
				require.NoError(t, err)
				require.True(t, want.Equal(got), "expected %s, got %s", want, got)
				require.NotNil(t, result.NewIdentity)
				require.Zero(t, calls.Load())
			}
		})
	}
}

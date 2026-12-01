package provider

import (
	"testing"
	"time"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

func TestWebhookCreationObservations(t *testing.T) {
	t.Parallel()

	prior := time.Date(2026, 11, 25, 1, 2, 3, 123456789, time.UTC)
	same := cm.NewOptDateTime(prior.In(time.FixedZone("other", 3600)))
	later := cm.NewOptDateTime(prior.Add(time.Nanosecond))

	absent := cm.OptDateTime{}
	for _, test := range []struct {
		name               string
		prior              *time.Time
		version            types.Int64
		observed           cm.OptDateTime
		recreated, changed bool
	}{
		{"legacy baseline", nil, types.Int64Value(0), same, false, true},
		{"same instant", &prior, types.Int64Value(0), same, false, false},
		{"missing prior version", &prior, types.Int64Null(), later, true, true},
		{"no ordering evidence", nil, types.Int64Null(), absent, false, false},
		{"omitted", &prior, types.Int64Value(0), absent, false, false},
		{"lower version missing timestamp", &prior, types.Int64Value(1), absent, true, true},
		{"lower version same instant", &prior, types.Int64Value(1), same, true, false},
		{"lower version without prior marker", nil, types.Int64Value(1), absent, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := observeWebhookCreation(test.prior, test.version, cm.WebhookDefinitionSys{CreatedAt: test.observed})
			require.Equal(t, test.recreated, got.recreated)
			require.Equal(t, test.changed, got.changed)
		})
	}
}

func TestWebhookCreationTimeWriteRetry(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	rejectKey := writeOnlySecretHashesPrivateKey
	private := &testPrivateData{
		data: map[string][]byte{
			createdAtPrivateKey:             []byte(`"2026-11-20T01:00:00Z"`),
			writeOnlySecretHashesPrivateKey: []byte(`"prior"`),
		},
		write: func(key string, _ []byte) diag.Diagnostics {
			if key == rejectKey {
				return diag.Diagnostics{diag.NewErrorDiagnostic("Private write failed", key)}
			}

			return nil
		},
	}
	state := tfsdk.State{Schema: WebhookResourceSchema(ctx)}
	identitySchema := resourceIdentitySchema(webhookIdentityAttributeNames())
	identity := tfsdk.ResourceIdentity{Schema: identitySchema, Raw: tftypes.NewValue(identitySchema.Type().TerraformType(ctx), nil)}
	model := WebhookModel{WebhookID: types.StringValue("existing"), HTTPBasicUsername: types.StringValue("user"), HTTPBasicPassword: types.StringValue("prior"), Timeouts: TimeoutsNull(), Version: types.Int64Value(1)}
	require.Empty(t, state.Set(ctx, &model))
	before := state.Raw
	model.HTTPBasicPassword = types.StringNull()
	observed := cm.WebhookDefinitionSys{Version: 1, CreatedAt: cm.NewOptDateTime(time.Date(2026, 11, 21, 1, 0, 0, 0, time.UTC))}
	refresh := func() diag.Diagnostics {
		prior, diags := readWebhookCreationTime(ctx, private)
		require.Empty(t, diags)

		creation := observeWebhookCreation(prior, model.Version, observed)
		require.True(t, creation.recreated)

		encoded, readDiags := encodeAndCheckReadState(ctx, state, webhookIdentityAttributeNames(), &model)
		require.Empty(t, readDiags)

		return setWebhookState(ctx, private, writeOnlySecretVerifierChange{changed: true}, creation, &identity, &state, encoded, 1, true)
	}
	result := refresh()
	require.Len(t, result, 1)
	require.Equal(t, writeOnlySecretHashesPrivateKey, result[0].Detail())
	require.True(t, before.Equal(state.Raw))
	require.True(t, identity.Raw.IsFullyNull())
	require.Equal(t, []byte("1"), private.data["version"])
	require.JSONEq(t, `"prior"`, string(private.data[writeOnlySecretHashesPrivateKey]))
	require.JSONEq(t, `"2026-11-20T01:00:00Z"`, string(private.data[createdAtPrivateKey]))

	rejectKey = createdAtPrivateKey
	result = refresh()
	require.Len(t, result, 1)
	require.Equal(t, createdAtPrivateKey, result[0].Detail())
	require.True(t, before.Equal(state.Raw))
	require.True(t, identity.Raw.IsFullyNull())
	require.Empty(t, private.data[writeOnlySecretHashesPrivateKey])
	require.JSONEq(t, `"2026-11-20T01:00:00Z"`, string(private.data[createdAtPrivateKey]))

	rejectKey = ""

	require.Empty(t, refresh())
	require.False(t, before.Equal(state.Raw))
	require.False(t, identity.Raw.IsFullyNull())
	require.JSONEq(t, `"2026-11-21T01:00:00Z"`, string(private.data[createdAtPrivateKey]))
}

func TestWebhookVersionWriteFailureWithAndWithoutVerifierChange(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name            string
		verifierChanged bool
		wantName        string
		wantIdentity    types.String
	}{
		{name: "ordinary refresh", wantName: "returned", wantIdentity: types.StringValue("hook")},
		{name: "verifier change", verifierChanged: true, wantName: "prior", wantIdentity: types.StringNull()},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			state := tfsdk.State{Schema: WebhookResourceSchema(ctx)}
			model := WebhookModel{WebhookID: types.StringValue("hook"), Name: types.StringValue("prior"), Timeouts: TimeoutsNull()}
			require.Empty(t, state.Set(ctx, &model))

			identitySchema := resourceIdentitySchema(webhookIdentityAttributeNames())
			identity := tfsdk.ResourceIdentity{Schema: identitySchema, Raw: tftypes.NewValue(identitySchema.Type().TerraformType(ctx), nil)}
			private := &testPrivateData{
				data: map[string][]byte{"version": []byte("17")},
				write: func(key string, _ []byte) diag.Diagnostics {
					require.Equal(t, "version", key)

					return diag.Diagnostics{diag.NewErrorDiagnostic("Private write failed", "The version could not be stored.")}
				},
			}

			model.Name = types.StringValue("returned")
			encoded, diags := encodeAndCheckReadState(ctx, state, webhookIdentityAttributeNames(), &model)
			require.Empty(t, diags)
			diags = setWebhookState(ctx, private, writeOnlySecretVerifierChange{changed: test.verifierChanged}, webhookCreationObservation{}, &identity, &state, encoded, 42, true)
			require.Len(t, diags, 1)
			require.Equal(t, "Private write failed", diags[0].Summary())
			require.Equal(t, []byte("17"), private.data["version"])

			var name, webhookID types.String
			require.Empty(t, state.GetAttribute(ctx, path.Root("name"), &name))
			require.Empty(t, identity.GetAttribute(ctx, path.Root("webhook_id"), &webhookID))
			require.Equal(t, types.StringValue(test.wantName), name)
			require.Equal(t, test.wantIdentity, webhookID)
		})
	}
}

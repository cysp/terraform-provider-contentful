package provider_test

import (
	"testing"
	"time"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func TestPersonalAccessTokenResponsePreservesCredentialsAndExpiry(t *testing.T) {
	t.Parallel()

	expiresIn := types.Int64Value(3600)
	response := cm.PersonalAccessToken{Token: cm.NewOptString("issued")}
	response.Sys.ExpiresAt = cm.NewOptNilDateTime(time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC))
	response.RevokedAt = cm.NewOptNilDateTimeNull()

	created := NewPersonalAccessTokenResourceModelFromResponse(response, types.StringNull(), expiresIn)
	assert.Equal(t, types.StringValue("issued"), created.Token)
	assert.Equal(t, "2026-06-01T12:00:00Z", created.ExpiresAt.ValueString())
	assert.True(t, created.RevokedAt.IsNull())

	// A redacted response must not replace the token saved during creation.
	response.Token = cm.OptString{}
	response.Sys.RedactedValue = cm.NewOptString("redacted")
	response.RevokedAt = cm.NewOptNilDateTime(time.Date(2026, 6, 1, 11, 5, 0, 0, time.UTC))
	refreshed := NewPersonalAccessTokenResourceModelFromResponse(response, created.Token, created.ExpiresIn)
	assert.Equal(t, types.StringValue("issued"), refreshed.Token)
	assert.Equal(t, expiresIn, refreshed.ExpiresIn)
	assert.Equal(t, "2026-06-01T12:00:00Z", refreshed.ExpiresAt.ValueString())
	assert.Equal(t, "2026-06-01T11:05:00Z", refreshed.RevokedAt.ValueString())

	response.Sys.ExpiresAt = cm.OptNilDateTime{}
	imported := NewPersonalAccessTokenResourceModelFromResponse(response, types.StringNull(), types.Int64Null())
	assert.True(t, imported.Token.IsNull())
	assert.True(t, imported.ExpiresAt.IsNull())
}

package provider

import (
	"encoding/base64"
	"testing"

	"github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing/testdata"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func TestAppKeyValidationChecksOnlyKnownFingerprints(t *testing.T) {
	t.Parallel()

	material := base64.StdEncoding.EncodeToString(testdata.AppKeyPublicKeyDER(t, 0))
	jwk := AppKeyJWKModel{
		X5c: NewTypedList([]types.String{types.StringValue(material)}),
		Kid: types.StringUnknown(),
		X5t: types.StringValue("mismatch"),
	}
	diags := validateKnownAppKeyJWKMaterial(jwk, path.Root("jwk"))
	assert.Equal(t, []string{"jwk.x5t"}, attributeDiagnosticPaths(t, diags))

	jwk.Kid = types.StringValue("mismatch")
	jwk.X5t = types.StringUnknown()
	diags = validateKnownAppKeyJWKMaterial(jwk, path.Root("jwk"))
	assert.Equal(t, []string{"jwk.kid"}, attributeDiagnosticPaths(t, diags))
}

package cmtesting_test

import (
	"crypto/sha256"
	"encoding/base64"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing/testdata"
)

func appKeyRequest(t *testing.T, keyIndex int) *cm.AppKeyRequestData {
	t.Helper()

	return appKeyRequestFromDER(testdata.AppKeyPublicKeyDER(t, keyIndex))
}

func appKeyRequestFromDER(publicKeyDER []byte) *cm.AppKeyRequestData {
	fingerprint := sha256.Sum256(publicKeyDER)
	keyID := base64.RawURLEncoding.EncodeToString(fingerprint[:])

	request := cm.AppKeyRequestData{Jwk: cm.AppKeyJWK{
		Alg: cm.AppKeyJWKAlgRS256,
		Kty: cm.AppKeyJWKKtyRSA,
		Use: cm.AppKeyJWKUseSig,
		Kid: keyID,
		X5c: []string{base64.StdEncoding.EncodeToString(publicKeyDER)},
		X5t: keyID,
	}}

	return &request
}

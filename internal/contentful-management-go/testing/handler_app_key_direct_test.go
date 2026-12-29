package cmtesting_test

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppKeyCollectionPagination(t *testing.T) {
	t.Parallel()

	handler := newAppKeyTestHandler(t)

	keyIDs := make([]string, 0, 3)

	for keyIndex := range 3 {
		request := appKeyRequest(t, keyIndex)
		createAppKey(t, handler, request)
		keyIDs = append(keyIDs, request.Jwk.Kid)
	}

	params := cm.GetAppKeysParams{
		OrganizationID:  "organization",
		AppDefinitionID: "app-definition",
		Skip:            cm.NewOptInt64(1),
		Limit:           cm.NewOptInt64(1),
	}
	response, err := handler.GetAppKeys(t.Context(), params)
	require.NoError(t, err)

	collection, ok := response.(*cm.AppKeyCollection)
	require.True(t, ok)
	assert.Equal(t, 3, collection.Total)
	assert.Equal(t, 1, collection.Skip)
	assert.Equal(t, 1, collection.Limit)
	require.Len(t, collection.Items, 1)
	assert.Equal(t, keyIDs[1], collection.Items[0].Sys.ID)

	repeatedResponse, err := handler.GetAppKeys(t.Context(), params)
	require.NoError(t, err)

	repeatedCollection, ok := repeatedResponse.(*cm.AppKeyCollection)
	require.True(t, ok)
	require.Len(t, repeatedCollection.Items, 1)
	assert.Equal(t, keyIDs[1], repeatedCollection.Items[0].Sys.ID)
}

func TestAppKeyCollectionRejectsInvalidPagination(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		params  cm.GetAppKeysParams
		message string
	}{
		"negative skip": {
			params:  cm.GetAppKeysParams{Skip: cm.NewOptInt64(-1)},
			message: "Invalid skip parameter: should be a nonnegative integer",
		},
		"zero limit": {
			params:  cm.GetAppKeysParams{Limit: cm.NewOptInt64(0)},
			message: "Invalid limit parameter: should be a positive integer lower or equal 1000",
		},
		"limit above maximum": {
			params:  cm.GetAppKeysParams{Limit: cm.NewOptInt64(1001)},
			message: "Invalid limit parameter: should be a positive integer lower or equal 1000",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			handler := newAppKeyTestHandler(t)
			test.params.OrganizationID = "organization"
			test.params.AppDefinitionID = "app-definition"

			response, err := handler.GetAppKeys(t.Context(), test.params)
			require.NoError(t, err)
			requireContentfulError(t, response, http.StatusBadRequest, "BadRequest", test.message)
		})
	}
}

func TestAppKeyCreateAcceptsOpaqueFingerprintableMaterial(t *testing.T) {
	t.Parallel()

	handler := newAppKeyTestHandler(t)
	publicKeyDER := bytes.Repeat([]byte{0}, 600)
	request := appKeyRequestFromDER(publicKeyDER)

	created := createAppKey(t, handler, request)
	assert.Equal(t, "vVDhLFXdo-5EPBy21xx7z2NRxOyW97yNat7AFdEZLuo", created.Sys.ID)
}

func TestAppKeyCreateAcceptsNonCanonicalBase64PaddingBits(t *testing.T) {
	t.Parallel()

	handler := newAppKeyTestHandler(t)
	publicKeyDER := bytes.Repeat([]byte{0}, 550)
	request := appKeyRequestFromDER(publicKeyDER)

	jwk := &request.Jwk
	require.Len(t, jwk.X5c, 1)
	require.True(t, strings.HasSuffix(jwk.X5c[0], "AA=="))

	noncanonical := jwk.X5c[0][:len(jwk.X5c[0])-3] + "P=="
	jwk.X5c[0] = noncanonical
	decoded, err := base64.StdEncoding.DecodeString(jwk.X5c[0])
	require.NoError(t, err)
	require.Equal(t, publicKeyDER, decoded)
	require.NotEqual(t, jwk.X5c[0], base64.StdEncoding.EncodeToString(decoded))

	created := createAppKey(t, handler, request)
	assert.Equal(t, "JXePFixCQxZ_jqqHbxsGGeZ6_BWN54BWAEcaVj7F6Lc", created.Sys.ID)
	assert.Equal(t, []string{noncanonical}, created.Jwk.X5c)

	response, err := handler.GetAppKey(t.Context(), cm.GetAppKeyParams{
		OrganizationID:  "organization",
		AppDefinitionID: "app-definition",
		KeyKid:          created.Sys.ID,
	})
	require.NoError(t, err)

	read, ok := response.(*cm.AppKey)
	require.True(t, ok)
	assert.Equal(t, []string{noncanonical}, read.Jwk.X5c)
}

func TestAppKeyCreateRejectsInvalidMaterial(t *testing.T) {
	t.Parallel()

	for name, invalidate := range map[string]func(*cm.AppKeyJWK){
		"missing x5c": func(jwk *cm.AppKeyJWK) { jwk.X5c = nil },
		"empty x5c":   func(jwk *cm.AppKeyJWK) { jwk.X5c = []string{} },
		"extra x5c":   func(jwk *cm.AppKeyJWK) { jwk.X5c = append(jwk.X5c, jwk.X5c[0]) },
		"wrong kid":   func(jwk *cm.AppKeyJWK) { jwk.Kid = strings.Repeat("x", len(jwk.Kid)) },
		"line break": func(jwk *cm.AppKeyJWK) {
			jwk.X5c[0] = jwk.X5c[0][:4] + "\n" + jwk.X5c[0][4:]
		},
		"invalid encoding with empty fingerprints": func(jwk *cm.AppKeyJWK) {
			jwk.X5c[0] = strings.Repeat("!", len(jwk.X5c[0]))
			jwk.Kid, jwk.X5t = "", ""
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			handler := newAppKeyTestHandler(t)
			request := appKeyRequestFromDER(bytes.Repeat([]byte{0}, 550))
			invalidate(&request.Jwk)

			response, err := handler.CreateAppKey(t.Context(), request, appKeyCreateParams())
			require.NoError(t, err)
			requireContentfulError(t, response, http.StatusUnprocessableEntity, "ValidationFailed", "Validation error")

			list, err := handler.GetAppKeys(t.Context(), cm.GetAppKeysParams{OrganizationID: "organization", AppDefinitionID: "app-definition"})
			require.NoError(t, err)

			collection, ok := list.(*cm.AppKeyCollection)
			require.True(t, ok)
			assert.Empty(t, collection.Items)
		})
	}
}

func TestAppKeyCreateEnforcesX5CEncodedLength(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		derSize        int
		expectedStatus int
	}{
		"below minimum": {
			derSize:        549,
			expectedStatus: http.StatusUnprocessableEntity,
		},
		"minimum": {
			derSize:        550,
			expectedStatus: http.StatusCreated,
		},
		"maximum": {
			derSize:        1062,
			expectedStatus: http.StatusCreated,
		},
		"above maximum": {
			derSize:        1063,
			expectedStatus: http.StatusUnprocessableEntity,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			handler := newAppKeyTestHandler(t)
			request := appKeyRequestFromDER(bytes.Repeat([]byte{1}, test.derSize))
			response, err := handler.CreateAppKey(t.Context(), request, appKeyCreateParams())
			require.NoError(t, err)

			if test.expectedStatus == http.StatusCreated {
				_, ok := response.(*cm.AppKey)
				require.True(t, ok)

				return
			}

			requireContentfulError(t, response, test.expectedStatus, "ValidationFailed", "Validation error")
		})
	}
}

func TestAppKeyDuplicateAndLimitSemantics(t *testing.T) {
	t.Parallel()

	handler := newAppKeyTestHandler(t)
	duplicateRequest := appKeyRequest(t, 0)
	createAppKey(t, handler, duplicateRequest)

	duplicateResponse, err := handler.CreateAppKey(t.Context(), duplicateRequest, appKeyCreateParams())
	require.NoError(t, err)
	requireContentfulError(t, duplicateResponse, http.StatusBadRequest, "BadRequest", "The key is already in use")

	createAppKey(t, handler, appKeyRequest(t, 1))
	createAppKey(t, handler, appKeyRequest(t, 2))

	limitResponse, err := handler.CreateAppKey(t.Context(), appKeyRequest(t, 3), appKeyCreateParams())
	require.NoError(t, err)
	requireContentfulError(t, limitResponse, http.StatusForbidden, "AccessDenied", "Forbidden")
}

func TestAppKeyFingerprintIsGloballyUniqueAndReusableAfterDeletion(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer()
	require.NoError(t, err)
	server.SetAppDefinition("organization", "first-app", cm.AppDefinitionData{Name: "First App"})
	server.SetAppDefinition("organization", "second-app", cm.AppDefinitionData{Name: "Second App"})
	server.SetAppDefinition("other-organization", "third-app", cm.AppDefinitionData{Name: "Third App"})

	handler := server.Handler()
	request := appKeyRequest(t, 0)
	firstParams := cm.CreateAppKeyParams{
		OrganizationID:  "organization",
		AppDefinitionID: "first-app",
	}

	firstResponse, err := handler.CreateAppKey(t.Context(), request, firstParams)
	require.NoError(t, err)

	firstKey, ok := firstResponse.(*cm.AppKey)
	require.True(t, ok)

	for name, params := range map[string]cm.CreateAppKeyParams{
		"another app": {
			OrganizationID:  "organization",
			AppDefinitionID: "second-app",
		},
		"another organization": {
			OrganizationID:  "other-organization",
			AppDefinitionID: "third-app",
		},
	} {
		response, err := handler.CreateAppKey(t.Context(), request, params)
		require.NoError(t, err, name)
		requireContentfulError(t, response, http.StatusBadRequest, "BadRequest", "The key is already in use")
	}

	deleteResponse, err := handler.DeleteAppKey(t.Context(), cm.DeleteAppKeyParams{
		OrganizationID:  firstParams.OrganizationID,
		AppDefinitionID: firstParams.AppDefinitionID,
		KeyKid:          firstKey.Sys.ID,
	})
	require.NoError(t, err)

	_, ok = deleteResponse.(*cm.NoContent)
	require.True(t, ok)

	reusedResponse, err := handler.CreateAppKey(t.Context(), request, cm.CreateAppKeyParams{
		OrganizationID:  "organization",
		AppDefinitionID: "second-app",
	})
	require.NoError(t, err)

	_, ok = reusedResponse.(*cm.AppKey)
	require.True(t, ok)
}

func TestDeleteAppKeyReturnsNotFoundOnRepeat(t *testing.T) {
	t.Parallel()

	handler := newAppKeyTestHandler(t)
	created := createAppKey(t, handler, appKeyRequest(t, 0))

	deleteResponse, err := handler.DeleteAppKey(t.Context(), cm.DeleteAppKeyParams{
		OrganizationID:  "organization",
		AppDefinitionID: "app-definition",
		KeyKid:          created.Sys.ID,
	})
	require.NoError(t, err)

	_, ok := deleteResponse.(*cm.NoContent)
	require.True(t, ok)

	getResponse, err := handler.GetAppKey(t.Context(), cm.GetAppKeyParams{
		OrganizationID:  "organization",
		AppDefinitionID: "app-definition",
		KeyKid:          created.Sys.ID,
	})
	require.NoError(t, err)
	requireContentfulError(t, getResponse, http.StatusNotFound, cm.ErrorSysIDNotFound, "The resource could not be found.")

	listResponse, err := handler.GetAppKeys(t.Context(), cm.GetAppKeysParams{
		OrganizationID:  "organization",
		AppDefinitionID: "app-definition",
	})
	require.NoError(t, err)

	collection, ok := listResponse.(*cm.AppKeyCollection)
	require.True(t, ok)
	assert.Empty(t, collection.Items)

	repeatedDeleteResponse, err := handler.DeleteAppKey(t.Context(), cm.DeleteAppKeyParams{
		OrganizationID:  "organization",
		AppDefinitionID: "app-definition",
		KeyKid:          created.Sys.ID,
	})
	require.NoError(t, err)
	requireContentfulError(t, repeatedDeleteResponse, http.StatusNotFound, cm.ErrorSysIDNotFound, "The resource could not be found.")
}

func TestAppKeyOperationsRejectCrossOrganizationParent(t *testing.T) {
	t.Parallel()

	handler := newAppKeyTestHandler(t)

	listResponse, err := handler.GetAppKeys(t.Context(), cm.GetAppKeysParams{
		OrganizationID:  "other-organization",
		AppDefinitionID: "app-definition",
	})
	require.NoError(t, err)
	requireContentfulError(t, listResponse, http.StatusNotFound, cm.ErrorSysIDNotFound, "The resource could not be found.")
	requireAppDefinitionDoesNotExistDetails(t, listResponse)

	createResponse, err := handler.CreateAppKey(t.Context(), appKeyRequest(t, 0), cm.CreateAppKeyParams{
		OrganizationID:  "other-organization",
		AppDefinitionID: "app-definition",
	})
	require.NoError(t, err)
	requireContentfulError(t, createResponse, http.StatusNotFound, cm.ErrorSysIDNotFound, "The resource could not be found.")
	requireAppDefinitionDoesNotExistDetails(t, createResponse)

	getResponse, err := handler.GetAppKey(t.Context(), cm.GetAppKeyParams{
		OrganizationID:  "other-organization",
		AppDefinitionID: "app-definition",
		KeyKid:          "missing-key",
	})
	require.NoError(t, err)
	requireContentfulError(t, getResponse, http.StatusNotFound, cm.ErrorSysIDNotFound, "The resource could not be found.")
	requireAppDefinitionDoesNotExistDetails(t, getResponse)

	deleteResponse, err := handler.DeleteAppKey(t.Context(), cm.DeleteAppKeyParams{
		OrganizationID:  "other-organization",
		AppDefinitionID: "app-definition",
		KeyKid:          "missing-key",
	})
	require.NoError(t, err)
	requireContentfulError(t, deleteResponse, http.StatusNotFound, cm.ErrorSysIDNotFound, "The resource could not be found.")
	requireAppDefinitionDoesNotExistDetails(t, deleteResponse)
}

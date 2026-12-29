package cmtesting_test

import (
	"encoding/json"
	"net/http"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreatePersonalAccessTokenReturnsBadRequestForInvalidRequest(t *testing.T) {
	t.Parallel()

	handler := cmt.NewHandler()
	response, err := handler.CreatePersonalAccessToken(t.Context(), &cm.PersonalAccessTokenRequestData{})

	require.NoError(t, err)

	errorStatusCode, ok := response.(*cm.ErrorStatusCode)
	require.True(t, ok)
	assert.Equal(t, http.StatusBadRequest, errorStatusCode.StatusCode)
	errResponse, ok := errorStatusCode.GetError()
	require.True(t, ok)
	assert.Equal(t, "BadRequest", errResponse.Sys.ID)
}

func requireContentfulError(t *testing.T, response any, expectedStatus int, expectedID, expectedMessage string) {
	t.Helper()

	statusCode, ok := response.(*cm.ErrorStatusCode)
	require.True(t, ok)
	assert.Equal(t, expectedStatus, statusCode.StatusCode)
	errorResponse, ok := statusCode.GetError()
	require.True(t, ok)
	assert.Equal(t, expectedID, errorResponse.Sys.ID)
	assert.Equal(t, expectedMessage, errorResponse.Message.Or(""))
}

func requireContentfulConflictWithNonemptyMessage(t *testing.T, response any, expectedID string) {
	t.Helper()

	statusCode, ok := response.(*cm.ErrorStatusCode)
	require.True(t, ok)
	assert.Equal(t, http.StatusConflict, statusCode.StatusCode)
	errorResponse, ok := statusCode.GetError()
	require.True(t, ok)
	assert.Equal(t, cm.ErrorSysTypeError, errorResponse.Sys.Type)
	assert.Equal(t, expectedID, errorResponse.Sys.ID)
	assert.NotEmpty(t, errorResponse.Message.Or(""))
}

func assertContentfulErrorID(t *testing.T, body []byte, expectedID string) {
	t.Helper()

	var failure cm.Error
	require.NoError(t, json.Unmarshal(body, &failure))
	assert.Equal(t, cm.ErrorSysTypeError, failure.Sys.Type)
	assert.Equal(t, expectedID, failure.Sys.ID)
}

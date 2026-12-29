package integration_tests_test

import (
	"net/http"
	"strconv"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var livePreviewVariablesResponse = testJSON(map[string]any{
	"sys": map[string]any{
		"space":       map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": "space"}},
		"environment": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": "alias"}},
		"version":     8,
	},
	"variables": map[string]any{
		"global":    "value",
		"localized": map[string]any{"en-US": nil},
		"empty":     map[string]any{},
		"null":      nil,
	},
})

const (
	livePreviewVariablesEndpoint = "/spaces/space/environments/alias/live_preview/variables"
	livePreviewCMAMediaType      = "application/vnd.contentful.management.v1+json"
)

func assertLivePreviewDocument(t *testing.T, response any) {
	t.Helper()

	document, ok := response.(*cm.LivePreviewVariables)
	require.True(t, ok, "expected LivePreviewVariables, got %T", response)
	require.NotNil(t, document)
	assert.Equal(t, 8, document.Sys.Version)
	assert.Equal(t, "space", document.Sys.Space.Sys.ID)
	assert.Equal(t, "alias", document.Sys.Environment.Sys.ID)
	assert.JSONEq(t, testJSON(map[string]any{
		"global": "value", "localized": map[string]any{"en-US": nil}, "empty": map[string]any{}, "null": nil,
	}), string(document.Variables))
}

func assertLivePreviewCMAError(t *testing.T, response any, status int, errorID string) {
	t.Helper()

	failure, ok := response.(*cm.LivePreviewVariablesErrorStatusCode)
	require.True(t, ok, "expected LivePreviewVariablesErrorStatusCode, got %T", response)
	require.NotNil(t, failure)
	assert.Equal(t, status, failure.GetStatusCode())
	cmaError, ok := failure.GetError()
	require.True(t, ok)
	assert.Equal(t, errorID, cmaError.Sys.ID)
}

func TestGetLivePreviewVariables(t *testing.T) {
	t.Parallel()

	params := cm.GetLivePreviewVariablesParams{SpaceID: "space", EnvironmentID: "alias"}
	readClient := func(t *testing.T, status int, contentType, body string) cm.Client {
		t.Helper()

		return testSingleRequestClient(t, status, contentType, body, func(r *http.Request, body []byte) {
			assert.Equal(t, http.MethodGet, r.Method)
			assert.Equal(t, livePreviewVariablesEndpoint, r.URL.RequestURI())
			assert.Empty(t, r.Header.Values("If-Match"))
			assert.Empty(t, r.Header.Values("X-Contentful-Version"))
			assert.Empty(t, body)
		})
	}

	t.Run("ordinary JSON", func(t *testing.T) {
		t.Parallel()

		client := readClient(t, http.StatusOK, "application/json; charset=utf-8", livePreviewVariablesResponse)
		response, err := client.GetLivePreviewVariables(t.Context(), params)
		require.NoError(t, err)
		assertLivePreviewDocument(t, response)
	})

	t.Run("CMA not found", func(t *testing.T) {
		t.Parallel()

		client := readClient(t, http.StatusNotFound, livePreviewCMAMediaType, testJSON(map[string]any{
			"sys": map[string]any{"type": "Error", "id": "NotFound"}, "message": "The resource could not be found.",
		}))
		response, err := client.GetLivePreviewVariables(t.Context(), params)
		require.NoError(t, err)
		assertLivePreviewCMAError(t, response, http.StatusNotFound, "NotFound")
	})

	for name, test := range map[string]struct {
		httpStatus int
		body       map[string]any
		message    string
	}{
		"enterprise feature unavailable":      {httpStatus: http.StatusForbidden, body: map[string]any{"statusCode": 403, "error": "Forbidden", "message": "previewLocalization is not enabled"}, message: "previewLocalization is not enabled"},
		"service error preserves HTTP status": {httpStatus: http.StatusNotFound, body: map[string]any{"statusCode": 500, "error": "Not Found", "message": "Not Found"}, message: "Not Found"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client := readClient(t, test.httpStatus, livePreviewCMAMediaType, testJSON(test.body))
			response, err := client.GetLivePreviewVariables(t.Context(), params)
			require.NoError(t, err)

			failure, ok := response.(*cm.LivePreviewVariablesErrorStatusCode)
			require.True(t, ok, "expected LivePreviewVariablesErrorStatusCode, got %T", response)
			require.NotNil(t, failure)
			assert.Equal(t, test.httpStatus, failure.GetStatusCode())
			_, isCMAError := failure.GetError()
			assert.False(t, isCMAError)

			serviceError, ok := failure.Response.GetLivePreviewVariablesServiceError()
			require.True(t, ok)
			assert.Equal(t, test.message, serviceError.Message)
		})
	}

	for name, body := range map[string]string{
		"missing variables": testJSON(map[string]any{
			"sys": map[string]any{
				"space":       map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": "space"}},
				"environment": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": "alias"}},
				"version":     8,
			},
		}),
		"malformed response": "{",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client := readClient(t, http.StatusOK, "application/json", body)
			response, err := client.GetLivePreviewVariables(t.Context(), params)
			require.Error(t, err)
			assert.Nil(t, response)
		})
	}
}

func TestPutLivePreviewVariables(t *testing.T) {
	t.Parallel()

	put := func(t *testing.T, version, status int, contentType, body string) cm.PutLivePreviewVariablesRes {
		t.Helper()

		client := testSingleRequestClient(t, status, contentType, body, func(r *http.Request, body []byte) {
			assert.Equal(t, http.MethodPut, r.Method)
			assert.Equal(t, livePreviewVariablesEndpoint, r.URL.RequestURI())
			assert.Empty(t, r.Header.Values("If-Match"))
			assert.Equal(t, livePreviewCMAMediaType, r.Header.Get("Content-Type"))
			assert.Equal(t, []string{strconv.Itoa(version)}, r.Header.Values("X-Contentful-Version"))
			assert.JSONEq(t, testJSON(map[string]any{
				"variables": map[string]any{
					"global": "value", "localized": map[string]any{"en-US": nil}, "empty": map[string]any{}, "null": nil,
				},
			}), string(body))
		})
		response, err := client.PutLivePreviewVariables(t.Context(), &cm.LivePreviewVariablesData{Variables: []byte(testJSON(map[string]any{
			"global": "value", "localized": map[string]any{"en-US": nil}, "empty": map[string]any{}, "null": nil,
		}))}, cm.PutLivePreviewVariablesParams{SpaceID: "space", EnvironmentID: "alias", XContentfulVersion: version})
		require.NoError(t, err)

		return response
	}

	for name, version := range map[string]int{"create version zero": 0, "update exact version": 7} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			response := put(t, version, http.StatusOK, "application/json", livePreviewVariablesResponse)
			assertLivePreviewDocument(t, response)
		})
	}

	t.Run("version conflict", func(t *testing.T) {
		t.Parallel()

		response := put(t, 7, http.StatusConflict, livePreviewCMAMediaType, testJSON(map[string]any{
			"sys": map[string]any{"type": "Error", "id": "VersionMismatch"}, "message": "The given version value is not the current one",
		}))
		assertLivePreviewCMAError(t, response, http.StatusConflict, "VersionMismatch")
	})

	t.Run("validation without optional fields", func(t *testing.T) {
		t.Parallel()

		response := put(t, 0, http.StatusUnprocessableEntity, "application/json", testJSON(map[string]any{
			"sys": map[string]any{"type": "Error", "id": "ValidationFailed"}, "message": "Validation error",
			"details": map[string]any{"errors": []any{map[string]any{"name": "required", "details": "Required property"}}},
		}))
		assertLivePreviewCMAError(t, response, http.StatusUnprocessableEntity, "ValidationFailed")
	})
}

func TestDeleteLivePreviewVariables(t *testing.T) {
	t.Parallel()

	client := testSingleRequestClient(t, http.StatusNoContent, "", "", func(r *http.Request, body []byte) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, livePreviewVariablesEndpoint, r.URL.RequestURI())
		assert.Empty(t, r.Header.Values("If-Match"))
		assert.Empty(t, r.Header.Values("X-Contentful-Version"))
		assert.Empty(t, body)
	})
	response, err := client.DeleteLivePreviewVariables(t.Context(), cm.DeleteLivePreviewVariablesParams{SpaceID: "space", EnvironmentID: "alias"})
	require.NoError(t, err)
	require.IsType(t, &cm.NoContent{}, response)
}

func TestLivePreviewVariablesMockLifecycle(t *testing.T) {
	t.Parallel()

	server, testServer := testContentfulManagementHTTPTestServer(t, cmt.WithRateLimitPerSecond(100))
	server.RegisterSpaceEnvironment("space", "environment")

	client := testContentfulManagementClient(t, testServer, cmt.ValidAccessToken)
	getParams := cm.GetLivePreviewVariablesParams{SpaceID: "space", EnvironmentID: "environment"}
	putParams := cm.PutLivePreviewVariablesParams{SpaceID: "space", EnvironmentID: "environment"}
	deleteParams := cm.DeleteLivePreviewVariablesParams{SpaceID: "space", EnvironmentID: "environment"}

	requireMissingDocument := func() {
		t.Helper()

		response, err := client.GetLivePreviewVariables(t.Context(), getParams)
		require.NoError(t, err)

		failure, ok := response.(*cm.LivePreviewVariablesErrorStatusCode)
		require.True(t, ok)
		require.Equal(t, http.StatusNotFound, failure.StatusCode)
		cmaError, ok := failure.GetError()
		require.True(t, ok)
		require.Equal(t, "NotFound", cmaError.Sys.ID)
		require.Empty(t, cmaError.Details) // A missing Environment has details identifying the parent.
	}
	requireMissingDocument()

	created, err := client.PutLivePreviewVariables(t.Context(), &cm.LivePreviewVariablesData{Variables: []byte(testJSON(map[string]any{"remove": "value", "localized": map[string]any{"en-US": "value"}}))}, putParams)
	require.NoError(t, err)

	createdDocument, ok := created.(*cm.LivePreviewVariables)
	require.True(t, ok)
	require.Equal(t, 1, createdDocument.Sys.Version)

	conflict, err := client.PutLivePreviewVariables(t.Context(), &cm.LivePreviewVariablesData{Variables: []byte(testJSON(map[string]any{}))}, putParams)
	require.NoError(t, err)

	conflictDocument, ok := conflict.(*cm.LivePreviewVariablesErrorStatusCode)
	require.True(t, ok)
	require.Equal(t, http.StatusConflict, conflictDocument.StatusCode)

	putParams.XContentfulVersion = 1
	updated, err := client.PutLivePreviewVariables(t.Context(), &cm.LivePreviewVariablesData{Variables: []byte(testJSON(map[string]any{"localized": map[string]any{}, "null": nil, "empty": ""}))}, putParams)
	require.NoError(t, err)

	updatedDocument, ok := updated.(*cm.LivePreviewVariables)
	require.True(t, ok)
	require.Equal(t, 2, updatedDocument.Sys.Version)
	read, err := client.GetLivePreviewVariables(t.Context(), getParams)
	require.NoError(t, err)

	readDocument, ok := read.(*cm.LivePreviewVariables)
	require.True(t, ok)
	require.JSONEq(t, testJSON(map[string]any{"localized": map[string]any{}, "null": nil, "empty": ""}), string(readDocument.Variables))

	putParams.XContentfulVersion = 2
	empty, err := client.PutLivePreviewVariables(t.Context(), &cm.LivePreviewVariablesData{Variables: []byte(testJSON(map[string]any{}))}, putParams)
	require.NoError(t, err)

	emptyDocument, ok := empty.(*cm.LivePreviewVariables)
	require.True(t, ok)
	require.Equal(t, 3, emptyDocument.Sys.Version)
	read, err = client.GetLivePreviewVariables(t.Context(), getParams)
	require.NoError(t, err)

	readDocument, ok = read.(*cm.LivePreviewVariables)
	require.True(t, ok)
	require.JSONEq(t, testJSON(map[string]any{}), string(readDocument.Variables))

	for range 2 {
		deleted, deleteErr := client.DeleteLivePreviewVariables(t.Context(), deleteParams)
		require.NoError(t, deleteErr)
		require.IsType(t, &cm.NoContent{}, deleted)
		requireMissingDocument()
	}
	// An absent document accepts the old version and restarts at version 1.
	recreated, err := client.PutLivePreviewVariables(t.Context(), &cm.LivePreviewVariablesData{Variables: []byte(testJSON(map[string]any{}))}, putParams)
	require.NoError(t, err)

	recreatedDocument, ok := recreated.(*cm.LivePreviewVariables)
	require.True(t, ok)
	require.Equal(t, 1, recreatedDocument.Sys.Version)

	// Version 1 from the previous lifetime also authorizes a write to the recreated document.
	putParams.XContentfulVersion = 1
	reused, err := client.PutLivePreviewVariables(t.Context(), &cm.LivePreviewVariablesData{Variables: []byte(testJSON(map[string]any{"reused": "version"}))}, putParams)
	require.NoError(t, err)

	reusedDocument, ok := reused.(*cm.LivePreviewVariables)
	require.True(t, ok)
	require.Equal(t, 2, reusedDocument.Sys.Version)
	require.JSONEq(t, testJSON(map[string]any{"reused": "version"}), string(reusedDocument.Variables))

	deletedEnvironment, err := client.DeleteEnvironment(t.Context(), cm.DeleteEnvironmentParams{SpaceID: "space", EnvironmentID: "environment"})
	require.NoError(t, err)
	require.IsType(t, &cm.NoContent{}, deletedEnvironment)
	server.RegisterSpaceEnvironment("space", "environment")
	requireMissingDocument()
}

package cmtesting_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTeamHTTPVersionPreconditions(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer(cmt.WithRateLimitPerSecond(100))
	require.NoError(t, err)

	const path = "/organizations/organization/teams/team"

	request := func(req *http.Request, status int) map[string]any {
		t.Helper()
		req.Header.Set("Authorization", "Bearer "+cmt.ValidAccessToken)

		response := httptest.NewRecorder()
		server.ServeHTTP(response, req)
		require.Equal(t, status, response.Code, response.Body.String())

		return testJSONObject(response.Body.String())
	}
	put := func(name, description, version string, status int) map[string]any {
		t.Helper()

		body := testJSON(map[string]any{"name": name, "description": description})
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/vnd.contentful.management.v1+json")
		req.Header.Set("X-Contentful-Version", version)

		return request(req, status)
	}

	assertTeam := func(team map[string]any, name, description string, version json.Number) {
		t.Helper()
		assert.Equal(t, name, team["name"])
		assert.Equal(t, description, team["description"])
		sys, ok := team["sys"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, version, sys["version"])
	}

	assertRejected := func(version string, unchanged map[string]any) {
		t.Helper()

		response := put("Rejected", "Not stored", version, http.StatusConflict)
		assert.Equal(t, map[string]any{"type": "Error", "id": "VersionMismatch"}, response["sys"])
		message, ok := response["message"].(string)
		require.True(t, ok)
		assert.NotEmpty(t, message)

		stored := request(httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil), http.StatusOK)
		assert.Equal(t, unchanged, stored)
	}

	created := put("Original", "First", "0", http.StatusCreated)
	assertTeam(created, "Original", "First", "0")
	assertRejected("1", created)

	updated := put("Updated", "Second", "0", http.StatusOK)
	assertTeam(updated, "Updated", "Second", "1")
	assertRejected("0", updated)

	latest := put("Latest", "Third", "1", http.StatusOK)
	assertTeam(latest, "Latest", "Third", "2")
}

func TestGetTeamsReturnsDocumentedPagination(t *testing.T) {
	t.Parallel()

	server, err := cmt.NewContentfulManagementServer()
	require.NoError(t, err)

	for _, teamID := range []string{"charlie", "alpha", "bravo"} {
		server.SetTeam("organization", teamID, cm.TeamData{Name: teamID})
	}

	response, err := server.Handler().GetTeams(t.Context(), cm.GetTeamsParams{
		OrganizationID: "organization",
		Skip:           cm.NewOptInt64(1),
		Limit:          cm.NewOptInt64(1),
	})
	require.NoError(t, err)

	page, ok := response.(*cm.TeamCollection)
	require.True(t, ok)
	assert.Equal(t, 3, page.Total.Or(-1))
	assert.Equal(t, 1, page.Skip.Or(-1))
	assert.Equal(t, 1, page.Limit.Or(-1))
	require.Len(t, page.Items, 1)
	assert.Equal(t, "bravo", page.Items[0].Sys.ID)

	beyondEndResponse, err := server.Handler().GetTeams(t.Context(), cm.GetTeamsParams{
		OrganizationID: "organization",
		Skip:           cm.NewOptInt64(999999),
		Limit:          cm.NewOptInt64(1),
	})
	require.NoError(t, err)

	beyondEnd, ok := beyondEndResponse.(*cm.TeamCollection)
	require.True(t, ok)
	assert.Equal(t, 3, beyondEnd.Total.Or(-1))
	assert.Equal(t, 999999, beyondEnd.Skip.Or(-1))
	assert.Equal(t, 1, beyondEnd.Limit.Or(-1))
	assert.Empty(t, beyondEnd.Items)
}

func TestGetTeamsEnforcesUserManagementLimitMaximum(t *testing.T) {
	t.Parallel()

	handler := cmt.NewHandler()
	maximumResponse, err := handler.GetTeams(t.Context(), cm.GetTeamsParams{
		OrganizationID: "organization",
		Limit:          cm.NewOptInt64(100),
	})
	require.NoError(t, err)

	_, ok := maximumResponse.(*cm.TeamCollection)
	require.True(t, ok)

	response, err := handler.GetTeams(t.Context(), cm.GetTeamsParams{
		OrganizationID: "organization",
		Limit:          cm.NewOptInt64(101),
	})
	require.NoError(t, err)

	statusCode, ok := response.(*cm.ErrorStatusCode)
	require.True(t, ok)
	assert.Equal(t, http.StatusBadRequest, statusCode.StatusCode)
}

package integration_tests_test

import (
	"net/http"
	"net/url"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTeamClientWireContract(t *testing.T) {
	t.Parallel()

	responseBody := testJSON(map[string]any{
		"sys": map[string]any{
			"type": "Team", "id": "team-id", "version": 8,
			"organization": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Organization", "id": "organization-id"}},
		},
		"name": "Test Team", "description": "",
	})
	wantBody := testJSON(map[string]any{"name": "Test Team", "description": ""})

	for _, contentType := range []string{"application/json", "application/vnd.contentful.management.v1+json"} {
		t.Run("create/"+contentType, func(t *testing.T) {
			t.Parallel()

			client := testSingleRequestClient(t, http.StatusCreated, contentType, responseBody, func(r *http.Request, body []byte) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/organizations/organization-id/teams", r.URL.RequestURI())
				assert.Empty(t, r.Header.Values("X-Contentful-Version"))
				assert.JSONEq(t, wantBody, string(body))
			})
			response, err := client.CreateTeam(t.Context(), &cm.TeamData{Name: "Test Team", Description: cm.NewNilString("")}, cm.CreateTeamParams{OrganizationID: "organization-id"})
			require.NoError(t, err)

			created, ok := response.(*cm.TeamStatusCode)
			require.True(t, ok, "expected a TeamStatusCode, got %T", response)
			require.NotNil(t, created)
			assert.Equal(t, http.StatusCreated, created.StatusCode)
			assertTeamResponse(t, created.Response)
		})

		t.Run("read/"+contentType, func(t *testing.T) {
			t.Parallel()

			client := testSingleRequestClient(t, http.StatusOK, contentType, responseBody, func(r *http.Request, body []byte) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/organizations/organization-id/teams/team-id", r.URL.RequestURI())
				assert.Empty(t, r.Header.Values("X-Contentful-Version"))
				assert.Empty(t, body)
			})
			response, err := client.GetTeam(t.Context(), cm.GetTeamParams{OrganizationID: "organization-id", TeamID: "team-id"})
			require.NoError(t, err)

			team, ok := response.(*cm.Team)
			require.True(t, ok, "expected a Team, got %T", response)
			require.NotNil(t, team)
			assertTeamResponse(t, *team)
		})

		t.Run("update/"+contentType, func(t *testing.T) {
			t.Parallel()

			client := testSingleRequestClient(t, http.StatusOK, contentType, responseBody, func(r *http.Request, body []byte) {
				assert.Equal(t, http.MethodPut, r.Method)
				assert.Equal(t, "/organizations/organization-id/teams/team-id", r.URL.RequestURI())
				assert.Equal(t, []string{"7"}, r.Header.Values("X-Contentful-Version"))
				assert.JSONEq(t, wantBody, string(body))
			})
			response, err := client.PutTeam(t.Context(), &cm.TeamData{Name: "Test Team", Description: cm.NewNilString("")}, cm.PutTeamParams{OrganizationID: "organization-id", TeamID: "team-id", XContentfulVersion: 7})
			require.NoError(t, err)

			updated, ok := response.(*cm.TeamStatusCode)
			require.True(t, ok, "expected a TeamStatusCode, got %T", response)
			require.NotNil(t, updated)
			assert.Equal(t, http.StatusOK, updated.StatusCode)
			assertTeamResponse(t, updated.Response)
		})
	}
}

func assertTeamResponse(t *testing.T, team cm.Team) {
	t.Helper()

	assert.Equal(t, "team-id", team.Sys.ID)
	assert.Equal(t, "organization-id", team.Sys.Organization.Sys.ID)
	assert.Equal(t, 8, team.Sys.Version)
	assert.Equal(t, "Test Team", team.Name)
	assert.Equal(t, cm.NilString{Value: ""}, team.Description)
}

func TestGetTeamsAcceptsListItemsWithoutVersion(t *testing.T) {
	t.Parallel()

	responseBody := testJSON(map[string]any{
		"sys": map[string]any{
			"type": "Array",
		},
		"total": 1,
		"skip":  0,
		"limit": 100,
		"items": []any{
			map[string]any{
				"sys": map[string]any{
					"type": "Team",
					"id":   "team-id",
					"organization": map[string]any{
						"sys": map[string]any{
							"type":     "Link",
							"linkType": "Organization",
							"id":       "organization-id",
						},
					},
				},
				"name":        "Test Team",
				"description": nil,
			},
		},
	})
	client := testSingleRequestClient(t, http.StatusOK, "application/json", responseBody, func(r *http.Request, body []byte) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/organizations/organization-id/teams", r.URL.Path)
		assert.Equal(t, []string{"Bearer " + cmt.ValidAccessToken}, r.Header.Values("Authorization"))
		assert.Empty(t, body)
		assert.Equal(t, url.Values{"skip": {"0"}, "limit": {"100"}}, r.URL.Query())
	})

	response, err := client.GetTeams(t.Context(), cm.GetTeamsParams{
		OrganizationID: "organization-id",
		Skip:           cm.NewOptInt64(0),
		Limit:          cm.NewOptInt64(100),
	})
	require.NoError(t, err)

	teams, ok := response.(*cm.TeamCollection)
	require.True(t, ok)
	require.Len(t, teams.Items, 1)
	assert.Equal(t, "team-id", teams.Items[0].Sys.ID)
	assert.Equal(t, "Test Team", teams.Items[0].Name)
	assert.Equal(t, "organization-id", teams.Items[0].Sys.Organization.Sys.ID)
	assert.Equal(t, cm.NewNilStringNull(), teams.Items[0].Description)
}

func TestGetTeamsAcceptsCollectionWithoutPaginationMetadata(t *testing.T) {
	t.Parallel()

	responseBody := testJSON(map[string]any{
		"sys":   map[string]any{"type": "Array"},
		"items": []any{},
	})
	client := testSingleRequestClient(t, http.StatusOK, "application/json", responseBody, func(r *http.Request, body []byte) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/organizations/organization-id/teams", r.URL.Path)
		assert.Equal(t, []string{"Bearer " + cmt.ValidAccessToken}, r.Header.Values("Authorization"))
		assert.Empty(t, body)
		assert.Empty(t, r.URL.RawQuery)
	})

	response, err := client.GetTeams(t.Context(), cm.GetTeamsParams{
		OrganizationID: "organization-id",
	})
	require.NoError(t, err)

	teams, ok := response.(*cm.TeamCollection)
	require.True(t, ok)
	assert.Empty(t, teams.Items)
	assert.False(t, teams.Total.IsSet())
	assert.False(t, teams.Skip.IsSet())
	assert.False(t, teams.Limit.IsSet())
}

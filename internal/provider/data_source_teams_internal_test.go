package provider

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errInjectedTeamListTransport = errors.New("injected transport failure")

func TestTeamsDataSourceComputedTeamAttributes(t *testing.T) {
	t.Parallel()

	teams, ok := TeamsDataSourceSchema(t.Context()).Attributes["teams"].(datasourceschema.ListNestedAttribute)
	require.True(t, ok)
	assert.True(t, teams.IsComputed())
	assert.False(t, teams.IsOptional())

	items := teams.NestedObject.Attributes
	require.Len(t, items, 3)

	for _, name := range []string{"team_id", "name", "description"} {
		item, ok := items[name]
		require.True(t, ok, "missing teams item attribute %q", name)
		assert.Equal(t, types.StringType, item.GetType(), name)
		assert.True(t, item.IsComputed(), name)
		assert.False(t, item.IsOptional(), name)
		assert.False(t, item.IsRequired(), name)
	}
}

func discoveryTeam(org, id, name string, description any) map[string]any {
	return map[string]any{
		"sys": map[string]any{
			"type": "Team", "id": id,
			"organization": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Organization", "id": org}},
		},
		"name": name, "description": description,
	}
}

func TestTeamsDataSourcePagination(t *testing.T) {
	t.Parallel()

	first := make([]string, 0, 100)
	want := []map[string]any{{"team_id": "team-000", "name": "Last page", "description": nil}}

	for i := 1; i <= 100; i++ {
		id := fmt.Sprintf("team-%03d", i)
		name := fmt.Sprintf("Team %d", i)
		first = append(first, testJSON(discoveryTeam("org", id, name, "First page")))
		want = append(want, map[string]any{"team_id": id, "name": name, "description": "First page"})
	}

	last := discoveryTeam("org", "team-000", "Last page", nil)
	for _, test := range []struct {
		name       string
		pages      []string
		secondSkip int
		expected   []map[string]any
	}{
		{
			name:       "sort across pages",
			pages:      []string{discoveryPage(0, 100, 101, first...), discoveryPage(100, 100, 101, testJSON(last))},
			secondSkip: 100,
			expected:   want,
		},
		{
			name: "without total continue until empty",
			pages: []string{
				testJSON(map[string]any{"sys": map[string]any{"type": "Array"}, "items": []any{last}}),
				testJSON(map[string]any{"sys": map[string]any{"type": "Array"}, "items": []any{}}),
			},
			secondSkip: 1,
			expected:   want[:1],
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var requests []string

			response := discoveryReadTest(t.Context(), t, NewTeamsDataSource, map[string]any{"organization_id": "org"}, roundTripFunc(func(request *http.Request) (*http.Response, error) {
				assert.Equal(t, "Bearer synthetic-token", request.Header.Get("Authorization"))
				requests = append(requests, request.Method+" "+request.URL.RequestURI())
				require.LessOrEqual(t, len(requests), len(test.pages))

				return discoveryHTTPResponse(request, http.StatusOK, test.pages[len(requests)-1]), nil
			}))
			assert.Equal(t, []string{
				"GET /base/organizations/org/teams?limit=100&skip=0",
				fmt.Sprintf("GET /base/organizations/org/teams?limit=100&skip=%d", test.secondSkip),
			}, requests)
			require.Empty(t, response.Diagnostics)
			discoveryStateAttribute(t, response, "teams", testJSON(test.expected))
		})
	}
}

func TestTeamsDataSourceRejectsIncompleteResults(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		status  int
		body    string
		err     error
		summary string
		detail  string
	}{
		{
			name: "wrong organization", status: http.StatusOK,
			body:    discoveryPage(1, 100, 2, testJSON(discoveryTeam("other", "second", "Second", nil))),
			summary: "Unexpected response identity", detail: "different organization",
		},
		{
			name: "API error", status: http.StatusBadRequest,
			body:    testJSON(map[string]any{"sys": map[string]any{"type": "Error", "id": "BadRequest"}, "message": "Injected team-list failure"}),
			summary: "Failed to read teams", detail: "BadRequest: Injected team-list failure",
		},
		{
			name: "transport failure", err: errInjectedTeamListTransport,
			summary: "Failed to read teams", detail: "injected transport failure",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var requests []string

			response := discoveryReadTest(t.Context(), t, NewTeamsDataSource, map[string]any{"organization_id": "org"}, roundTripFunc(func(request *http.Request) (*http.Response, error) {
				requests = append(requests, request.Method+" "+request.URL.RequestURI())
				if len(requests) == 1 {
					first := discoveryTeam("org", "first", "First", nil)

					return discoveryHTTPResponse(request, http.StatusOK, discoveryPage(0, 100, 2, testJSON(first))), nil
				}

				if test.err != nil {
					return nil, test.err
				}

				return discoveryHTTPResponse(request, test.status, test.body), nil
			}))
			assert.Equal(t, []string{"GET /base/organizations/org/teams?limit=100&skip=0", "GET /base/organizations/org/teams?limit=100&skip=1"}, requests)
			assert.True(t, response.State.Raw.IsNull())
			require.Len(t, response.Diagnostics, 1)
			assert.True(t, response.Diagnostics.HasError())
			assert.Equal(t, test.summary, response.Diagnostics[0].Summary())
			assert.Contains(t, response.Diagnostics[0].Detail(), test.detail)
		})
	}
}

package contentfulmanagement_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppAccessTokenRequiresJWT(t *testing.T) {
	t.Parallel()

	transport := &transportClientStub{err: io.ErrUnexpectedEOF}
	client, err := cm.NewClient(cm.DefaultServerURL, cm.NewAccessTokenSecuritySource("management-token"), cm.WithClient(transport))
	require.NoError(t, err)

	params := cm.CreateAppAccessTokenParams{SpaceID: "space", EnvironmentID: "environment", AppDefinitionID: "app"}

	_, err = client.CreateAppAccessToken(t.Context(), params)
	require.Error(t, err)
	require.Nil(t, transport.request)

	_, err = client.CreateAppAccessToken(cm.WithAppJWT(t.Context(), ""), params)
	require.Error(t, err)
	require.Nil(t, transport.request)
}

func TestAppAccessTokenRequestCredentials(t *testing.T) {
	t.Parallel()

	type credential struct {
		method, path  string
		authorization []string
	}

	var (
		mutex              sync.Mutex
		expected, requests []credential
		writeErrors        []error
	)

	expect := func(method, path, authorization string) {
		mutex.Lock()
		defer mutex.Unlock()

		expected = append(expected, credential{method, path, []string{authorization}})
	}

	issued := testJSON(map[string]any{"token": "issued", "sys": map[string]any{"expiresAt": "2030-01-01T00:00:00Z"}})
	user := testJSON(map[string]any{
		"sys":   map[string]any{"type": "User", "id": "user", "version": 1},
		"email": "", "firstName": "", "lastName": "",
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		body := user

		if r.Method == http.MethodPost {
			body = issued

			w.WriteHeader(http.StatusCreated)
		}

		_, err := io.WriteString(w, body)

		mutex.Lock()
		defer mutex.Unlock()

		requests = append(requests, credential{r.Method, r.URL.RequestURI(), r.Header.Values("Authorization")})
		if err != nil {
			writeErrors = append(writeErrors, err)
		}
	}))

	t.Cleanup(func() {
		server.Close()
		assert.Empty(t, writeErrors)
		assert.ElementsMatch(t, expected, requests)
	})

	client, err := cm.NewClient(server.URL, cm.NewAccessTokenSecuritySource("management-token"), cm.WithClient(server.Client()))
	require.NoError(t, err)

	for _, app := range []string{"first", "second"} {
		ctx := cm.WithAppJWT(t.Context(), "jwt-"+app)
		t.Run(app, func(t *testing.T) {
			t.Parallel()

			expect(http.MethodPost, "/spaces/space/environments/environment/app_installations/"+app+"/access_tokens", "Bearer jwt-"+app)

			response, err := client.CreateAppAccessToken(ctx, cm.CreateAppAccessTokenParams{
				SpaceID: "space", EnvironmentID: "environment", AppDefinitionID: app,
			})
			require.NoError(t, err)
			require.IsType(t, &cm.CreateAppAccessTokenCreated{}, response)
		})
	}

	t.Run("management", func(t *testing.T) {
		t.Parallel()

		expect(http.MethodGet, "/users/me", "Bearer management-token")

		response, err := client.GetAuthenticatedUser(cm.WithAppJWT(t.Context(), "jwt-first"))
		require.NoError(t, err)
		require.IsType(t, &cm.User{}, response)
	})
}

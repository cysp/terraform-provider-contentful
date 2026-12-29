package integration_tests_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/require"
)

func testContentfulManagementClient(t *testing.T, server *httptest.Server, accessToken string) cm.Client {
	t.Helper()

	client, err := cm.NewClient(
		server.URL,
		cm.NewAccessTokenSecuritySource(accessToken),
		cm.WithClient(cm.NewTransportClient(server.Client(), cm.DefaultUserAgent)),
	)
	require.NoError(t, err)
	require.NotNil(t, client)

	return *client
}

// Each wire case makes one client call. Wait for the handler to finish before
// inspecting the request, including when the client rejects the response.
func testSingleRequestClient(t *testing.T, status int, contentType, response string, check func(*http.Request, []byte)) cm.Client {
	t.Helper()

	var (
		mutex             sync.Mutex
		calls             int
		request           *http.Request
		body              []byte
		readErr, writeErr error
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		defer mutex.Unlock()

		calls++
		request = r.Clone(r.Context())
		body, readErr = io.ReadAll(r.Body)

		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}

		w.WriteHeader(status)
		_, writeErr = io.WriteString(w, response)
	}))

	t.Cleanup(func() {
		server.Close()
		require.Equal(t, 1, calls)
		require.NoError(t, readErr)
		require.NoError(t, writeErr)
		check(request, body)
	})

	return testContentfulManagementClient(t, server, cmt.ValidAccessToken)
}

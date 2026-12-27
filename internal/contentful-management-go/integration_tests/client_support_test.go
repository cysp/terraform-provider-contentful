package integration_tests_test

import (
	"net/http/httptest"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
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

package provider_test

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/stretchr/testify/require"
)

func TestAccContentTypeActions(t *testing.T) {
	t.Parallel()
	runtime := newTerraformTestRuntime(t)
	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "environment")
	handler := &contentTypeActivationTestHandler{delegate: server}
	httpServer := httptest.NewServer(handler)
	t.Cleanup(httpServer.Close)
	runtime.providerURL = httpServer.URL
	fixture, err := os.ReadFile("testdata/content_type_actions/main.tf")
	require.NoError(t, err)
	runtime.writeConfig(t, string(fixture))

	apply := func(args ...string) {
		t.Helper()
		output, err := runtime.run(t.Context(), append([]string{"apply", "-auto-approve"}, args...)...)
		require.NoError(t, err, output)
	}
	checkRemote := func(version, published int) {
		t.Helper()
		response, err := server.Handler().GetContentType(t.Context(), cm.GetContentTypeParams{SpaceID: "space", EnvironmentID: "environment", ContentTypeID: "article"})
		require.NoError(t, err)

		ct, ok := response.(*cm.ContentType)
		require.True(t, ok, "%T", response)
		require.Equal(t, version, ct.Sys.Version)
		require.Equal(t, published, ct.Sys.PublishedVersion.Or(0))
	}

	const (
		activate   = "-invoke=action.contentful_content_type_activate.article"
		deactivate = "-invoke=action.contentful_content_type_deactivate.article"
		edit       = "-var=description=Second draft"
	)

	apply()
	checkRemote(1, 0)

	version, err := runtime.run(t.Context(), "output", "-raw", "version")
	require.NoError(t, err, version)
	require.Equal(t, "1", strings.TrimSpace(version))
	apply("-var=activate=true")
	checkRemote(1, 0)
	apply(edit)
	checkRemote(2, 0)

	output, err := runtime.run(t.Context(), "apply", "-auto-approve", activate)
	require.Error(t, err, output)
	require.Contains(t, output, "VersionMismatch")
	checkRemote(2, 0)
	apply(activate, "-var=draft_version=2")
	checkRemote(3, 2)
	require.Equal(t, []int64{1, 2}, handler.activationVersionHistory())
	apply(deactivate)
	checkRemote(4, 0)
	apply(deactivate)
	checkRemote(4, 0)

	output, err = runtime.run(t.Context(), "apply", "-auto-approve", deactivate, "-var=target=missing")
	require.Error(t, err, output)
	require.Contains(t, output, "NotFound")
	apply(edit, "-var=activate=true")
	checkRemote(4, 0)
	apply("-var=description=Automatic draft", "-var=activate=true")
	checkRemote(6, 5)

	// Hold a failed automatic activation, then cancel its recovery by opting into drafts.
	handler.failActivation.Store(true)

	output, err = runtime.run(t.Context(), "apply", "-auto-approve", "-var=description=Pending draft", "-var=activate=true")
	require.Error(t, err, output)
	checkRemote(7, 5)
	handler.failActivation.Store(false)
	apply("-var=description=Pending draft")
	checkRemote(7, 5)
	apply("-var=description=Pending draft", "-var=activate=true")
	checkRemote(7, 5)
}

func TestAccContentTypeActivateActionOrdersEditorInterfaceUpdates(t *testing.T) {
	t.Parallel()
	runtime := newTerraformTestRuntime(t)
	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "environment")
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	runtime.providerURL = httpServer.URL
	main, err := os.ReadFile("testdata/content_type_activation_trigger/main.tf")
	require.NoError(t, err)
	runtime.writeConfig(t, string(main))

	for _, args := range [][]string{{"apply", "-auto-approve"}, {"apply", "-auto-approve", "-var=updated=true"}} {
		output, err := runtime.run(t.Context(), args...)
		require.NoError(t, err, output)
	}
}

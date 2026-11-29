package provider_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccEntryArchiveActions(t *testing.T) {
	t.Parallel()
	skipWhenNotMocked(t)

	runtime := newTerraformTestRuntime(t)
	fixture := newEntryAcceptanceFixture(t)
	server := httptest.NewServer(fixture.recorder)
	t.Cleanup(server.Close)
	runtime.providerURL = server.URL

	const actions = `
action "contentful_entry_archive" "article" {
  config {
    space_id = "space"
    environment_id = "environment"
    entry_id = "entry"
  }
}
action "contentful_entry_unarchive" "article" {
  config {
    space_id = "space"
    environment_id = "environment"
    entry_id = "entry"
  }
}
action "contentful_entry_unpublish" "article" {
  config {
    space_id = "space"
    environment_id = "environment"
    entry_id = "entry"
  }
}
`

	runtime.writeConfig(t, managedEntryConfig("before")+actions)
	output, err := runtime.run(t.Context(), "apply", "-auto-approve")
	require.NoError(t, err, output)

	invoke := func(name string) (string, error) {
		return runtime.run(t.Context(), "apply", "-auto-approve", "-invoke=action.contentful_entry_"+name+".article")
	}

	fixture.recorder.reset()

	output, err = invoke("archive")
	require.Error(t, err)
	require.Contains(t, output, "Cannot archive published")
	require.True(t, getTestEntry(t, fixture.server).Sys.PublishedVersion.IsSet())
	requireArchiveActionRequest(t, fixture, http.MethodPut)

	output, err = invoke("unpublish")
	require.NoError(t, err, output)
	fixture.recorder.reset()

	output, err = invoke("archive")
	require.NoError(t, err, output)
	requireArchiveActionRequest(t, fixture, http.MethodPut)
	require.True(t, getTestEntry(t, fixture.server).Sys.ArchivedVersion.IsSet())

	runtime.writeConfig(t, managedEntryConfig("after")+actions)
	output, err = runtime.run(t.Context(), "apply", "-auto-approve")
	require.Error(t, err, output)
	require.Contains(t, output, "Failed to update entry")
	require.True(t, getTestEntry(t, fixture.server).Sys.ArchivedVersion.IsSet())

	fixture.recorder.reset()

	output, err = invoke("unarchive")
	require.NoError(t, err, output)
	requireArchiveActionRequest(t, fixture, http.MethodDelete)
	entry := getTestEntry(t, fixture.server)
	require.False(t, entry.Sys.ArchivedVersion.IsSet())
	require.False(t, entry.Sys.PublishedVersion.IsSet())
	output, err = runtime.run(t.Context(), "apply", "-auto-approve")
	require.NoError(t, err, output)
	require.True(t, getTestEntry(t, fixture.server).Sys.PublishedVersion.IsSet())

	output, err = runtime.run(t.Context(), "destroy", "-auto-approve")
	require.NoError(t, err, output)
	output, err = invoke("archive")
	require.Error(t, err)
	require.Contains(t, output, "NotFound")
	require.NoError(t, fixture.errorSink.error())
}

func requireArchiveActionRequest(t *testing.T, fixture *entryTestFixture, method string) {
	t.Helper()

	requests := fixture.recorder.snapshot()
	require.Len(t, requests, 1)
	require.Equal(t, method, requests[0].method)
	require.Equal(t, entryTestUpdatePath+"/archived", requests[0].path)
	require.Empty(t, requests[0].versionValues)
	require.Empty(t, requests[0].body)
}

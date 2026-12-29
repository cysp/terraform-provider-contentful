package provider_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/stretchr/testify/require"
)

func TestAccWebhookResourceTransformationValidationRecovery(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "master")
	server.SetWebhookDefinition("space", "webhook", cm.WebhookDefinitionData{
		Name: "Webhook", URL: "https://example.invalid/webhook", Topics: []string{"Entry.publish"}, Active: cm.NewOptBool(true),
		Transformation: cm.NewOptNilWebhookDefinitionTransformation(cm.WebhookDefinitionTransformation{Method: cm.NewOptString("HEAD")}),
	})

	recorder := newCMARequestRecorder(t, server)
	httpServer := httptest.NewServer(recorder)
	t.Cleanup(httpServer.Close)
	runtime := newTerraformTestRuntime(t)
	runtime.providerURL = httpServer.URL
	configuration := func(name, method string) string {
		return fmt.Sprintf(`
 resource "contentful_webhook" "test" {
 space_id = "space"
 name = %q
 url = "https://example.invalid/webhook"
 topics = ["Entry.publish"]
 transformation = { method = %q }
 lifecycle { ignore_changes = [transformation] }
 }
 `, name, method)
	}
	runtime.writeConfig(t, configuration("Webhook", "POST"))
	output, err := runtime.run(t.Context(), "import", "-input=false", "-no-color", "contentful_webhook.test", "space/webhook")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color", "-detailed-exitcode")
	require.NoError(t, err, output)
	runtime.writeConfig(t, configuration("Changed", "POST"))
	output, err = runtime.run(t.Context(), "apply", "-auto-approve", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "Invalid webhook transformation value")
	require.Empty(t, recorder.mutations())
	runtime.writeConfig(t, configuration("Webhook", "HEAD"))
	output, err = runtime.run(t.Context(), "destroy", "-auto-approve", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "Invalid webhook transformation value")
	require.Empty(t, recorder.mutations())
	runtime.writeConfig(t, configuration("Webhook", "POST"))
	output, err = runtime.run(t.Context(), "destroy", "-auto-approve", "-input=false", "-no-color")
	require.NoError(t, err, output)

	writes := recorder.mutations()
	require.Len(t, writes, 1)
	require.Equal(t, http.MethodDelete, writes[0].method)
	require.Equal(t, "/spaces/space/webhook_definitions/webhook", writes[0].path)

	_, exists := server.StoredWebhookDefinition("space", "webhook")
	require.False(t, exists)
}

package provider_test

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	extensionVisiblePlanSentinel       = "PLAN_EXTENSION_VISIBLE_SENTINEL_7f3d1b"
	extensionSensitivePlanSentinel     = "PLAN_EXTENSION_SENSITIVE_SENTINEL_0ae76c"
	webhookPasswordPlanSentinel        = "PLAN_WEBHOOK_BASIC_PASSWORD_SENTINEL_91ca42" //nolint:gosec // Harmless test sentinel, not a credential.
	webhookVisibleHeaderPlanSentinel   = "PLAN_WEBHOOK_VISIBLE_HEADER_SENTINEL_d802e5"
	webhookSensitiveHeaderPlanSentinel = "PLAN_WEBHOOK_SENSITIVE_HEADER_SENTINEL_39baf8"
)

func TestAccSecretCapableValuesFollowTerraformPlanSensitivity(t *testing.T) {
	t.Parallel()

	runtime := newTerraformTestRuntime(t)
	runtime.writeConfig(t, fmt.Sprintf(`
variable "webhook_password" {
  type    = string
  default = %q
}

variable "extension_sensitive_parameter" {
  type      = string
  sensitive = true
  default   = %q
}

variable "webhook_sensitive_header" {
  type      = string
  sensitive = true
  default   = %q
}

resource "contentful_extension" "visible" {
  space_id       = "plan-space"
  environment_id = "plan-environment"
  extension_id   = "plan-extension-visible"

  extension = {
    name        = "Plan Extension Visible"
    src         = "https://example.invalid/extension.html"
    field_types = []
  }

  parameters = jsonencode({
    api_key = %q
  })
}

resource "contentful_extension" "sensitive" {
  space_id       = "plan-space"
  environment_id = "plan-environment"
  extension_id   = "plan-extension-sensitive"

  extension = {
    name        = "Plan Extension Sensitive"
    src         = "https://example.invalid/extension.html"
    field_types = []
  }

  parameters = jsonencode({
    api_key = var.extension_sensitive_parameter
  })
}

resource "contentful_webhook" "plan" {
  space_id            = "plan-space"
  name                = "Plan Webhook"
  url                 = "https://example.invalid/webhook"
  topics              = ["Entry.publish"]
  http_basic_username = "plan-user"
  http_basic_password = var.webhook_password

  headers = {
    Authorization = {
      value  = %q
      secret = true
    }
    SensitiveAuthorization = {
      value  = var.webhook_sensitive_header
      secret = true
    }
  }
}
`, webhookPasswordPlanSentinel, extensionSensitivePlanSentinel, webhookSensitiveHeaderPlanSentinel, extensionVisiblePlanSentinel, webhookVisibleHeaderPlanSentinel))

	output, err := runtime.run(t.Context(), "plan", "-input=false", "-no-color", "-lock=false")
	require.NoError(t, err, output)

	assert.Contains(t, output, extensionVisiblePlanSentinel)
	assert.Contains(t, output, webhookVisibleHeaderPlanSentinel)

	for _, sentinel := range []string{
		extensionSensitivePlanSentinel,
		webhookPasswordPlanSentinel,
		webhookSensitiveHeaderPlanSentinel,
	} {
		assert.NotContains(t, output, sentinel)
	}

	assert.Regexp(t, `(?m)^\s+\+ parameters\s+= \(sensitive value\)$`, output)
	assert.Regexp(t, `(?m)^\s+\+ http_basic_password\s+= \(sensitive value\)$`, output)
	assert.Regexp(t, fmt.Sprintf(`(?ms)^\s+\+ "Authorization"\s+= \{\s+\+ secret\s+= true\s+\+ value\s+= %q\s+\+ value_wo\s+= \(sensitive, write-only attribute\)\s+\},$`, webhookVisibleHeaderPlanSentinel), output)
	assert.Regexp(t, `(?ms)^\s+\+ "SensitiveAuthorization"\s+= \{\s+\+ secret\s+= true\s+\+ value\s+= \(sensitive value\)\s+\+ value_wo\s+= \(sensitive, write-only attribute\)\s+\},$`, output)
}

func TestAccExtensionResourceLifecycleLogsExcludeParameters(t *testing.T) {
	t.Parallel()

	const (
		createSentinel = "LOG_EXTENSION_CREATE_API_KEY_SENTINEL_2f601a"
		updateSentinel = "LOG_EXTENSION_UPDATE_API_KEY_SENTINEL_644be9"
	)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("log-space", "log-environment")

	testServer := httptest.NewServer(server)
	t.Cleanup(testServer.Close)

	runtime := newTerraformTestRuntime(t)
	runtime.providerURL = testServer.URL
	runtime.logPath = filepath.Join(runtime.workingDirectory, "provider.log")

	runtime.writeConfig(t, extensionLoggingTestConfig(createSentinel, "Created"))
	output, err := runtime.run(t.Context(), "apply", "-auto-approve", "-input=false", "-no-color")
	require.NoError(t, err, output)

	runtime.writeConfig(t, extensionLoggingTestConfig(updateSentinel, "Updated"))
	output, err = runtime.run(t.Context(), "apply", "-auto-approve", "-input=false", "-no-color")
	require.NoError(t, err, output)

	logOutput, err := os.ReadFile(runtime.logPath)
	require.NoError(t, err)

	logs := string(logOutput)

	assert.Contains(t, logs, "extension.create")
	assert.Contains(t, logs, "extension.read")
	assert.Contains(t, logs, "extension.update")

	for _, sentinel := range []string{createSentinel, updateSentinel} {
		assert.NotContains(t, logs, sentinel)
	}
}

func TestAccWebhookResourceLifecycleLogsAndOutputExcludeBasicPassword(t *testing.T) {
	t.Parallel()

	sentinels := []string{
		"LOG_WEBHOOK_BASIC_PASSWORD_CREATE_SENTINEL_6c5fd1",
		"LOG_WEBHOOK_BASIC_PASSWORD_UPDATE_SENTINEL_b86312",
	}

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("log-space", "master")

	testServer := httptest.NewServer(server)
	t.Cleanup(testServer.Close)

	runtime := newTerraformTestRuntime(t)
	runtime.providerURL = testServer.URL
	runtime.logPath = filepath.Join(runtime.workingDirectory, "provider.log")

	for index, sentinel := range sentinels {
		runtime.writeConfig(t, webhookLoggingTestConfig(sentinel, fmt.Sprintf("Webhook %d", index)))
		output, applyErr := runtime.run(t.Context(), "apply", "-auto-approve", "-input=false", "-no-color")
		require.NoError(t, applyErr, output)
		assert.NotContains(t, output, sentinel)
	}

	logOutput, err := os.ReadFile(runtime.logPath)
	require.NoError(t, err)

	logs := string(logOutput)
	assert.Contains(t, logs, "webhook.create")
	assert.Contains(t, logs, "webhook.read")
	assert.Contains(t, logs, "webhook.update")

	for _, sentinel := range sentinels {
		assert.NotContains(t, logs, sentinel)
	}
}

func extensionLoggingTestConfig(sentinel, name string) string {
	return fmt.Sprintf(`
resource "contentful_extension" "logs" {
  space_id       = "log-space"
  environment_id = "log-environment"
  extension_id   = "log-extension"

  extension = {
    name        = %q
    src         = "https://example.invalid/extension.html"
    field_types = []
  }

  parameters = jsonencode({
    api_key = %q
  })
}
`, name, sentinel)
}

func webhookLoggingTestConfig(sentinel, name string) string {
	return fmt.Sprintf(`
resource "contentful_webhook" "logs" {
  space_id            = "log-space"
  name                = %q
  url                 = "https://example.invalid/webhook"
  topics              = ["Entry.publish"]
  http_basic_username = "user"
  http_basic_password = %q
}
`, name, sentinel)
}

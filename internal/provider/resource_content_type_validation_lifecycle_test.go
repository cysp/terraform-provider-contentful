package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/go-faster/jx"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/stretchr/testify/require"
)

func TestAccContentTypeResourceValidationRecovery(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.SetContentType("space", "master", "type", cm.ContentTypeRequestData{
		Name: "Type", Description: cm.NewOptNilString(""), DisplayField: "field",
		Fields: []cm.ContentTypeRequestDataFieldsItem{{ID: "field", Name: "Field", Type: "Symbol", Localized: cm.NewOptBool(false), Required: cm.NewOptBool(false), Disabled: cm.NewOptBool(false), Omitted: cm.NewOptBool(false), DefaultValue: []byte("[]")}},
	})

	var writes, deletes atomic.Int64

	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut, http.MethodPost:
			writes.Add(1)
		case http.MethodDelete:
			deletes.Add(1)
		}

		server.ServeHTTP(w, r)
	}))
	t.Cleanup(httpServer.Close)
	runtime := newTerraformTestRuntime(t)
	runtime.providerURL = httpServer.URL
	config := func(description, value string) string {
		return fmt.Sprintf(`
 resource "contentful_content_type" "test" {
 space_id = "space"
 environment_id = "master"
 content_type_id = "type"
 name = "Type"
 description = %q
 display_field = "field"
 fields = [{ id = "field", name = "Field", type = "Symbol", localized = false, required = false, default_value = %q }]
 lifecycle { ignore_changes = [fields] }
 }
 `, description, value)
	}
	runtime.writeConfig(t, config("", "[]"))
	output, err := runtime.run(t.Context(), "apply", "-auto-approve", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "Invalid Content Type JSON object")
	require.Zero(t, writes.Load())
	runtime.writeConfig(t, config("", "{}"))
	output, err = runtime.run(t.Context(), "import", "-input=false", "-no-color", "contentful_content_type.test", "space/master/type")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color", "-detailed-exitcode")
	require.NoError(t, err, output)
	runtime.writeConfig(t, config("Changed", "{}"))
	output, err = runtime.run(t.Context(), "apply", "-auto-approve", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "Invalid Content Type JSON object")
	require.Zero(t, writes.Load())
	runtime.writeConfig(t, config("", "[]"))
	output, err = runtime.run(t.Context(), "destroy", "-auto-approve", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "Invalid Content Type JSON object")
	require.Zero(t, deletes.Load())
	runtime.writeConfig(t, config("", "{}"))
	output, err = runtime.run(t.Context(), "destroy", "-auto-approve", "-input=false", "-no-color")
	require.NoError(t, err, output)
	require.Zero(t, writes.Load())
	require.Positive(t, deletes.Load())
}

func TestAccContentTypeResourceFieldValidationPlan(t *testing.T) {
	t.Parallel()

	runtime := newTerraformTestRuntime(t)
	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "master")
	handler := &contentTypeActivationTestHandler{delegate: server}
	httpServer := httptest.NewServer(handler)
	t.Cleanup(httpServer.Close)
	runtime.providerURL = httpServer.URL

	config := func(rule string) string {
		return fmt.Sprintf(`
resource "terraform_data" "later" { input = "Entry" }

resource "contentful_content_type" "test" {
  space_id = "space"
  environment_id = "master"
  content_type_id = "type"
  name = "Type"
  description = ""
  display_field = "title"
  fields = [
    { id = "title", name = "Title", type = "Symbol", localized = false, required = false },
    {
      id = "links", name = "Links", type = "Array", localized = false, required = false
      items = {
        type = "Link", link_type = terraform_data.later.output
        validations = [%s, jsonencode({ linkContentType = terraform_data.later.output })]
      }
    },
    {
      id = "body", name = "Body", type = "RichText", localized = false, required = false
      validations = [jsonencode({ nodes = { "entry-hyperlink" = [
        { size = { max = 2 }, message = { id = 9007199254740993, value = null } }
      ] } })]
    }
  ]
}
`, rule)
	}
	runtime.writeConfig(t, config(`jsonencode({ linkContentTyp = ["author"] })`))
	output, err := runtime.run(t.Context(), "plan", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "linkContentTyp")
	require.Contains(t, output, "unsupported")
	output, err = runtime.run(t.Context(), "validate", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "unsupported")
	runtime.writeConfig(t, config(`jsonencode({ linkContentType = [null], future = true })`))
	output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "linkContentType[0] requires string, got null")
	output, err = runtime.run(t.Context(), "validate", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "linkContentType")

	// Terraform can validate this expression before it knows the referenced
	// input. Planning resolves the rule to an array containing a boolean.
	runtime.writeConfig(t, config(`jsonencode({ linkContentType = [terraform_data.later.input == "Entry"] })`))
	output, err = runtime.run(t.Context(), "validate", "-no-color")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "linkContentType[0] requires string, got boolean")

	runtime.writeConfig(t, config(`jsonencode({ linkContentType = "author", message = null })`))
	output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color")
	require.NoError(t, err, output)

	runtime.writeConfig(t, config(`jsonencode({ linkContentType = "author", message = null })`))
	output, err = runtime.run(t.Context(), "apply", "-input=false", "-auto-approve", "-no-color")
	require.NoError(t, err, output)

	var draft struct {
		Fields []struct {
			Validations []json.RawMessage `json:"validations"`
			Items       struct {
				Validations []json.RawMessage `json:"validations"`
			} `json:"items"`
		} `json:"fields"`
	}
	require.NoError(t, json.Unmarshal(handler.lastPutBody(), &draft))
	require.Len(t, draft.Fields, 3)
	require.Equal(t, []json.RawMessage{
		json.RawMessage(`{"linkContentType":"author","message":null}`),
		json.RawMessage(`{"linkContentType":"Entry"}`),
	}, draft.Fields[1].Items.Validations)
	require.Equal(t, []json.RawMessage{
		json.RawMessage(`{"nodes":{"entry-hyperlink":[{"message":{"id":9007199254740993,"value":null},"size":{"max":2}}]}}`),
	}, draft.Fields[2].Validations)

	runtime.writeConfig(t, config(`jsonencode({ linkContentType = [terraform_data.later.output == "Entry"] })`))
	output, err = runtime.run(t.Context(), "plan", "-replace=contentful_content_type.test", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "linkContentType[0] requires string, got boolean")
}

func TestAccContentTypeResourceImportedFieldValidation(t *testing.T) {
	t.Parallel()

	runtime := newTerraformTestRuntime(t)
	server := newTestCMAServer(t)

	const storedRule = `{"serverOnly":{"id":9007199254740993,"value":null}}`
	server.SetContentType("space", "master", "type", cm.ContentTypeRequestData{
		Name: "Type", Description: cm.NewOptNilString(""), DisplayField: "title",
		Fields: []cm.ContentTypeRequestDataFieldsItem{{
			ID: "title", Name: "Title", Type: "Symbol",
			Localized: cm.NewOptBool(false), Required: cm.NewOptBool(false), Disabled: cm.NewOptBool(false), Omitted: cm.NewOptBool(false),
			Validations: []jx.Raw{jx.Raw(storedRule)},
		}},
	})

	var writes atomic.Int64

	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut || r.Method == http.MethodPost {
			writes.Add(1)
		}

		server.ServeHTTP(w, r)
	}))
	t.Cleanup(httpServer.Close)
	runtime.providerURL = httpServer.URL
	config := func(description, extra string) string {
		return fmt.Sprintf(`
resource "contentful_content_type" "test" {
  space_id = "space"
  environment_id = "master"
  content_type_id = "type"
  name = "Type"
  description = %q
  display_field = "title"
  fields = [{id = "title", name = "Title", type = "Symbol", localized = false, required = false}]
  lifecycle { ignore_changes = [fields] }
  %s
}
`, description, extra)
	}
	runtime.writeConfig(t, config("", ""))
	output, err := runtime.run(t.Context(), "import", "-input=false", "-no-color", "contentful_content_type.test", "space/master/type")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "show", "-json")
	require.NoError(t, err, output)

	var state tfjson.State
	require.NoError(t, json.Unmarshal([]byte(output), &state))
	require.Len(t, state.Values.RootModule.Resources, 1)
	fields, ok := state.Values.RootModule.Resources[0].AttributeValues["fields"].([]any)
	require.True(t, ok)
	require.Len(t, fields, 1)
	imported, ok := fields[0].(map[string]any)
	require.True(t, ok)
	require.Equal(t, []any{storedRule}, imported["validations"])

	output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color", "-detailed-exitcode")
	require.NoError(t, err, output)
	// For replacement Core plans a new draft from configuration. The
	// malformed ignored field belongs to the old object.
	output, err = runtime.run(t.Context(), "plan", "-replace=contentful_content_type.test", "-out=replacement", "-input=false", "-no-color")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "show", "-json", "replacement")
	require.NoError(t, err, output)

	var replacement tfjson.Plan
	require.NoError(t, json.Unmarshal([]byte(output), &replacement))
	require.Len(t, replacement.ResourceChanges, 1)
	change := replacement.ResourceChanges[0].Change
	require.True(t, change.Actions.Replace())
	after := testJSON(change.After)
	require.NotContains(t, after, "serverOnly")
	runtime.writeConfig(t, config("", `timeouts = { update = "2m" }`))
	output, err = runtime.run(t.Context(), "apply", "-input=false", "-auto-approve", "-no-color")
	require.NoError(t, err, output)

	runtime.writeConfig(t, config("Changed", ""))
	output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "serverOnly")
	require.Contains(t, output, "unsupported")
	require.Zero(t, writes.Load())

	runtime.writeConfig(t, config("", ""))
	output, err = runtime.run(t.Context(), "destroy", "-input=false", "-auto-approve", "-no-color")
	require.NoError(t, err, output)
	require.Zero(t, writes.Load())
}

func TestAccContentTypeResourceFieldValidationResolvedAtApply(t *testing.T) {
	t.Parallel()

	runtime := newTerraformTestRuntime(t)

	var writes atomic.Int64

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writes.Add(1)
		}

		w.WriteHeader(http.StatusBadRequest)
	}))
	t.Cleanup(server.Close)
	runtime.providerURL = server.URL
	runtime.writeConfig(t, `
resource "terraform_data" "selector" { input = "sizee" }
resource "contentful_content_type" "test" {
  space_id = "space"
  environment_id = "master"
  content_type_id = "type"
  name = "Type"
  description = ""
  display_field = "title"
  fields = [{
    id = "title", name = "Title", type = "Symbol", localized = false, required = false
    validations = [jsonencode({(terraform_data.selector.output) = {min = 2}})]
  }]
}
`)
	output, err := runtime.run(t.Context(), "plan", "-input=false", "-no-color", "-out=plan")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "apply", "-input=false", "-no-color", "plan")
	require.Error(t, err, output)
	require.Contains(t, output, "sizee is an unsupported member")
	require.Zero(t, writes.Load())
}

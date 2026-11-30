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
        validations = [%s, { link_content_type_scalar = terraform_data.later.output }]
      }
    },
    {
      id = "body", name = "Body", type = "RichText", localized = false, required = false
      validations = [{ nodes = { entry_hyperlink = [
        { size = { max = 2 }, message_json = jsonencode({ id = 9007199254740993, value = null }) }
      ] } }]
    }
  ]
}
`, rule)
	}
	runtime.writeConfig(t, config(`{ link_content_type = [null] }`))
	output, err := runtime.run(t.Context(), "validate", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "linkContentType")
	// The alternate scalar can still resolve to null. Keep the known list
	// available for validation until both alternatives resolve.
	runtime.writeConfig(t, config(`{link_content_type = ["author"], link_content_type_scalar = terraform_data.later.output}`))
	output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color")
	require.NoError(t, err, output)
	runtime.writeConfig(t, config(`{link_content_type_scalar = "author", misspelled_sibling = true}`))
	output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color")
	require.NoError(t, err, output)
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
		json.RawMessage(`{"linkContentType":"author"}`),
		json.RawMessage(`{"linkContentType":"Entry"}`),
	}, draft.Fields[1].Items.Validations)
	require.Equal(t, []json.RawMessage{
		json.RawMessage(`{"nodes":{"entry-hyperlink":[{"message":{"id":9007199254740993,"value":null},"size":{"max":2}}]}}`),
	}, draft.Fields[2].Validations)

	output, err = runtime.run(t.Context(), "plan", "-detailed-exitcode", "-input=false", "-no-color")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "state", "rm", "contentful_content_type.test")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "import", "-input=false", "-no-color", "contentful_content_type.test", "space/master/type")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "plan", "-detailed-exitcode", "-input=false", "-no-color")
	require.NoError(t, err, output)
}

func TestAccContentTypeResourceImportedFieldValidation(t *testing.T) {
	t.Parallel()

	runtime := newTerraformTestRuntime(t)
	server := newTestCMAServer(t)

	const storedRule = `{"serverOnly":{"id":9007199254740993,"value":null}}`

	remote := cm.ContentTypeRequestData{
		Name: "Type", Description: cm.NewOptNilString(""), DisplayField: "title",
		Fields: []cm.ContentTypeRequestDataFieldsItem{{
			ID: "title", Name: "Title", Type: "Symbol",
			Localized: cm.NewOptBool(false), Required: cm.NewOptBool(false), Disabled: cm.NewOptBool(false), Omitted: cm.NewOptBool(false),
			Validations: []jx.Raw{jx.Raw(storedRule)},
		}},
	}
	server.SetContentType("space", "master", "type", remote)

	var writes atomic.Int64

	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut || r.Method == http.MethodPost {
			writes.Add(1)
		}

		server.ServeHTTP(w, r)
	}))
	t.Cleanup(httpServer.Close)
	runtime.providerURL = httpServer.URL
	config := func(description, options string) string {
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
`, description, options)
	}
	runtime.writeConfig(t, config("", ""))
	output, err := runtime.run(t.Context(), "import", "-input=false", "-no-color", "contentful_content_type.test", "space/master/type")
	require.Error(t, err, output)
	require.Contains(t, output, "serverOnly")
	require.Zero(t, writes.Load())

	// This shape can be read exactly even though range cannot be written on a Symbol.
	remote.Fields[0].Validations = []jx.Raw{jx.Raw(`{"range":{"min":1},"message":"Only numbers"}`)}
	server.SetContentType("space", "master", "type", remote)

	output, err = runtime.run(t.Context(), "import", "-input=false", "-no-color", "contentful_content_type.test", "space/master/type")
	require.NoError(t, err, output)

	output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color", "-detailed-exitcode")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "plan", "-replace=contentful_content_type.test", "-out=replacement", "-input=false", "-no-color")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "show", "-json", "replacement")
	require.NoError(t, err, output)

	var replacement tfjson.Plan
	require.NoError(t, json.Unmarshal([]byte(output), &replacement))
	require.Len(t, replacement.ResourceChanges, 1)
	change := replacement.ResourceChanges[0].Change
	require.True(t, change.Actions.Replace())
	require.Contains(t, testJSON(change.Before), "Only numbers")
	require.NotContains(t, testJSON(change.After), "Only numbers")
	runtime.writeConfig(t, config("", `timeouts = { update = "2m" }`))
	output, err = runtime.run(t.Context(), "apply", "-input=false", "-auto-approve", "-no-color")
	require.NoError(t, err, output)
	runtime.writeConfig(t, config("Unrelated edit", ""))
	output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "range requires a field of type Integer or Number")
	require.Zero(t, writes.Load())

	remote.Fields[0].Validations = []jx.Raw{jx.Raw(storedRule)}
	server.SetContentType("space", "master", "type", remote)
	runtime.writeConfig(t, config("Unrelated edit", ""))
	output, err = runtime.run(t.Context(), "apply", "-auto-approve", "-input=false", "-no-color")
	require.Error(t, err, output)
	require.Contains(t, output, "serverOnly")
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
resource "terraform_data" "selector" { input = -2 }
resource "contentful_content_type" "test" {
  space_id = "space"
  environment_id = "master"
  content_type_id = "type"
  name = "Type"
  description = ""
  display_field = "title"
  fields = [{
    id = "title", name = "Title", type = "Symbol", localized = false, required = false
    validations = [{size={min=terraform_data.selector.output}}]
  }]
}
`)
	output, err := runtime.run(t.Context(), "plan", "-input=false", "-no-color", "-out=plan")
	require.NoError(t, err, output)
	output, err = runtime.run(t.Context(), "apply", "-input=false", "-no-color", "plan")
	require.Error(t, err, output)
	require.Contains(t, output, "nonnegative whole number")
	require.Zero(t, writes.Load())
}

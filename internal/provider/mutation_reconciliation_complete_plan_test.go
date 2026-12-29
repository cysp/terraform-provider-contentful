package provider_test

import (
	"net/http"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompleteMutationPlanFixturesEncodeAsFullyKnownFrameworkValues(t *testing.T) {
	t.Parallel()

	for _, fixture := range []struct {
		name   string
		plan   any
		schema schema.Schema
	}{
		{name: "role", plan: completeRoleMutationPlan(), schema: RoleResourceSchema(t.Context())},
		{name: "editor interface", plan: completeEditorInterfaceMutationPlan(), schema: EditorInterfaceResourceSchema(t.Context())},
		{name: "webhook", plan: completeWebhookMutationPlan(), schema: WebhookResourceSchema(t.Context())},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			t.Parallel()

			plan := tfsdk.Plan{Schema: fixture.schema}
			planDiags := plan.Set(t.Context(), fixture.plan)
			require.False(t, planDiags.HasError(), "%v", planDiags)
			assert.False(t, plan.Raw.IsNull())
			assert.True(t, plan.Raw.IsFullyKnown())
		})
	}
}

func TestAccCompleteMutationConfigurationsPlan(t *testing.T) {
	t.Parallel()

	for name, config := range map[string]string{
		"role":             completeRoleMutationConfig,
		"editor interface": completeEditorInterfaceMutationConfig,
		"webhook":          completeWebhookMutationConfig,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			testAccMockedResource(t, http.NotFoundHandler(), resource.TestCase{Steps: []resource.TestStep{{
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			}}})
		})
	}
}

const completeRoleMutationConfig = `
resource "contentful_role" "test" {
  space_id    = "space"
  name        = "Planned role"
  description = "Planned description"

  permissions = {
    Entry = ["read", "create"]
  }

  policies = [{
    actions    = ["read", "create"]
    constraint = jsonencode({ a = 1, b = 2 })
    effect     = "allow"
  }]

  timeouts = {
    create = "1m"
    read   = "1m"
    update = "1m"
    delete = "1m"
  }
}
`

const completeEditorInterfaceMutationConfig = `
resource "contentful_editor_interface" "test" {
  space_id        = "space"
  environment_id  = "master"
  content_type_id = "article"

  editor_layout = [{
    group = {
      group_id = "main"
      name     = "Main"
      items = [{
        group = {
          group_id = "nested"
          name     = "Nested"
          items    = [{ field = { field_id = "title" } }]
        }
      }]
    }
  }]

  controls = [{
    field_id         = "title"
    widget_namespace = "builtin"
    widget_id        = "singleLine"
    settings         = jsonencode({ help = "text" })
  }]

  group_controls = [{
    group_id         = "main"
    widget_namespace = "builtin"
    widget_id        = "topLevelTab"
    settings         = jsonencode({ collapsed = false, help = "text" })
  }]

  sidebar = [{
    widget_namespace = "sidebar-builtin"
    widget_id        = "publication-widget"
    settings         = jsonencode({ collapsed = false, help = "text" })
    disabled         = false
  }]

  timeouts = {
    create = "1m"
    read   = "1m"
    update = "1m"
  }
}
`

const completeWebhookMutationConfig = `
resource "contentful_webhook" "test" {
  space_id = "space"
  active   = true
  name     = "Planned webhook"
  url      = "https://example.com/planned"
  topics   = ["Entry.create", "Entry.save"]

  filters = [{
    not = {
      equals = {
        doc   = "sys.type"
        value = "Entry"
      }
    }
  }]

  http_basic_username = "username"
  http_basic_password = "password"

  headers = {
    X-Test = {
      value  = "header-value"
      secret = false
    }
  }

  transformation = {
    method                 = "POST"
    content_type           = "application/json"
    include_content_length = true
    body                   = jsonencode({ a = 1, b = 2 })
  }

  timeouts = {
    create = "1m"
    read   = "1m"
    update = "1m"
    delete = "1m"
  }
}
`

func completeRoleMutationPlan() RoleModel {
	return RoleModel{
		IDIdentityModel: NewIDIdentityModelFromMultipartID("space", "role"),
		SpaceID:         types.StringValue("space"),
		RoleID:          types.StringValue("role"),
		Name:            types.StringValue("Planned role"),
		Description:     types.StringValue("Planned description"),
		Permissions: map[string][]types.String{
			"Entry": {types.StringValue("read"), types.StringValue("create")},
		},
		Policies: []*RolePolicyValue{
			rolePolicyValue("allow", []string{"read", "create"}, jsontypes.NewNormalizedValue(`{"b":2,"a":1}`)),
		},
		Timeouts: TimeoutsNull(),
	}
}

func completeRoleMutationResponse() cm.Role {
	return cm.Role{
		Sys:         cm.NewRoleSys("space", "role"),
		Name:        "Planned role",
		Description: cm.NewOptNilString("Planned description"),
		Permissions: cm.RolePermissions{
			"Entry": cm.NewStringArrayRolePermissionsItem([]string{"create", "read"}),
		},
		Policies: []cm.RolePoliciesItem{
			rolePolicyResponse("allow", []string{"create", "read"}, `{"a":1,"b":2}`),
		},
	}
}

func completeEditorInterfaceMutationPlan() EditorInterfaceModel {
	return EditorInterfaceModel{
		IDIdentityModel: NewIDIdentityModelFromMultipartID("space", "master", "article"),
		SpaceID:         types.StringValue("space"),
		EnvironmentID:   types.StringValue("master"),
		ContentTypeID:   types.StringValue("article"),
		EditorLayout: NewTypedList([]TypedObject[EditorInterfaceEditorLayoutItemValue]{
			editorLayoutPlanGroup("main", "Main", NewTypedList([]TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]{})),
		}),
		Controls: NewTypedList([]TypedObject[EditorInterfaceControlValue]{
			NewTypedObject(EditorInterfaceControlValue{
				FieldID:         types.StringValue("title"),
				WidgetNamespace: types.StringValue("builtin"),
				WidgetID:        types.StringValue("singleLine"),
				Settings:        jsontypes.NewNormalizedValue(`{"b":2,"a":1}`),
			}),
		}),
		GroupControls: NewTypedList([]TypedObject[EditorInterfaceGroupControlValue]{
			NewTypedObject(EditorInterfaceGroupControlValue{
				GroupID:         types.StringValue("main"),
				WidgetNamespace: types.StringValue("builtin"),
				WidgetID:        types.StringValue("topLevelTab"),
				Settings:        jsontypes.NewNormalizedValue(`{"help":"text","collapsed":false}`),
			}),
		}),
		Sidebar: NewTypedList([]TypedObject[EditorInterfaceWidgetValue]{
			NewTypedObject(EditorInterfaceWidgetValue{
				WidgetNamespace: types.StringValue("sidebar-builtin"),
				WidgetID:        types.StringValue("publication-widget"),
				Settings:        jsontypes.NewNormalizedValue(`{"help":"text","collapsed":false}`),
				Disabled:        types.BoolValue(false),
			}),
		}),
		Timeouts: updateOnlyTimeoutsNull(),
	}
}

func completeEditorInterfaceMutationResponse() cm.EditorInterface {
	return cm.EditorInterface{
		Sys: cm.NewEditorInterfaceSys("space", "master", "article", "default"),
		EditorLayout: cm.NewOptNilEditorInterfaceEditorLayoutItemArray([]cm.EditorInterfaceEditorLayoutItem{
			editorLayoutResponseGroup("main", "Main"),
		}),
		Controls: cm.NewOptNilEditorInterfaceControlsItemArray([]cm.EditorInterfaceControlsItem{{
			FieldId:         "title",
			WidgetNamespace: cm.NewOptString("builtin"),
			WidgetId:        cm.NewOptString("singleLine"),
			Settings:        []byte(`{"a":1,"b":2}`),
		}}),
		GroupControls: cm.NewOptNilEditorInterfaceGroupControlsItemArray([]cm.EditorInterfaceGroupControlsItem{{
			GroupId:         "main",
			WidgetNamespace: cm.NewOptString("builtin"),
			WidgetId:        cm.NewOptString("topLevelTab"),
			Settings:        []byte(`{"collapsed":false,"help":"text"}`),
		}}),
		Sidebar: cm.NewOptNilEditorInterfaceWidgetArray([]cm.EditorInterfaceWidget{{
			WidgetNamespace: "sidebar-builtin",
			WidgetId:        "publication-widget",
			Settings:        []byte(`{"collapsed":false,"help":"text"}`),
			Disabled:        cm.NewOptBool(false),
		}}),
	}
}

func completeWebhookMutationPlan() WebhookModel {
	header := NewTypedObject(WebhookHeaderValue{Value: types.StringValue("header-value"), Secret: types.BoolValue(false)})
	transformation := NewTypedObject(WebhookTransformationValue{
		Method:               types.StringValue("POST"),
		ContentType:          types.StringValue("application/json"),
		IncludeContentLength: types.BoolValue(true),
		Body:                 jsontypes.NewNormalizedValue(`{"b":2,"a":1}`),
	})
	filters := NewTypedList([]TypedObject[WebhookFilterValue]{
		webhookEqualsFilter(types.StringValue("sys.type"), types.StringValue("Entry")),
	})

	return WebhookModel{
		IDIdentityModel:   NewIDIdentityModelFromMultipartID("space", "webhook"),
		SpaceID:           types.StringValue("space"),
		WebhookID:         types.StringValue("webhook"),
		Name:              types.StringValue("Planned webhook"),
		URL:               types.StringValue("https://example.com/planned"),
		Topics:            NewTypedList([]types.String{types.StringValue("Entry.create"), types.StringValue("Entry.save")}),
		Filters:           filters,
		HTTPBasicPassword: types.StringValue("password"),
		HTTPBasicUsername: types.StringValue("username"),
		Headers:           NewTypedMap(map[string]TypedObject[WebhookHeaderValue]{"X-Test": header}),
		Transformation:    transformation,
		Active:            types.BoolValue(true),
		Timeouts:          TimeoutsNull(),
	}
}

func completeWebhookMutationResponse() cm.WebhookDefinition {
	return cm.WebhookDefinition{
		Sys:               cm.NewWebhookDefinitionSys("space", "webhook"),
		Name:              "Planned webhook",
		URL:               "https://example.com/planned",
		Topics:            []string{"Entry.create", "Entry.save"},
		Filters:           cm.NewOptNilWebhookDefinitionFilterArray([]cm.WebhookDefinitionFilter{cmWebhookEqualsFilter("Entry")}),
		HttpBasicUsername: cm.NewOptNilString("username"),
		Headers: cm.WebhookDefinitionHeaders{{
			Key:    "X-Test",
			Value:  cm.NewOptString("header-value"),
			Secret: cm.NewOptBool(false),
		}},
		Transformation: cm.NewOptNilWebhookDefinitionTransformation(cm.WebhookDefinitionTransformation{
			Method:               cm.NewOptString("POST"),
			ContentType:          cm.NewOptString("application/json"),
			IncludeContentLength: cm.NewOptBool(true),
			Body:                 []byte(`{"a":1,"b":2}`),
		}),
		Active: cm.NewOptBool(true),
	}
}

func cmWebhookEqualsFilter(value string) cm.WebhookDefinitionFilter {
	return cm.WebhookDefinitionFilter{
		Equals: cm.WebhookDefinitionFilterEquals{
			[]byte(testJSON(map[string]any{"doc": "sys.type"})),
			[]byte(testJSON(value)),
		},
	}
}

func TestCompleteRolePlanRejectsScalarContradictionWithoutPartialOverlay(t *testing.T) {
	t.Parallel()

	plan := completeRoleMutationPlan()
	response := completeRoleMutationResponse()
	response.Sys = cm.NewRoleSys("other-space", "other-role")
	response.Name = "Response role"

	state, responseDiags, consistencyDiags, _ := ReconcileRoleMutationResponse(t.Context(), response, plan, plan.RoleID)

	assert.Empty(t, responseDiags)
	require.True(t, consistencyDiags.HasError())
	assert.Equal(t, []string{"space_id", "role_id", "name"}, attributeDiagnosticPaths(t, consistencyDiags))
	assert.Equal(t, "space/role", state.ID.ValueString())
	assert.Equal(t, "Response role", state.Name.ValueString())
	assert.Equal(t, []types.String{types.StringValue("create"), types.StringValue("read")}, state.Permissions["Entry"])
}

func TestCompleteRolePlanRestoresCanonicalisedEquivalentResponse(t *testing.T) {
	t.Parallel()

	plan := completeRoleMutationPlan()
	state, responseDiags, consistencyDiags, _ := ReconcileRoleMutationResponse(t.Context(), completeRoleMutationResponse(), plan, plan.RoleID)

	assert.Empty(t, responseDiags)
	assert.Empty(t, consistencyDiags)
	assert.Equal(t, plan.Permissions, state.Permissions)
	assert.Equal(t, plan.Policies, state.Policies)
}

func TestCompleteRolePlanRejectsDescriptionChange(t *testing.T) {
	t.Parallel()

	plan := completeRoleMutationPlan()
	response := completeRoleMutationResponse()
	response.Description = cm.NewOptNilString("Response description")

	state, responseDiags, consistencyDiags, confirmed := ReconcileRoleMutationResponse(t.Context(), response, plan, plan.RoleID)
	require.Empty(t, responseDiags)
	requireReconciliationPaths(t, consistencyDiags, "description")
	assert.True(t, confirmed)
	assert.Equal(t, "Response description", state.Description.ValueString())
}

func TestPlannedIDContradictionPreservesEndpointIdentity(t *testing.T) {
	t.Parallel()

	t.Run("role", func(t *testing.T) {
		t.Parallel()

		plan := completeRoleMutationPlan()
		plan.ID = types.StringValue("different/legacy/id")

		state, responseDiags, consistencyDiags, confirmed := ReconcileRoleMutationResponse(t.Context(), completeRoleMutationResponse(), plan, plan.RoleID)
		require.Empty(t, responseDiags)
		requireReconciliationPaths(t, consistencyDiags, "id")
		assert.True(t, confirmed)
		assert.Equal(t, "space/role", state.ID.ValueString())
	})

	t.Run("editor interface", func(t *testing.T) {
		t.Parallel()

		plan := completeEditorInterfaceMutationPlan()
		plan.ID = types.StringValue("different/legacy/id")

		state, responseDiags, consistencyDiags, confirmed := ReconcileEditorInterfaceMutationResponse(t.Context(), completeEditorInterfaceMutationResponse(), plan)
		require.Empty(t, responseDiags)
		requireReconciliationPaths(t, consistencyDiags, "id")
		assert.True(t, confirmed)
		assert.Equal(t, "space/master/article", state.ID.ValueString())
	})

	t.Run("webhook", func(t *testing.T) {
		t.Parallel()

		plan := completeWebhookMutationPlan()
		plan.ID = types.StringValue("different/legacy/id")

		state, responseDiags, consistencyDiags, confirmed := ReconcileWebhookMutationResponse(t.Context(), completeWebhookMutationResponse(), plan, plan.WebhookID)
		require.Empty(t, responseDiags)
		requireReconciliationPaths(t, consistencyDiags, "id")
		assert.True(t, confirmed)
		assert.Equal(t, "space/webhook", state.ID.ValueString())
		assert.Equal(t, types.Int64Value(0), state.Version)
	})
}

func TestCompleteEditorInterfacePlanRejectsNestedContradictionAndResponseRetarget(t *testing.T) {
	t.Parallel()

	plan := completeEditorInterfaceMutationPlan()
	response := completeEditorInterfaceMutationResponse()
	response.Sys = cm.NewEditorInterfaceSys("other-space", "master", "article", "default")
	response.Controls.Value[0].WidgetId = cm.NewOptString("response-widget")
	response.Sidebar.Value[0].Disabled = cm.NewOptBool(true)

	state, responseDiags, consistencyDiags, _ := ReconcileEditorInterfaceMutationResponse(t.Context(), response, plan)

	assert.Empty(t, responseDiags)
	require.True(t, consistencyDiags.HasError())
	assert.Equal(t, []string{"space_id", "controls", "sidebar"}, attributeDiagnosticPaths(t, consistencyDiags))
	assert.Equal(t, "space", state.SpaceID.ValueString())
	assert.Equal(t, "space/master/article", state.ID.ValueString())
	assert.Equal(t, "response-widget", state.Controls.Elements()[0].Value().WidgetID.ValueString())
	assert.True(t, state.Sidebar.Elements()[0].Value().Disabled.ValueBool())
}

func TestCompleteEditorInterfacePlanRestoresCanonicalisedEquivalentResponse(t *testing.T) {
	t.Parallel()

	plan := completeEditorInterfaceMutationPlan()
	state, responseDiags, consistencyDiags, _ := ReconcileEditorInterfaceMutationResponse(t.Context(), completeEditorInterfaceMutationResponse(), plan)

	assert.Empty(t, responseDiags)
	assert.Empty(t, consistencyDiags)
	assert.True(t, state.EditorLayout.Equal(plan.EditorLayout))
	assert.True(t, state.Controls.Equal(plan.Controls))
	assert.True(t, state.GroupControls.Equal(plan.GroupControls))
	assert.True(t, state.Sidebar.Equal(plan.Sidebar))
}

func TestCompleteEditorInterfacePlanRejectsContentTypeRetarget(t *testing.T) {
	t.Parallel()

	response := completeEditorInterfaceMutationResponse()
	response.Sys = cm.NewEditorInterfaceSys("space", "master", "other-content-type", "default")

	state, responseDiags, consistencyDiags, confirmed := ReconcileEditorInterfaceMutationResponse(t.Context(), response, completeEditorInterfaceMutationPlan())
	require.Empty(t, responseDiags)
	requireReconciliationPaths(t, consistencyDiags, "content_type_id")
	assert.False(t, confirmed)
	assert.Equal(t, "article", state.ContentTypeID.ValueString())
}

func TestCompleteEditorInterfacePlanRejectsCollectionContradictions(t *testing.T) {
	t.Parallel()

	check := func(t *testing.T, plan EditorInterfaceModel, response cm.EditorInterface, wantPath string) EditorInterfaceModel {
		t.Helper()

		state, responseDiags, consistencyDiags, confirmed := ReconcileEditorInterfaceMutationResponse(t.Context(), response, plan)
		require.Empty(t, responseDiags)
		requireReconciliationPaths(t, consistencyDiags, wantPath)
		assert.True(t, confirmed)

		return state
	}

	t.Run("empty controls", func(t *testing.T) {
		t.Parallel()

		plan := completeEditorInterfaceMutationPlan()
		plan.Controls = NewTypedListNull[TypedObject[EditorInterfaceControlValue]]()
		response := completeEditorInterfaceMutationResponse()
		response.Controls.SetTo([]cm.EditorInterfaceControlsItem{})

		state := check(t, plan, response, "controls")
		assert.Equal(t, NewTypedList([]TypedObject[EditorInterfaceControlValue]{}), state.Controls)
	})

	t.Run("empty sidebar", func(t *testing.T) {
		t.Parallel()

		plan := completeEditorInterfaceMutationPlan()
		plan.Sidebar = NewTypedListNull[TypedObject[EditorInterfaceWidgetValue]]()
		response := completeEditorInterfaceMutationResponse()
		response.Sidebar.SetTo([]cm.EditorInterfaceWidget{})

		state := check(t, plan, response, "sidebar")
		assert.Equal(t, NewTypedList([]TypedObject[EditorInterfaceWidgetValue]{}), state.Sidebar)
	})

	t.Run("group control widget", func(t *testing.T) {
		t.Parallel()

		response := completeEditorInterfaceMutationResponse()
		response.GroupControls.Value[0].WidgetId = cm.NewOptString("response-widget")

		state := check(t, completeEditorInterfaceMutationPlan(), response, "group_controls")
		assert.Equal(t, "response-widget", state.GroupControls.Elements()[0].Value().WidgetID.ValueString())
	})

	const settings = `{"different":true}`

	t.Run("group control settings", func(t *testing.T) {
		t.Parallel()

		response := completeEditorInterfaceMutationResponse()
		response.GroupControls.Value[0].Settings = []byte(settings)

		state := check(t, completeEditorInterfaceMutationPlan(), response, "group_controls")
		assert.Equal(t, settings, state.GroupControls.Elements()[0].Value().Settings.ValueString())
	})

	t.Run("sidebar settings", func(t *testing.T) {
		t.Parallel()

		response := completeEditorInterfaceMutationResponse()
		response.Sidebar.Value[0].Settings = []byte(settings)

		state := check(t, completeEditorInterfaceMutationPlan(), response, "sidebar")
		assert.Equal(t, settings, state.Sidebar.Elements()[0].Value().Settings.ValueString())
	})
}

func TestCompleteWebhookPlanRejectsScalarContradictionWithoutPartialOverlay(t *testing.T) {
	t.Parallel()

	plan := completeWebhookMutationPlan()
	response := completeWebhookMutationResponse()
	response.Sys = cm.NewWebhookDefinitionSys("other-space", "other-webhook")
	response.URL = "https://example.com/response"
	response.Filters = cm.NewOptNilWebhookDefinitionFilterArray([]cm.WebhookDefinitionFilter{
		cmWebhookEqualsFilter("Asset"),
		cmWebhookEqualsFilter("Entry"),
	})
	plan.Filters = NewTypedList([]TypedObject[WebhookFilterValue]{
		webhookEqualsFilter(types.StringValue("sys.type"), types.StringValue("Entry")),
		webhookEqualsFilter(types.StringValue("sys.type"), types.StringValue("Asset")),
	})

	state, responseDiags, consistencyDiags, _ := ReconcileWebhookMutationResponse(t.Context(), response, plan, plan.WebhookID)

	assert.Empty(t, responseDiags)
	require.True(t, consistencyDiags.HasError())
	assert.Equal(t, []string{"space_id", "webhook_id", "url"}, attributeDiagnosticPaths(t, consistencyDiags))
	assert.Equal(t, "space/webhook", state.ID.ValueString())
	assert.Equal(t, "https://example.com/response", state.URL.ValueString())
	assert.Equal(t, "Asset", state.Filters.Elements()[0].Value().Equals.Value().Value.ValueString())
	assert.Equal(t, plan.HTTPBasicPassword, state.HTTPBasicPassword)
}

func TestCompleteWebhookPlanRestoresCanonicalisedEquivalentResponse(t *testing.T) {
	t.Parallel()

	plan := completeWebhookMutationPlan()
	response := completeWebhookMutationResponse()
	response.Sys.Version = 0
	state, responseDiags, consistencyDiags, _ := ReconcileWebhookMutationResponse(t.Context(), response, plan, plan.WebhookID)

	assert.Empty(t, responseDiags)
	assert.Empty(t, consistencyDiags)
	assert.Equal(t, types.Int64Value(0), state.Version)
	assert.True(t, state.Filters.Equal(plan.Filters))
	assert.True(t, state.Transformation.Equal(plan.Transformation))
	assert.Equal(t, plan.HTTPBasicPassword, state.HTTPBasicPassword)
}

func TestCompleteWebhookPlanRejectsIndependentAttributeContradictions(t *testing.T) {
	t.Parallel()

	check := func(t *testing.T, response cm.WebhookDefinition, paths ...string) WebhookModel {
		t.Helper()

		plan := completeWebhookMutationPlan()
		state, responseDiags, consistencyDiags, confirmed := ReconcileWebhookMutationResponse(t.Context(), response, plan, plan.WebhookID)
		require.Empty(t, responseDiags)
		requireReconciliationPaths(t, consistencyDiags, paths...)
		assert.True(t, confirmed)

		return state
	}

	t.Run("name", func(t *testing.T) {
		t.Parallel()

		response := completeWebhookMutationResponse()
		response.Name = "Response webhook"

		state := check(t, response, "name")
		assert.Equal(t, "Response webhook", state.Name.ValueString())
	})

	t.Run("Basic username", func(t *testing.T) {
		t.Parallel()

		response := completeWebhookMutationResponse()
		response.HttpBasicUsername = cm.NewOptNilString("response-username")

		state := check(t, response, "http_basic_password", "http_basic_username")
		assert.Equal(t, "response-username", state.HTTPBasicUsername.ValueString())
		assert.True(t, state.HTTPBasicPassword.IsNull())
	})

	t.Run("transformation method", func(t *testing.T) {
		t.Parallel()

		response := completeWebhookMutationResponse()
		response.Transformation.Value.Method = cm.NewOptString("PUT")

		state := check(t, response, "transformation")
		assert.Equal(t, "PUT", state.Transformation.Value().Method.ValueString())
	})
}

func TestWebhookOmittedHeadersRejectUnexpectedResponse(t *testing.T) {
	t.Parallel()

	plan := completeWebhookMutationPlan()
	plan.Headers = NewTypedMapNull[TypedObject[WebhookHeaderValue]]()
	response := completeWebhookMutationResponse()
	response.Headers = cm.WebhookDefinitionHeaders{{Key: "Response", Value: cm.NewOptString("response"), Secret: cm.NewOptBool(true)}}

	state, responseDiags, consistencyDiags, _ := ReconcileWebhookMutationResponse(t.Context(), response, plan, plan.WebhookID)

	assert.Empty(t, responseDiags)
	assert.Equal(t, []string{"headers"}, attributeDiagnosticPaths(t, consistencyDiags))
	assert.Contains(t, state.Headers.Elements(), "Response")
	assert.Equal(t, "response", state.Headers.Elements()["Response"].Value().Value.ValueString())
	assert.True(t, state.Headers.Elements()["Response"].Value().Secret.ValueBool())
}

func TestWebhookPlannedHeadersAndActiveConstrainMutationResponse(t *testing.T) {
	t.Parallel()

	plan := completeWebhookMutationPlan()
	response := completeWebhookMutationResponse()
	response.Active = cm.NewOptBool(false)
	response.Headers = cm.WebhookDefinitionHeaders{{Key: "Response", Value: cm.NewOptString("response"), Secret: cm.NewOptBool(true)}}

	state, responseDiags, consistencyDiags, _ := ReconcileWebhookMutationResponse(t.Context(), response, plan, plan.WebhookID)

	assert.Empty(t, responseDiags)
	require.True(t, consistencyDiags.HasError())
	assert.Equal(t, []string{"headers", "active"}, attributeDiagnosticPaths(t, consistencyDiags))
	assert.False(t, state.Active.ValueBool())
	assert.Contains(t, state.Headers.Elements(), "Response")
	assert.NotContains(t, state.Headers.Elements(), "X-Test")
}

//nolint:testpackage // Resource lifecycle methods are intentionally tested through their package-local implementations.
package provider

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateRequestConversionErrorsStopBeforeAPIRequest(t *testing.T) {
	t.Parallel()

	webhook := WebhookModel{
		SpaceID: types.StringValue("space"), Name: types.StringValue("Webhook"), URL: types.StringValue("https://example.com/webhook"),
		Active: types.BoolValue(true), Topics: NewTypedList([]types.String{types.StringValue("Entry.publish")}), Timeouts: TimeoutsNull(),
		Headers: NewTypedMap(map[string]TypedObject[WebhookHeaderValue]{
			"X-Token": NewTypedObject(WebhookHeaderValue{Secret: types.BoolValue(true), Value: types.StringNull()}),
		}),
	}

	for name, test := range map[string]mutationConversionCase{
		"webhook initial header value": {
			plan:         webhook,
			newResource:  NewWebhookResource,
			expectedPath: `headers["X-Token"].value`,
			omitSource:   true,
		},
		"app signing secret": {
			plan: AppSigningSecretModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringUnknown()},
				AppSigningSecretIdentityModel: AppSigningSecretIdentityModel{
					OrganizationID:  types.StringValue("organization"),
					AppDefinitionID: types.StringValue("app"),
				},
				Value:    types.StringUnknown(),
				Timeouts: TimeoutsNull(),
			},
			newResource:  NewAppSigningSecretResource,
			expectedPath: "value",
		},
		"delivery API key": {
			plan: DeliveryAPIKeyModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringUnknown()},
				DeliveryAPIKeyIdentityModel: DeliveryAPIKeyIdentityModel{
					SpaceID:  types.StringValue("space"),
					APIKeyID: types.StringUnknown(),
				},
				Name:            types.StringUnknown(),
				Description:     types.StringNull(),
				Environments:    NewTypedListUnknown[types.String](),
				AccessToken:     types.StringUnknown(),
				PreviewAPIKeyID: types.StringUnknown(),
				Timeouts:        TimeoutsNull(),
			},
			config: DeliveryAPIKeyModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringNull()},
				DeliveryAPIKeyIdentityModel: DeliveryAPIKeyIdentityModel{
					SpaceID:  types.StringValue("space"),
					APIKeyID: types.StringNull(),
				},
				Name:            types.StringValue("configured key"),
				Description:     types.StringNull(),
				Environments:    NewTypedListNull[types.String](),
				AccessToken:     types.StringNull(),
				PreviewAPIKeyID: types.StringNull(),
				Timeouts:        TimeoutsNull(),
			},
			newResource:  NewDeliveryAPIKeyResource,
			expectedPath: "name",
		},
		"personal access token": {
			plan: PersonalAccessTokenModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringUnknown()},
				Name:            types.StringUnknown(),
				ExpiresIn:       types.Int64Null(),
				ExpiresAt:       timetypes.NewRFC3339Unknown(),
				RevokedAt:       timetypes.NewRFC3339Unknown(),
				Scopes:          NewTypedList([]types.String{types.StringValue("content_management_read")}),
				Token:           types.StringUnknown(),
				Timeouts:        personalAccessTokenTimeoutsNull(),
			},
			newResource:  NewPersonalAccessTokenResource,
			expectedPath: "name",
		},
		"environment": {
			plan: EnvironmentModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringUnknown()},
				EnvironmentIdentityModel: EnvironmentIdentityModel{
					SpaceID:       types.StringValue("space"),
					EnvironmentID: types.StringValue("environment"),
				},
				Name:                types.StringValue("Environment"),
				Status:              types.StringUnknown(),
				SourceEnvironmentID: types.StringUnknown(),
				Timeouts:            TimeoutsNull(),
			},
			newResource:  NewEnvironmentResource,
			expectedPath: "source_environment_id",
		},
		"environment alias": {
			plan: EnvironmentAliasModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringUnknown()},
				EnvironmentAliasIdentityModel: EnvironmentAliasIdentityModel{
					SpaceID:            types.StringValue("space"),
					EnvironmentAliasID: types.StringValue("alias"),
				},
				TargetEnvironmentID: types.StringUnknown(),
				Timeouts:            TimeoutsNull(),
			},
			newResource:  NewEnvironmentAliasResource,
			expectedPath: "target_environment_id",
		},
		"entry": {
			plan: EntryModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringUnknown()},
				EntryIdentityModel: EntryIdentityModel{
					SpaceID:       types.StringValue("space"),
					EnvironmentID: types.StringValue("environment"),
					EntryID:       types.StringUnknown(),
				},
				ContentTypeID: types.StringValue("content-type"),
				Fields:        NewTypedMapUnknown[jsontypes.Normalized](),
				Metadata: NewTypedObject(EntryMetadataValue{
					Concepts: NewTypedList([]types.String{}),
					Tags:     NewTypedList([]types.String{}),
				}),
				Timeouts: TimeoutsNull(),
			},
			newResource:  NewEntryResource,
			expectedPath: "fields",
		},
		"resource provider": {
			plan: ResourceProviderModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringUnknown()},
				ResourceProviderIdentityModel: ResourceProviderIdentityModel{
					OrganizationID:  types.StringValue("organization"),
					AppDefinitionID: types.StringValue("app"),
				},
				ResourceProviderID: types.StringValue("provider"),
				FunctionID:         types.StringUnknown(),
				Timeouts:           TimeoutsNull(),
			},
			newResource:  NewResourceProviderResource,
			expectedPath: "function_id",
		},
		"resource type": {
			plan: ResourceTypeModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringUnknown()},
				ResourceTypeIdentityModel: ResourceTypeIdentityModel{
					OrganizationID:  types.StringValue("organization"),
					AppDefinitionID: types.StringValue("app"),
					ResourceTypeID:  types.StringValue("type"),
				},
				ResourceProviderID: types.StringUnknown(),
				Name:               types.StringUnknown(),
				DefaultFieldMapping: &ResourceTypeFieldMapping{
					Title:       types.StringValue("title"),
					Subtitle:    types.StringNull(),
					Description: types.StringNull(),
					ExternalURL: types.StringNull(),
				},
				Timeouts: TimeoutsNull(),
			},
			newResource:  NewResourceTypeResource,
			expectedPath: "name",
		},
		"role": {
			plan: RoleModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringUnknown()},
				RoleIdentityModel: RoleIdentityModel{
					SpaceID: types.StringValue("space"),
					RoleID:  types.StringUnknown(),
				},
				Name:        types.StringValue("Role"),
				Description: types.StringNull(),
				Permissions: map[string][]types.String{
					"ContentModel": {types.StringValue("all"), types.StringValue("read")},
				},
				Policies: []*RolePolicyValue{},
				Timeouts: TimeoutsNull(),
			},
			newResource:  NewRoleResource,
			expectedPath: `permissions["ContentModel"]`,
		},
		"tag": {
			plan: TagModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringUnknown()},
				TagIdentityModel: TagIdentityModel{
					SpaceID:       types.StringValue("space"),
					EnvironmentID: types.StringValue("environment"),
					TagID:         types.StringValue("tag"),
				},
				Name:       types.StringUnknown(),
				Visibility: types.StringValue("private"),
				Timeouts:   TimeoutsNull(),
			},
			newResource:  NewTagResource,
			expectedPath: "name",
		},
		"team space membership": {
			plan: TeamSpaceMembershipModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringUnknown()},
				TeamSpaceMembershipIdentityModel: TeamSpaceMembershipIdentityModel{
					SpaceID:               types.StringValue("space"),
					TeamSpaceMembershipID: types.StringUnknown(),
				},
				TeamID:   types.StringValue("team"),
				Admin:    types.BoolUnknown(),
				Roles:    []types.String{},
				Timeouts: TimeoutsNull(),
			},
			newResource:  NewTeamSpaceMembershipResource,
			expectedPath: "admin",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test.check(t, false)
		})
	}
}

func TestUpdateRequestConversionErrorsStopBeforeAPIRequest(t *testing.T) {
	t.Parallel()

	signingConfig := AppSigningSecretModel{
		ID:              types.StringValue("organization/app"),
		OrganizationID:  types.StringValue("organization"),
		AppDefinitionID: types.StringValue("app"),
		Value:           types.StringUnknown(),
		Timeouts:        TimeoutsNull(),
	}
	signingPlan := signingConfig
	signingPlan.UpdatedAt = types.StringUnknown()

	// A known prior secret must not make an unknown planned value a no-op.
	signingPrior := signingConfig
	signingPrior.Value = types.StringValue("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")

	for name, test := range map[string]mutationConversionCase{
		"app signing secret": {
			plan:         signingPlan,
			config:       signingConfig,
			prior:        signingPrior,
			newResource:  NewAppSigningSecretResource,
			expectedPath: "value",
		},
		"delivery API key": {
			plan: DeliveryAPIKeyModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringValue("space/key")},
				DeliveryAPIKeyIdentityModel: DeliveryAPIKeyIdentityModel{
					SpaceID:  types.StringValue("space"),
					APIKeyID: types.StringValue("key"),
				},
				Name:            types.StringUnknown(),
				Description:     types.StringNull(),
				Environments:    NewTypedList([]types.String{}),
				AccessToken:     types.StringValue("redacted"),
				PreviewAPIKeyID: types.StringValue("preview"),
				Timeouts:        TimeoutsNull(),
			},
			config: DeliveryAPIKeyModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringNull()},
				DeliveryAPIKeyIdentityModel: DeliveryAPIKeyIdentityModel{
					SpaceID:  types.StringValue("space"),
					APIKeyID: types.StringNull(),
				},
				Name:            types.StringValue("configured key"),
				Description:     types.StringNull(),
				Environments:    NewTypedList([]types.String{}),
				AccessToken:     types.StringNull(),
				PreviewAPIKeyID: types.StringNull(),
				Timeouts:        TimeoutsNull(),
			},
			newResource:  NewDeliveryAPIKeyResource,
			expectedPath: "name",
		},
		"environment": {
			plan: EnvironmentModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringValue("space/environment")},
				EnvironmentIdentityModel: EnvironmentIdentityModel{
					SpaceID:       types.StringValue("space"),
					EnvironmentID: types.StringValue("environment"),
				},
				Name:                types.StringUnknown(),
				Status:              types.StringValue("ready"),
				SourceEnvironmentID: types.StringNull(),
				Timeouts:            TimeoutsNull(),
			},
			newResource:  NewEnvironmentResource,
			expectedPath: "name",
		},
		"environment alias": {
			plan: EnvironmentAliasModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringValue("space/alias")},
				EnvironmentAliasIdentityModel: EnvironmentAliasIdentityModel{
					SpaceID:            types.StringValue("space"),
					EnvironmentAliasID: types.StringValue("alias"),
				},
				TargetEnvironmentID: types.StringUnknown(),
				Timeouts:            TimeoutsNull(),
			},
			newResource:  NewEnvironmentAliasResource,
			expectedPath: "target_environment_id",
		},
		"resource provider": {
			plan: ResourceProviderModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringValue("organization/app")},
				ResourceProviderIdentityModel: ResourceProviderIdentityModel{
					OrganizationID:  types.StringValue("organization"),
					AppDefinitionID: types.StringValue("app"),
				},
				ResourceProviderID: types.StringValue("provider"),
				FunctionID:         types.StringUnknown(),
				Timeouts:           TimeoutsNull(),
			},
			newResource:  NewResourceProviderResource,
			expectedPath: "function_id",
		},
		"resource type": {
			plan: ResourceTypeModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringValue("organization/app/type")},
				ResourceTypeIdentityModel: ResourceTypeIdentityModel{
					OrganizationID:  types.StringValue("organization"),
					AppDefinitionID: types.StringValue("app"),
					ResourceTypeID:  types.StringValue("type"),
				},
				ResourceProviderID: types.StringValue("provider"),
				Name:               types.StringUnknown(),
				DefaultFieldMapping: &ResourceTypeFieldMapping{
					Title:       types.StringValue("title"),
					Subtitle:    types.StringNull(),
					Description: types.StringNull(),
					ExternalURL: types.StringNull(),
				},
				Timeouts: TimeoutsNull(),
			},
			newResource:  NewResourceTypeResource,
			expectedPath: "name",
		},
		"tag": {
			plan: TagModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringValue("space/environment/tag")},
				TagIdentityModel: TagIdentityModel{
					SpaceID:       types.StringValue("space"),
					EnvironmentID: types.StringValue("environment"),
					TagID:         types.StringValue("tag"),
				},
				Name:       types.StringUnknown(),
				Visibility: types.StringValue("private"),
				Timeouts:   TimeoutsNull(),
			},
			newResource:  NewTagResource,
			expectedPath: "name",
		},
		"team space membership": {
			plan: TeamSpaceMembershipModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringValue("space/membership")},
				TeamSpaceMembershipIdentityModel: TeamSpaceMembershipIdentityModel{
					SpaceID:               types.StringValue("space"),
					TeamSpaceMembershipID: types.StringValue("membership"),
				},
				TeamID:   types.StringValue("team"),
				Admin:    types.BoolUnknown(),
				Roles:    []types.String{},
				Timeouts: TimeoutsNull(),
			},
			newResource:  NewTeamSpaceMembershipResource,
			expectedPath: "admin",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test.check(t, true)
		})
	}
}

func TestAppSigningSecretPutRequiresEndpointIDs(t *testing.T) {
	t.Parallel()

	for name, endpointID := range map[string]types.String{"unknown": types.StringUnknown(), "null": types.StringNull(), "empty": types.StringValue("")} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client, calls := mutationRequestCountingClient(t)
			implementation := appSigningSecretResource{providerData: ContentfulProviderData{client: client}}
			plan := appSigningSecretTestModel(appSigningSecretLogSentinel("ENDPOINT"))
			plan.OrganizationID = endpointID
			plan.AppDefinitionID = endpointID

			ctx := t.Context()
			tfPlan := appSigningSecretTestPlan(ctx, t, AppSigningSecretResourceSchema(ctx), plan)
			req := resource.CreateRequest{Plan: tfPlan, Config: tfsdk.Config(tfPlan)}

			var resp resource.CreateResponse
			implementation.Create(ctx, req, &resp)

			assert.ElementsMatch(t, []string{"organization_id", "app_definition_id"}, mutationDiagnosticPaths(t, resp.Diagnostics))
			assert.Zero(t, calls.Load())
		})
	}
}

func TestEntryUpdateRequestConversionErrorStopsBeforeAPIRequest(t *testing.T) {
	t.Parallel()

	client, requestCount := mutationRequestCountingClient(t)
	implementation := entryResource{providerData: ContentfulProviderData{client: client}}
	model := EntryModel{
		SpaceID:       types.StringValue("space"),
		EnvironmentID: types.StringValue("environment"),
		EntryID:       types.StringValue("entry"),
		ContentTypeID: types.StringValue("content-type"),
		Fields:        NewTypedMapUnknown[jsontypes.Normalized](),
		Metadata: NewTypedObject(EntryMetadataValue{
			Concepts: NewTypedList([]types.String{}),
			Tags:     NewTypedList([]types.String{}),
		}),
	}
	diags := diag.Diagnostics{}

	implementation.updateEntry(t.Context(), model, 1, &diags)

	require.True(t, diags.HasError())
	assert.Contains(t, mutationDiagnosticPaths(t, diags), "fields")
	assert.Zero(t, requestCount.Load())
}

func TestUnknownPlanForConfiguredAttributeStopsBeforeAPIRequest(t *testing.T) {
	t.Parallel()

	deliveryAPIKeyPlan := DeliveryAPIKeyModel{
		ID:              types.StringUnknown(),
		SpaceID:         types.StringValue("space"),
		APIKeyID:        types.StringUnknown(),
		Name:            types.StringValue("Key"),
		Description:     types.StringNull(),
		Environments:    NewTypedListUnknown[types.String](),
		AccessToken:     types.StringUnknown(),
		PreviewAPIKeyID: types.StringUnknown(),
		Timeouts:        TimeoutsNull(),
	}
	deliveryAPIKeyConfig := deliveryAPIKeyPlan
	deliveryAPIKeyConfig.ID = types.StringNull()
	deliveryAPIKeyConfig.APIKeyID = types.StringNull()
	deliveryAPIKeyConfig.Environments = NewTypedList([]types.String{})
	deliveryAPIKeyConfig.AccessToken = types.StringNull()
	deliveryAPIKeyConfig.PreviewAPIKeyID = types.StringNull()

	appDefinitionPlan := AppDefinitionResourceModel{
		ID:              types.StringUnknown(),
		OrganizationID:  types.StringValue("organization"),
		AppDefinitionID: types.StringUnknown(),
		Name:            types.StringValue("App"),
		Src:             types.StringUnknown(),
		BundleID:        types.StringNull(),
		Locations:       []AppDefinitionLocationsItem{},
		Timeouts:        TimeoutsNull(),
	}
	appDefinitionConfig := appDefinitionPlan
	appDefinitionConfig.ID = types.StringNull()
	appDefinitionConfig.AppDefinitionID = types.StringNull()
	appDefinitionConfig.Src = types.StringValue("https://example.com/app.js")

	contentTypePlan := ContentTypeModel{
		ID:            types.StringUnknown(),
		SpaceID:       types.StringValue("space"),
		EnvironmentID: types.StringValue("environment"),
		ContentTypeID: types.StringValue("content-type"),
		Name:          types.StringValue("Content type"),
		Description:   types.StringValue("Description"),
		DisplayField:  types.StringValue("title"),
		Fields:        NewTypedList([]TypedObject[ContentTypeFieldValue]{}),
		Metadata:      NewTypedObjectUnknown[ContentTypeMetadataValue](),
		Timeouts:      TimeoutsNull(),
	}
	contentTypeConfig := contentTypePlan
	contentTypeConfig.ID = types.StringNull()
	contentTypeConfig.Metadata = NewTypedObject(ContentTypeMetadataValue{
		Annotations: jsontypes.NewNormalizedNull(),
		Taxonomy:    NewTypedList([]TypedObject[ContentTypeMetadataTaxonomyItemValue]{}),
	})

	extensionPlan := ExtensionModel{
		ID:            types.StringUnknown(),
		SpaceID:       types.StringValue("space"),
		EnvironmentID: types.StringValue("environment"),
		ExtensionID:   types.StringValue("extension"),
		Extension: &ExtensionConfiguration{
			Name:       types.StringValue("Extension"),
			Src:        types.StringNull(),
			SrcDoc:     types.StringUnknown(),
			FieldTypes: []AppDefinitionLocationFieldTypesItem{},
			Sidebar:    types.BoolValue(false),
		},
		Parameters: jsontypes.NewNormalizedNull(),
		Timeouts:   TimeoutsNull(),
	}
	extensionConfig := extensionPlan
	extensionConfig.ID = types.StringNull()
	extensionConfig.Extension = &ExtensionConfiguration{
		Name:       types.StringValue("Extension"),
		Src:        types.StringNull(),
		SrcDoc:     types.StringValue("<!doctype html>"),
		FieldTypes: []AppDefinitionLocationFieldTypesItem{},
		Sidebar:    types.BoolValue(false),
	}

	webhookPlan := WebhookModel{
		ID:                types.StringUnknown(),
		SpaceID:           types.StringValue("space"),
		WebhookID:         types.StringUnknown(),
		Name:              types.StringValue("Webhook"),
		URL:               types.StringValue("https://example.com/webhook"),
		Topics:            NewTypedListNull[types.String](),
		Filters:           NewTypedListNull[TypedObject[WebhookFilterValue]](),
		HTTPBasicPassword: types.StringNull(),
		HTTPBasicUsername: types.StringNull(),
		Headers:           NewTypedMapUnknown[TypedObject[WebhookHeaderValue]](),
		Transformation:    NewTypedObjectNull[WebhookTransformationValue](),
		Active:            types.BoolValue(true),
		Timeouts:          TimeoutsNull(),
	}
	webhookConfig := webhookPlan
	webhookConfig.ID = types.StringNull()
	webhookConfig.WebhookID = types.StringNull()
	webhookConfig.Headers = NewTypedMap(map[string]TypedObject[WebhookHeaderValue]{})

	spaceEnablementsPlan := SpaceEnablementsModel{
		ID:                types.StringUnknown(),
		SpaceID:           types.StringValue("space"),
		CrossSpaceLinks:   types.BoolUnknown(),
		SpaceTemplates:    types.BoolNull(),
		StudioExperiences: types.BoolNull(),
		SuggestConcepts:   types.BoolNull(),
		Timeouts:          spaceEnablementsTimeoutsNull(),
	}
	spaceEnablementsConfig := spaceEnablementsPlan
	spaceEnablementsConfig.ID = types.StringNull()
	spaceEnablementsConfig.CrossSpaceLinks = types.BoolValue(false)

	for name, test := range map[string]mutationConversionCase{
		"delivery API key": {
			plan:         deliveryAPIKeyPlan,
			config:       deliveryAPIKeyConfig,
			newResource:  NewDeliveryAPIKeyResource,
			expectedPath: "environments",
		},
		"app definition": {
			plan:         appDefinitionPlan,
			config:       appDefinitionConfig,
			newResource:  NewAppDefinitionResource,
			expectedPath: "src",
		},
		"content type": {
			plan:         contentTypePlan,
			config:       contentTypeConfig,
			newResource:  NewContentTypeResource,
			expectedPath: "metadata",
		},
		"extension": {
			plan:         extensionPlan,
			config:       extensionConfig,
			newResource:  NewExtensionResource,
			expectedPath: "extension.srcdoc",
		},
		"webhook": {
			plan:         webhookPlan,
			config:       webhookConfig,
			newResource:  NewWebhookResource,
			expectedPath: "headers",
			omitSource:   true,
		},
		"space enablements": {
			plan:         spaceEnablementsPlan,
			config:       spaceEnablementsConfig,
			newResource:  NewSpaceEnablementsResource,
			expectedPath: "cross_space_links",
		},
	} {
		test.prior = test.config

		t.Run(name+"/create", func(t *testing.T) {
			t.Parallel()

			test.check(t, false)
		})
		t.Run(name+"/update", func(t *testing.T) {
			t.Parallel()

			test.check(t, true)
		})
	}
}

type mutationConversionCase struct {
	newResource  func() resource.Resource
	plan         any
	config       any
	prior        any
	expectedPath string
	omitSource   bool
}

func (test mutationConversionCase) check(t *testing.T, update bool) {
	t.Helper()

	ctx := t.Context()
	client, requestCount := mutationRequestCountingClient(t)
	implementation, ok := test.newResource().(resource.ResourceWithConfigure)
	require.True(t, ok)

	var configured resource.ConfigureResponse

	implementation.Configure(ctx, resource.ConfigureRequest{ProviderData: ContentfulProviderData{client: client}}, &configured)
	require.Empty(t, configured.Diagnostics)

	var schemaResponse resource.SchemaResponse

	implementation.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)
	require.Empty(t, schemaResponse.Diagnostics)

	encode := func(model any) tfsdk.Plan {
		t.Helper()

		plan := tfsdk.Plan{Schema: schemaResponse.Schema}
		require.Empty(t, plan.Set(ctx, model))

		return plan
	}

	plan := encode(test.plan)

	config := tfsdk.Config(plan)
	if test.config != nil {
		config = tfsdk.Config(encode(test.config))
	}

	var diagnostics diag.Diagnostics

	if update {
		prior := tfsdk.State(plan)
		if test.prior != nil {
			prior = tfsdk.State(encode(test.prior))
		}

		response := resource.UpdateResponse{State: tfsdk.State{Schema: schemaResponse.Schema}}
		implementation.Update(ctx, resource.UpdateRequest{Config: config, Plan: plan, State: prior}, &response)
		diagnostics = response.Diagnostics
	} else {
		response := resource.CreateResponse{State: tfsdk.State{Schema: schemaResponse.Schema}}
		implementation.Create(ctx, resource.CreateRequest{Config: config, Plan: plan}, &response)
		diagnostics = response.Diagnostics
	}

	assert.Zero(t, requestCount.Load())
	require.True(t, diagnostics.HasError())
	assertMutationDiagnosticLocation(t, diagnostics, test.expectedPath, test.omitSource)
}

func mutationDiagnosticPaths(t *testing.T, diags diag.Diagnostics) []string {
	t.Helper()

	paths := make([]string, 0, len(diags.Errors()))
	for _, diagnostic := range diags.Errors() {
		withPath, ok := diagnostic.(diag.DiagnosticWithPath)
		if ok {
			paths = append(paths, withPath.Path().String())
		}
	}

	return paths
}

func personalAccessTokenTimeoutsNull() timeouts.Value {
	return timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"delete": types.StringType,
	})}
}

func spaceEnablementsTimeoutsNull() timeouts.Value {
	return timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"update": types.StringType,
	})}
}

func assertMutationDiagnosticLocation(t *testing.T, diagnostics diag.Diagnostics, expectedPath string, omitSource bool) {
	t.Helper()

	if !omitSource {
		assert.Contains(t, mutationDiagnosticPaths(t, diagnostics), expectedPath)

		return
	}

	assert.Empty(t, mutationDiagnosticPaths(t, diagnostics), "credential diagnostic attached an HCL source expression")

	for _, diagnostic := range diagnostics.Errors() {
		if strings.HasPrefix(diagnostic.Detail(), expectedPath+": ") {
			return
		}
	}

	t.Errorf("credential diagnostic omitted path %q from its detail", expectedPath)
}

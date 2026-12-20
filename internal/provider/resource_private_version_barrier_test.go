package provider_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type privateVersionState struct {
	name            string
	value           []byte
	expectedSummary string
}

func TestPrivateVersionValuesAreForwardedToRepresentativeMutations(t *testing.T) {
	t.Parallel()

	// Taxonomy deletes may fetch a missing version, so they only participate
	// in the forwarding check, not the required-version barrier below.
	cases := append(requiredPrivateVersionResourceCases(t),
		requiredPrivateVersionResourceCase{
			name: "taxonomy concept delete", typeName: "contentful_taxonomy_concept",
			resourceSchema: TaxonomyConceptResourceSchema(t.Context()), model: taxonomyConceptDeleteState(), delete: true,
			forwardPath: "/organizations/organization-id/taxonomy/concepts/concept",
		},
		requiredPrivateVersionResourceCase{
			name: "taxonomy concept scheme delete", typeName: "contentful_taxonomy_concept_scheme",
			resourceSchema: TaxonomyConceptSchemeResourceSchema(t.Context()), model: taxonomyConceptSchemeDeleteState(), delete: true,
			forwardPath: "/organizations/organization-id/taxonomy/concept-schemes/scheme",
		},
	)

	for _, test := range cases {
		if test.forwardPath == "" {
			continue
		}

		for _, version := range []int{0, -1} {
			t.Run(test.name+"/version "+strconv.Itoa(version), func(t *testing.T) {
				t.Parallel()

				api := &protocolResponses{bodies: []map[string]any{nil}}
				test.apply(t, api, privateVersionBytes(t, version))

				method := http.MethodPut
				if test.delete {
					method = http.MethodDelete
				}

				api.requireRequest(t, method, test.forwardPath, strconv.Itoa(version))
			})
		}
	}
}

func TestRequiredPrivateVersionErrorsStopBeforeMutation(t *testing.T) {
	t.Parallel()

	malformedPrivate, err := json.Marshal(map[string][]byte{"version": []byte(testJSON("invalid"))})
	require.NoError(t, err)

	privateStates := []privateVersionState{
		{name: "missing", value: []byte(testJSON(map[string]any{})), expectedSummary: "Private version is unavailable"},
		{name: "malformed", value: malformedPrivate, expectedSummary: "Failed to unmarshal value"},
	}

	for _, test := range requiredPrivateVersionResourceCases(t) {
		for _, privateState := range privateStates {
			t.Run(test.name+"/"+privateState.name, func(t *testing.T) {
				t.Parallel()

				api := &protocolResponses{}
				response := test.apply(t, api, privateState.value)
				api.requireNoRequests(t)
				require.NotEmpty(t, response.Diagnostics)
				assert.Equal(t, tfprotov6.DiagnosticSeverityError, response.Diagnostics[0].Severity)

				var summaries []string
				for _, diagnostic := range response.Diagnostics {
					summaries = append(summaries, diagnostic.Summary)
				}

				assert.Contains(t, summaries, privateState.expectedSummary)
			})
		}
	}
}

func (test requiredPrivateVersionResourceCase) apply(t *testing.T, api *protocolResponses, private []byte) *tfprotov6.ApplyResourceChangeResponse {
	t.Helper()

	server := configuredProtocolServer(t, api)
	state := resourceModelDynamicValue(t, test.resourceSchema, test.model)
	plan := state

	switch {
	case test.delete:
		plan = nullResourceDynamicValue(t, test.resourceSchema)
	case test.plannedModel != nil:
		plan = resourceModelDynamicValue(t, test.resourceSchema, test.plannedModel)
	}

	response, err := server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: test.typeName, PriorState: &state, PlannedState: &plan, Config: &plan, PlannedPrivate: private,
	})
	require.NoError(t, err)

	return response
}

type requiredPrivateVersionResourceCase struct {
	name           string
	typeName       string
	resourceSchema schema.Schema
	model          any
	plannedModel   any
	delete         bool
	forwardPath    string
}

func requiredPrivateVersionResourceCases(t *testing.T) []requiredPrivateVersionResourceCase {
	t.Helper()

	webhook := validWebhookRequestModel()
	webhook.ID = types.StringValue("space/webhook")
	webhook.SpaceID = types.StringValue("space")
	webhook.WebhookID = types.StringValue("webhook")
	webhook.Timeouts = TimeoutsNull()
	plannedWebhook := webhook
	plannedWebhook.Name = types.StringValue("Updated webhook")

	extension := validExtensionRequestModel()
	extension.ID = types.StringValue("space/environment/extension")
	extension.SpaceID = types.StringValue("space")
	extension.EnvironmentID = types.StringValue("environment")
	extension.ExtensionID = types.StringValue("extension")
	extension.Parameters = jsontypes.NewNormalizedNull()
	extension.Timeouts = TimeoutsNull()

	role := validRoleRequestModel()
	role.ID = types.StringValue("space/role")
	role.SpaceID = types.StringValue("space")
	role.RoleID = types.StringValue("role")
	role.Description = types.StringNull()
	role.Timeouts = TimeoutsNull()

	editorInterface := newNullEditorInterfaceModel()
	editorInterface.ID = types.StringValue("space/environment/content-type")
	editorInterface.SpaceID = types.StringValue("space")
	editorInterface.EnvironmentID = types.StringValue("environment")
	editorInterface.ContentTypeID = types.StringValue("content-type")
	editorInterface.Timeouts = updateOnlyTimeoutsNull()

	tag := TagModel{
		ID:            types.StringValue("space/environment/tag"),
		SpaceID:       types.StringValue("space"),
		EnvironmentID: types.StringValue("environment"),
		TagID:         types.StringValue("tag"),
		Name:          types.StringValue("Tag"),
		Visibility:    types.StringValue("private"),
		Timeouts:      TimeoutsNull(),
	}
	locale := LocaleModel{
		ID:                   types.StringValue("space/environment/locale"),
		SpaceID:              types.StringValue("space"),
		EnvironmentID:        types.StringValue("environment"),
		LocaleID:             types.StringValue("locale"),
		Name:                 types.StringValue("English (Australia)"),
		Code:                 types.StringValue("en-AU"),
		FallbackCode:         types.StringNull(),
		ContentDeliveryAPI:   types.BoolValue(true),
		ContentManagementAPI: types.BoolValue(true),
		Optional:             types.BoolValue(false),
		Default:              types.BoolValue(false),
		Timeouts:             TimeoutsNull(),
	}

	contentType := validContentTypeRequestModel()
	contentType.ID = types.StringValue("space/environment/content-type")
	contentType.SpaceID = types.StringValue("space")
	contentType.EnvironmentID = types.StringValue("environment")
	contentType.ContentTypeID = types.StringValue("content-type")
	contentType.PublishedVersion = types.Int64Value(1)
	contentType.Timeouts = TimeoutsNull()
	plannedContentType := contentType
	plannedContentType.Name = types.StringValue("Changed content type")
	entry := EntryModel{
		ID:                 types.StringValue("space/environment/entry"),
		EntryIdentityModel: NewEntryIdentityModel("space", "environment", "entry"),
		ContentTypeID:      types.StringValue("content-type"),
		Fields:             NewTypedMap(map[string]TypedMap[jsontypes.Normalized]{}),
		Metadata: NewTypedObject(EntryMetadataValue{
			Concepts: NewTypedList([]types.String{}),
			Tags:     NewTypedList([]types.String{}),
		}),
		Timeouts: TimeoutsNull(),
	}
	plannedEntry := entry
	plannedEntry.Fields = NewTypedMap(map[string]TypedMap[jsontypes.Normalized]{
		"managed": NewTypedMap(map[string]jsontypes.Normalized{"en-US": jsontypes.NewNormalizedValue(testJSON("changed"))}),
	})
	previewEnvironment := previewEnvironmentModel(map[string]string{
		"page": "https://preview.invalid/page",
	})
	previewEnvironment.ID = types.StringValue("space/preview")
	previewEnvironment.SpaceID = types.StringValue("space")
	previewEnvironment.PreviewEnvironmentID = types.StringValue("preview")
	previewEnvironment.Timeouts = TimeoutsNull()
	plannedPreviewEnvironment := previewEnvironment
	plannedPreviewEnvironment.Name = types.StringValue("Changed preview")

	return []requiredPrivateVersionResourceCase{
		{
			name: "live preview variables update", typeName: "contentful_live_preview_variables",
			resourceSchema: LivePreviewVariablesResourceSchema(t.Context()),
			model:          livePreviewVariablesModel(testJSON(map[string]any{})), plannedModel: livePreviewVariablesModel(testJSON(map[string]any{"updated": "value"})),
		},
		{
			name:           "content type update",
			typeName:       "contentful_content_type",
			resourceSchema: ContentTypeResourceSchema(t.Context()),
			model:          contentType,
			plannedModel:   plannedContentType,
		},
		{
			name:           "entry update",
			typeName:       "contentful_entry",
			resourceSchema: EntryResourceSchema(t.Context()),
			model:          entry,
			plannedModel:   plannedEntry,
		},
		{
			name: "preview environment update", forwardPath: "/spaces/space/preview_environments/preview",
			typeName:       "contentful_preview_environment",
			resourceSchema: PreviewEnvironmentResourceSchema(t.Context()),
			model:          previewEnvironment,
			plannedModel:   plannedPreviewEnvironment,
		},
		{
			name: "delivery API key update", forwardPath: "/spaces/space/api_keys/key",
			typeName:       "contentful_delivery_api_key",
			resourceSchema: DeliveryAPIKeyResourceSchema(t.Context()),
			model: DeliveryAPIKeyModel{
				IDIdentityModel: IDIdentityModel{ID: types.StringValue("space/key")},
				DeliveryAPIKeyIdentityModel: DeliveryAPIKeyIdentityModel{
					SpaceID:  types.StringValue("space"),
					APIKeyID: types.StringValue("key"),
				},
				Name:            types.StringValue("Key"),
				Description:     types.StringNull(),
				Environments:    NewTypedList([]types.String{}),
				AccessToken:     types.StringValue("redacted"),
				PreviewAPIKeyID: types.StringValue("preview"),
				Timeouts:        TimeoutsNull(),
			},
		},
		{name: "webhook update", forwardPath: "/spaces/space/webhook_definitions/webhook", typeName: "contentful_webhook", resourceSchema: WebhookResourceSchema(t.Context()), model: webhook, plannedModel: plannedWebhook},
		{name: "extension update", typeName: "contentful_extension", resourceSchema: ExtensionResourceSchema(t.Context()), model: extension},
		{
			name:           "space enablements update",
			typeName:       "contentful_space_enablements",
			resourceSchema: SpaceEnablementsResourceSchema(t.Context()),
			model: SpaceEnablementsModel{
				IDIdentityModel:               IDIdentityModel{ID: types.StringValue("space")},
				SpaceEnablementsIdentityModel: SpaceEnablementsIdentityModel{SpaceID: types.StringValue("space")},
				CrossSpaceLinks:               types.BoolValue(false),
				SpaceTemplates:                types.BoolValue(false),
				StudioExperiences:             types.BoolValue(false),
				SuggestConcepts:               types.BoolValue(false),
				Timeouts:                      updateOnlyTimeoutsNull(),
			},
		},
		{name: "role update", typeName: "contentful_role", resourceSchema: RoleResourceSchema(t.Context()), model: role},
		{
			name:           "team update",
			typeName:       "contentful_team",
			resourceSchema: TeamResourceSchema(t.Context()),
			model: TeamModel{
				IDIdentityModel:   IDIdentityModel{ID: types.StringValue("organization/team")},
				TeamIdentityModel: TeamIdentityModel{OrganizationID: types.StringValue("organization"), TeamID: types.StringValue("team")},
				Name:              types.StringValue("Team"),
				Description:       types.StringValue(""),
				Timeouts:          TimeoutsNull(),
			},
		},
		{
			name:           "environment update",
			typeName:       "contentful_environment",
			resourceSchema: EnvironmentResourceSchema(t.Context()),
			model: EnvironmentModel{
				IDIdentityModel:          IDIdentityModel{ID: types.StringValue("space/environment")},
				EnvironmentIdentityModel: EnvironmentIdentityModel{SpaceID: types.StringValue("space"), EnvironmentID: types.StringValue("environment")},
				Name:                     types.StringValue("Environment"),
				Status:                   types.StringValue("ready"),
				SourceEnvironmentID:      types.StringNull(),
				Timeouts:                 TimeoutsNull(),
			},
		},
		{
			name:           "environment alias update",
			typeName:       "contentful_environment_alias",
			resourceSchema: EnvironmentAliasResourceSchema(t.Context()),
			model: EnvironmentAliasModel{
				IDIdentityModel:               IDIdentityModel{ID: types.StringValue("space/alias")},
				EnvironmentAliasIdentityModel: EnvironmentAliasIdentityModel{SpaceID: types.StringValue("space"), EnvironmentAliasID: types.StringValue("alias")},
				TargetEnvironmentID:           types.StringValue("environment"),
				Timeouts:                      TimeoutsNull(),
			},
		},
		{name: "editor interface update", typeName: "contentful_editor_interface", resourceSchema: EditorInterfaceResourceSchema(t.Context()), model: editorInterface},
		{name: "locale update", forwardPath: "/spaces/space/environments/environment/locales/locale", typeName: "contentful_locale", resourceSchema: LocaleResourceSchema(t.Context()), model: locale},
		{name: "tag update", forwardPath: "/spaces/space/environments/environment/tags/tag", typeName: "contentful_tag", resourceSchema: TagResourceSchema(t.Context()), model: tag},
		{name: "tag delete", typeName: "contentful_tag", resourceSchema: TagResourceSchema(t.Context()), model: tag, delete: true},
	}
}

func resourceModelDynamicValue(t *testing.T, resourceSchema schema.Schema, model any) tfprotov6.DynamicValue {
	t.Helper()

	plan := tfsdk.Plan{Schema: resourceSchema}
	diagnostics := plan.Set(t.Context(), model)
	require.False(t, diagnostics.HasError(), diagnostics.Errors())

	value, err := tfprotov6.NewDynamicValue(resourceSchema.Type().TerraformType(t.Context()), plan.Raw)
	require.NoError(t, err)

	return value
}

func nullResourceDynamicValue(t *testing.T, resourceSchema schema.Schema) tfprotov6.DynamicValue {
	t.Helper()

	terraformType := resourceSchema.Type().TerraformType(t.Context())
	value, err := tfprotov6.NewDynamicValue(terraformType, tftypes.NewValue(terraformType, nil))
	require.NoError(t, err)

	return value
}

func privateVersionBytes(t *testing.T, version int) []byte {
	t.Helper()

	encodedVersion, err := json.Marshal(version)
	require.NoError(t, err)
	private, err := json.Marshal(map[string][]byte{"version": encodedVersion})
	require.NoError(t, err)

	return private
}

func taxonomyConceptDeleteState() TaxonomyConceptModel {
	listType := types.ListType{ElemType: types.StringType}

	return TaxonomyConceptModel{
		IDIdentityModel: NewIDIdentityModelFromMultipartID("organization-id", "concept"),
		OrganizationID:  types.StringValue("organization-id"), ConceptID: types.StringValue("concept"),
		URI:               types.StringNull(),
		PrefLabel:         types.MapNull(types.StringType),
		AltLabels:         types.MapNull(listType),
		HiddenLabels:      types.MapNull(listType),
		Notations:         types.ListNull(types.StringType),
		Note:              types.MapNull(types.StringType),
		ChangeNote:        types.MapNull(types.StringType),
		Definition:        types.MapNull(types.StringType),
		EditorialNote:     types.MapNull(types.StringType),
		Example:           types.MapNull(types.StringType),
		HistoryNote:       types.MapNull(types.StringType),
		ScopeNote:         types.MapNull(types.StringType),
		BroaderConceptIDs: types.ListNull(types.StringType),
		RelatedConceptIDs: types.ListNull(types.StringType),
		ConceptSchemeIDs:  types.SetNull(types.StringType),
		Timeouts:          TimeoutsNull(),
	}
}

func taxonomyConceptSchemeDeleteState() TaxonomyConceptSchemeModel {
	return TaxonomyConceptSchemeModel{
		IDIdentityModel: NewIDIdentityModelFromMultipartID("organization-id", "scheme"),
		OrganizationID:  types.StringValue("organization-id"), ConceptSchemeID: types.StringValue("scheme"),
		URI:           types.StringNull(),
		PrefLabel:     types.MapNull(types.StringType),
		Definition:    types.MapNull(types.StringType),
		TopConceptIDs: types.ListNull(types.StringType),
		ConceptIDs:    types.ListNull(types.StringType),
		TotalConcepts: types.Int64Null(),
		Timeouts:      TimeoutsNull(),
	}
}

func updateOnlyTimeoutsNull() timeouts.Value {
	return timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"update": types.StringType,
	})}
}

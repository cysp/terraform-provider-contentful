//nolint:testpackage
package provider

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContentTypeDraftMutationRequired(t *testing.T) {
	t.Parallel()

	base := contentTypeLifecycleTestModel()

	tests := map[string]struct {
		mutatePlan   func(*ContentTypeModel)
		mutateState  func(*ContentTypeModel)
		mutateConfig func(*TypedObject[ContentTypeMetadataValue])
		expected     bool
	}{
		"unchanged": {
			expected: false,
		},
		"name": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Name = types.StringValue("Changed")
			},
			expected: true,
		},
		"description": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Description = types.StringValue("Changed")
			},
			expected: true,
		},
		"display field": {
			mutatePlan: func(model *ContentTypeModel) {
				model.DisplayField = types.StringValue("slug")
			},
			expected: true,
		},
		"fields": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Fields = NewTypedList([]TypedObject[ContentTypeFieldValue]{
					NewTypedObject(ContentTypeFieldValue{}),
				})
			},
			expected: true,
		},
		"field JSON representation only": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Fields = contentTypeLifecycleJSONFields(t,
					jsontypes.NewNormalizedValue(`{"b":2,"a":1}`),
					jsontypes.NewNormalizedValue(`{"size":{"max":20,"min":1}}`),
				)
			},
			mutateState: func(model *ContentTypeModel) {
				model.Fields = contentTypeLifecycleJSONFields(t,
					jsontypes.NewNormalizedValue(`{
  "a": 1, "b": 2
}`),
					jsontypes.NewNormalizedValue(`{"size":{"min":1,"max":20}}`),
				)
			},
			expected: false,
		},
		"known metadata differs": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Metadata = NewTypedObject(ContentTypeMetadataValue{
					Annotations: jsontypes.NewNormalizedValue(testJSON(map[string]any{"ContentType": []any{}})),
					Taxonomy:    NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]](),
				})
			},
			mutateConfig: func(metadata *TypedObject[ContentTypeMetadataValue]) {
				*metadata = NewTypedObject(ContentTypeMetadataValue{
					Annotations: jsontypes.NewNormalizedValue(testJSON(map[string]any{"ContentType": []any{}})),
					Taxonomy:    NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]](),
				})
			},
			expected: true,
		},
		"known metadata equal": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Metadata = NewTypedObject(ContentTypeMetadataValue{
					Annotations: jsontypes.NewNormalizedValue(testJSON(map[string]any{"ContentType": []any{}})),
					Taxonomy:    NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]](),
				})
			},
			mutateState: func(model *ContentTypeModel) {
				model.Metadata = NewTypedObject(ContentTypeMetadataValue{
					Annotations: jsontypes.NewNormalizedValue(testJSON(map[string]any{"ContentType": []any{}})),
					Taxonomy:    NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]](),
				})
			},
			mutateConfig: func(metadata *TypedObject[ContentTypeMetadataValue]) {
				*metadata = NewTypedObject(ContentTypeMetadataValue{
					Annotations: jsontypes.NewNormalizedValue(testJSON(map[string]any{"ContentType": []any{}})),
					Taxonomy:    NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]](),
				})
			},
			expected: false,
		},
		"metadata JSON representation only": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Metadata = NewTypedObject(ContentTypeMetadataValue{
					Annotations: jsontypes.NewNormalizedValue(`{"b":2,"a":1}`),
					Taxonomy:    NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]](),
				})
			},
			mutateState: func(model *ContentTypeModel) {
				model.Metadata = NewTypedObject(ContentTypeMetadataValue{
					Annotations: jsontypes.NewNormalizedValue(`{
  "a": 1, "b": 2
}`),
					Taxonomy: NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]](),
				})
			},
			mutateConfig: func(metadata *TypedObject[ContentTypeMetadataValue]) {
				*metadata = NewTypedObject(ContentTypeMetadataValue{
					Annotations: jsontypes.NewNormalizedValue(`{"b":2,"a":1}`),
					Taxonomy:    NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]](),
				})
			},
			expected: false,
		},
		"unknown planned name": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Name = types.StringUnknown()
			},
			expected: true,
		},
		"unknown planned fields": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Fields = NewTypedListUnknown[TypedObject[ContentTypeFieldValue]]()
			},
			expected: true,
		},
		"unknown planned metadata omitted from configuration": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Metadata = NewTypedObjectUnknown[ContentTypeMetadataValue]()
			},
			expected: false,
		},
		"unknown planned metadata explicitly configured": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Metadata = NewTypedObjectUnknown[ContentTypeMetadataValue]()
			},
			mutateConfig: func(metadata *TypedObject[ContentTypeMetadataValue]) {
				*metadata = NewTypedObjectUnknown[ContentTypeMetadataValue]()
			},
			expected: true,
		},
		"id is operational": {
			mutatePlan: func(model *ContentTypeModel) {
				model.ID = types.StringValue("different")
			},
			expected: false,
		},
		"identity is operational": {
			mutatePlan: func(model *ContentTypeModel) {
				model.SpaceID = types.StringValue("different")
				model.EnvironmentID = types.StringValue("different")
				model.ContentTypeID = types.StringValue("different")
			},
			expected: false,
		},
		"published version is operational": {
			mutatePlan: func(model *ContentTypeModel) {
				model.PublishedVersion = types.Int64Value(99)
			},
			expected: false,
		},
		"timeouts are operational": {
			mutatePlan: func(model *ContentTypeModel) {
				model.Timeouts = timeouts.Value{
					Object: types.ObjectUnknown(map[string]attr.Type{
						"create": types.StringType,
						"read":   types.StringType,
						"update": types.StringType,
						"delete": types.StringType,
					}),
				}
			},
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			plan, state := base, base
			configMetadata := NewTypedObjectNull[ContentTypeMetadataValue]()

			if test.mutatePlan != nil {
				test.mutatePlan(&plan)
			}

			if test.mutateState != nil {
				test.mutateState(&state)
			}

			if test.mutateConfig != nil {
				test.mutateConfig(&configMetadata)
			}

			assert.Equal(t, test.expected, contentTypeDraftMutationRequired(configMetadata, plan, state))
		})
	}
}

func TestContentTypeActivationResponsePostcondition(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		expectedVersion  int
		version          int
		publishedVersion *int
		expectError      bool
		expectWarning    bool
	}{
		"exact active response":              {1, 2, new(1), false, false},
		"higher coherent current version":    {3, 7, new(3), false, false},
		"missing publication":                {1, 2, nil, true, false},
		"older pending publication":          {3, 5, new(2), true, false},
		"active but wrong attempted version": {3, 3, new(2), true, false},
		"nonpositive current version":        {1, 0, new(1), true, false},
		"publication not before current":     {1, 1, new(1), true, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			response := cm.ContentType{Sys: cm.NewContentTypeSys("space", "environment", "content-type")}
			response.Sys.Version = test.version

			if test.publishedVersion != nil {
				response.Sys.PublishedVersion.SetTo(*test.publishedVersion)
			}

			diags := validateContentTypeActivationResponse(test.expectedVersion, response)
			assert.Equal(t, test.expectError, diags.HasError())
			assert.Equal(t, test.expectWarning, diags.WarningsCount() > 0)
		})
	}
}

func TestContentTypeDraftResponsePostcondition(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		version          int
		publishedVersion *int
		expectError      bool
	}{
		"positive returned version":    {4, nil, false},
		"arbitrary positive version":   {99, nil, false},
		"recent publication":           {3, new(2), false},
		"zero publication":             {3, new(0), false},
		"nonpositive current version":  {0, nil, true},
		"publication equals version":   {3, new(3), true},
		"future publication version":   {3, new(4), true},
		"negative publication version": {3, new(-1), true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			response := cm.ContentType{Sys: cm.NewContentTypeSys("space", "environment", "content-type")}
			response.Sys.Version = test.version

			if test.publishedVersion != nil {
				response.Sys.PublishedVersion.SetTo(*test.publishedVersion)
			}

			diags := validateContentTypeDraftResponse(response)
			assert.Equal(t, test.expectError, diags.HasError())
		})
	}
}

func TestContentTypeDraftMutationRequiredUnknownMetadataWithState(t *testing.T) {
	t.Parallel()

	state := contentTypeLifecycleTestModel()
	state.Metadata = NewTypedObject(ContentTypeMetadataValue{
		Annotations: jsontypes.NewNormalizedNull(),
		Taxonomy:    NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]](),
	})
	plan := state
	plan.Metadata = NewTypedObjectUnknown[ContentTypeMetadataValue]()

	assert.True(t, contentTypeDraftMutationRequired(NewTypedObjectUnknown[ContentTypeMetadataValue](), plan, state))
}

func contentTypeLifecycleTestModel() ContentTypeModel {
	return ContentTypeModel{
		IDIdentityModel:  NewIDIdentityModelFromMultipartID("space", "environment", "content-type"),
		SpaceID:          types.StringValue("space"),
		EnvironmentID:    types.StringValue("environment"),
		ContentTypeID:    types.StringValue("content-type"),
		Name:             types.StringValue("Test"),
		Description:      types.StringValue("Description"),
		DisplayField:     types.StringValue("name"),
		PublishedVersion: types.Int64Value(1),
		Fields:           NewTypedList([]TypedObject[ContentTypeFieldValue]{}),
		Metadata:         NewTypedObjectNull[ContentTypeMetadataValue](),
		Timeouts:         TimeoutsNull(),
	}
}

func contentTypeLifecycleJSONFields(t *testing.T, defaultValue, validation jsontypes.Normalized) TypedList[TypedObject[ContentTypeFieldValue]] {
	t.Helper()
	rules, diags := NewValidationsListFromResponse(t.Context(), path.Root("validations"), []jx.Raw{jx.Raw(validation.ValueString())})
	require.Empty(t, diags)

	return NewTypedList([]TypedObject[ContentTypeFieldValue]{
		NewTypedObject(ContentTypeFieldValue{
			ID:               types.StringValue("value"),
			Name:             types.StringValue("Value"),
			FieldType:        types.StringValue("Object"),
			LinkType:         types.StringNull(),
			Disabled:         types.BoolValue(false),
			Omitted:          types.BoolValue(false),
			Required:         types.BoolValue(false),
			DefaultValue:     defaultValue,
			Items:            NewTypedObjectNull[ContentTypeFieldItemsValue](),
			Localized:        types.BoolValue(false),
			Validations:      rules,
			AllowedResources: NewTypedListNull[TypedObject[ContentTypeFieldAllowedResourceItemValue]](),
		}),
	})
}

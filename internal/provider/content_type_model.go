package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ContentTypeIdentityModel struct {
	SpaceID       types.String `tfsdk:"space_id"`
	EnvironmentID types.String `tfsdk:"environment_id"`
	ContentTypeID types.String `tfsdk:"content_type_id"`
}

func NewContentTypeIdentityModel(spaceID, environmentID, contentTypeID string) ContentTypeIdentityModel {
	return ContentTypeIdentityModel{
		SpaceID:       types.StringValue(spaceID),
		EnvironmentID: types.StringValue(environmentID),
		ContentTypeID: types.StringValue(contentTypeID),
	}
}

type ContentTypeModel struct {
	IDIdentityModel
	ContentTypeIdentityModel

	Name             types.String                                  `tfsdk:"name"`
	Description      types.String                                  `tfsdk:"description"`
	DisplayField     types.String                                  `tfsdk:"display_field"`
	ActivateOnWrite  types.Bool                                    `tfsdk:"activate_on_write"`
	Version          types.Int64                                   `tfsdk:"version"`
	PublishedVersion types.Int64                                   `tfsdk:"published_version"`
	Fields           TypedList[TypedObject[ContentTypeFieldValue]] `tfsdk:"fields"`
	Metadata         TypedObject[ContentTypeMetadataValue]         `tfsdk:"metadata"`

	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

// Omission preserves automatic activation for existing configurations and state.
func (m *ContentTypeModel) activationEnabled() bool {
	return !m.ActivateOnWrite.Equal(types.BoolValue(false))
}

type ContentTypeFieldValue struct {
	ID               types.String                                                     `tfsdk:"id"`
	Name             types.String                                                     `tfsdk:"name"`
	FieldType        types.String                                                     `tfsdk:"type"`
	LinkType         types.String                                                     `tfsdk:"link_type"`
	Disabled         types.Bool                                                       `tfsdk:"disabled"`
	Omitted          types.Bool                                                       `tfsdk:"omitted"`
	Required         types.Bool                                                       `tfsdk:"required"`
	DefaultValue     jsontypes.Normalized                                             `tfsdk:"default_value"`
	Items            TypedObject[ContentTypeFieldItemsValue]                          `tfsdk:"items"`
	Localized        types.Bool                                                       `tfsdk:"localized"`
	Validations      TypedList[jsontypes.Normalized]                                  `tfsdk:"validations"`
	AllowedResources TypedList[TypedObject[ContentTypeFieldAllowedResourceItemValue]] `tfsdk:"allowed_resources"`
}

type ContentTypeFieldItemsValue struct {
	ItemsType   types.String                    `tfsdk:"type"`
	LinkType    types.String                    `tfsdk:"link_type"`
	Validations TypedList[jsontypes.Normalized] `tfsdk:"validations"`
}

type ContentTypeFieldAllowedResourceItemValue struct {
	ContentfulEntry TypedObject[ContentTypeFieldAllowedResourceItemContentfulEntryValue] `tfsdk:"contentful_entry"`
	External        TypedObject[ContentTypeFieldAllowedResourceItemExternalValue]        `tfsdk:"external"`
}

type ContentTypeFieldAllowedResourceItemContentfulEntryValue struct {
	Source       types.String            `tfsdk:"source"`
	ContentTypes TypedList[types.String] `tfsdk:"content_types"`
}

type ContentTypeFieldAllowedResourceItemExternalValue struct {
	TypeID types.String `tfsdk:"type"`
}

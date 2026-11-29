package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ContentTypeResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Description: "Manages a Contentful Content Type. Terraform activates each draft it writes by default. Import and refresh do not activate drafts written outside Terraform.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Composite Terraform resource identifier in `space_id/environment_id/content_type_id` form.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"space_id": schema.StringAttribute{
				Description: "ID of the space containing the Content Type. Changing this value replaces the resource.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environment_id": schema.StringAttribute{
				Description: "ID of the environment containing the Content Type. Changing this value replaces the resource.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"content_type_id": schema.StringAttribute{
				Description: "ID to assign to the content type. An existing Content Type with the same ID must be imported before management. Changing this value replaces the resource.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the content type.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "Description of the content type.",
				Required:    true,
			},
			"display_field": schema.StringAttribute{
				Description: "Field ID to use as the display field for entries of this content type.",
				Required:    true,
			},
			"activate_on_write": schema.BoolAttribute{
				Description: "Activate the Content Type when this resource creates or updates a draft. Defaults to true. Set to false to save drafts for separate activation. Changing this setting alone leaves the remote Content Type untouched.",
				Optional:    true,
			},
			"version": schema.Int64Attribute{
				Computed: true, Description: "Contentful sys.version of the current Content Type.",
			},
			"published_version": schema.Int64Attribute{
				Description: "The Contentful version most recently activated, or null when the content type is not activated.",
				Computed:    true,
			},
			"fields": schema.ListNestedAttribute{
				Description: "List of fields that belong to this content type. Field IDs must be unique.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: ContentTypeFieldValue{}.SchemaAttributes(ctx),
					CustomType: NewTypedObjectNull[ContentTypeFieldValue]().CustomType(ctx),
				},
				CustomType: NewTypedListUnknown[TypedObject[ContentTypeFieldValue]]().CustomType(ctx),
				Required:   true,
				Validators: []validator.List{
					listvalidator.NoNullValues(),
				},
			},
			"metadata": schema.SingleNestedAttribute{
				Attributes:  ContentTypeMetadataValue{}.SchemaAttributes(ctx),
				CustomType:  NewTypedObjectNull[ContentTypeMetadataValue]().CustomType(ctx),
				Description: "Metadata for the content type. Omitting metadata removes annotations but preserves taxonomy items. To remove taxonomy items, set taxonomy to an empty list.",
				Optional:    true,
				Computed:    true,
			},
			"timeouts": timeouts.Attributes(ctx, crudTimeoutOptions()),
		},
	}
}

func (v ContentTypeFieldAllowedResourceItemContentfulEntryValue) SchemaAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"source": schema.StringAttribute{
			Description: "The source for allowed Contentful entry resources.",
			Required:    true,
		},
		"content_types": schema.ListAttribute{
			Description: "List of content type IDs that are allowed to be linked.",
			ElementType: types.StringType,
			CustomType:  NewTypedListNull[types.String]().CustomType(ctx),
			Required:    true,
			Validators: []validator.List{
				listvalidator.NoNullValues(),
			},
		},
	}
}

func (v ContentTypeFieldAllowedResourceItemExternalValue) SchemaAttributes(_ context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"type": schema.StringAttribute{
			Description: "The type of external resource.",
			Required:    true,
		},
	}
}

//nolint:dupl
func (v ContentTypeFieldAllowedResourceItemValue) SchemaAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"contentful_entry": schema.SingleNestedAttribute{
			Description: "Configuration for allowing Contentful entry resources.",
			Attributes:  ContentTypeFieldAllowedResourceItemContentfulEntryValue{}.SchemaAttributes(ctx),
			CustomType:  NewTypedObjectNull[ContentTypeFieldAllowedResourceItemContentfulEntryValue]().CustomType(ctx),
			Optional:    true,
			Validators: []validator.Object{
				objectvalidator.ExactlyOneOf(
					path.MatchRelative().AtParent().AtName("contentful_entry"),
					path.MatchRelative().AtParent().AtName("external"),
				),
			},
		},
		"external": schema.SingleNestedAttribute{
			Description: "Configuration for allowing external resources.",
			Attributes:  ContentTypeFieldAllowedResourceItemExternalValue{}.SchemaAttributes(ctx),
			CustomType:  NewTypedObjectNull[ContentTypeFieldAllowedResourceItemExternalValue]().CustomType(ctx),
			Optional:    true,
			Validators: []validator.Object{
				objectvalidator.ExactlyOneOf(
					path.MatchRelative().AtParent().AtName("contentful_entry"),
					path.MatchRelative().AtParent().AtName("external"),
				),
			},
		},
	}
}

func (v ContentTypeFieldItemsValue) SchemaAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"type": schema.StringAttribute{
			Description: "The type of items in the array.",
			Required:    true,
		},
		"link_type": schema.StringAttribute{
			Description: "For arrays of Links, specifies the type of resource being linked to.",
			Optional:    true,
		},
		"validations": schema.ListAttribute{
			Description: "Contentful validation rules for each array item, encoded as one JSON object string per rule. For an array of Entry links, use `validations = [jsonencode({ linkContentType = [\"author\"] })]`. Supported rules depend on the item type. Omission defaults to an empty list of rules.",
			ElementType: jsontypes.NormalizedType{},
			CustomType:  NewTypedListNull[jsontypes.Normalized]().CustomType(ctx),
			Optional:    true,
			Computed:    true,
			Default:     listdefault.StaticValue(types.ListValueMust(jsontypes.NormalizedType{}, []attr.Value{})),
			Validators: []validator.List{
				listvalidator.NoNullValues(),
				listvalidator.ValueStringsAre(contentTypeJSONObjectValidator()),
			},
		},
	}
}

func (v ContentTypeFieldValue) SchemaAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Description: "The unique ID of this field within the content type.",
			Required:    true,
		},
		"name": schema.StringAttribute{
			Description: "The human-readable name of the field.",
			Required:    true,
		},
		"type": schema.StringAttribute{
			Description: "The field's data type.",
			Required:    true,
		},
		"link_type": schema.StringAttribute{
			Description: "Type of resource linked by a `Link` field: `Entry` or `Asset`. For an `Array` of links, set `items.link_type` instead.",
			Optional:    true,
		},
		"items": schema.SingleNestedAttribute{
			Description: "For Array fields, defines the type of items in the array.",
			Attributes:  ContentTypeFieldItemsValue{}.SchemaAttributes(ctx),
			CustomType:  NewTypedObjectNull[ContentTypeFieldItemsValue]().CustomType(ctx),
			Optional:    true,
		},
		"default_value": schema.StringAttribute{
			Description: "JSON-encoded object mapping locale codes to default field values, for example `jsonencode({ \"en-US\" = \"Untitled\" })` for a Symbol field. Contentful applies defaults to omitted values when an Entry is created; changing a default does not rewrite existing Entries. For a non-localized field, use the environment's default locale. Omission configures no default.",
			CustomType:  jsontypes.NormalizedType{},
			Validators:  []validator.String{contentTypeJSONObjectValidator()},
			Optional:    true,
		},
		"localized": schema.BoolAttribute{
			Description: "Whether the field can have different values for different locales.",
			Required:    true,
		},
		"disabled": schema.BoolAttribute{
			Description: "Whether the field is hidden in the entry editor. Editors can still reveal and edit a hidden field; use role permissions to restrict editing. Defaults to `false`. See [Contentful field visibility](https://www.contentful.com/developers/changelog/hidden-entry-editor-fields/).",
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(false),
		},
		"omitted": schema.BoolAttribute{
			Description: "Whether the field is omitted from Content Delivery and Preview API responses. Defaults to `false`. Before removing a field from an activated content type, set `omitted = true` and apply, then remove the field in a later apply.",
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(false),
		},
		"required": schema.BoolAttribute{
			Description: "Whether an Entry must have a value for this field before it can be published.",
			Required:    true,
		},
		"validations": schema.ListAttribute{
			Description: "Contentful validation rules for this field, encoded as one JSON object string per rule, for example `validations = [jsonencode({ size = { min = 1 } })]` for a Symbol field. Supported rules depend on the field type. Omission defaults to an empty list of rules.",
			ElementType: jsontypes.NormalizedType{},
			CustomType:  NewTypedListNull[jsontypes.Normalized]().CustomType(ctx),
			Optional:    true,
			Computed:    true,
			Default:     listdefault.StaticValue(types.ListValueMust(jsontypes.NormalizedType{}, []attr.Value{})),
			Validators: []validator.List{
				listvalidator.NoNullValues(),
				listvalidator.ValueStringsAre(contentTypeJSONObjectValidator()),
			},
		},
		"allowed_resources": schema.ListNestedAttribute{
			Description: "Allowed resources for Resource Link fields. Each item must configure exactly one of `contentful_entry` or `external`.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: ContentTypeFieldAllowedResourceItemValue{}.SchemaAttributes(ctx),
				CustomType: NewTypedObjectNull[ContentTypeFieldAllowedResourceItemValue]().CustomType(ctx),
			},
			CustomType: NewTypedListNull[TypedObject[ContentTypeFieldAllowedResourceItemValue]]().CustomType(ctx),
			Optional:   true,
			Validators: []validator.List{
				listvalidator.NoNullValues(),
			},
		},
	}
}

func (v ContentTypeMetadataTaxonomyItemConceptSchemeValue) SchemaAttributes(_ context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Description: "ID of the taxonomy concept scheme.",
			Required:    true,
		},
		"required": schema.BoolAttribute{
			Description: "Whether this taxonomy concept scheme is required. Defaults to `false`.",
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(false),
		},
	}
}

func (v ContentTypeMetadataTaxonomyItemConceptValue) SchemaAttributes(_ context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Description: "ID of the taxonomy concept.",
			Required:    true,
		},
		"required": schema.BoolAttribute{
			Description: "Whether this taxonomy concept is required. Defaults to `false`.",
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(false),
		},
	}
}

//nolint:dupl
func (v ContentTypeMetadataTaxonomyItemValue) SchemaAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"taxonomy_concept": schema.SingleNestedAttribute{
			Description: "A specific taxonomy concept to associate with this content type.",
			Attributes:  ContentTypeMetadataTaxonomyItemConceptValue{}.SchemaAttributes(ctx),
			CustomType:  NewTypedObjectNull[ContentTypeMetadataTaxonomyItemConceptValue]().CustomType(ctx),
			Optional:    true,
			Validators: []validator.Object{
				objectvalidator.ExactlyOneOf(
					path.MatchRelative().AtParent().AtName("taxonomy_concept"),
					path.MatchRelative().AtParent().AtName("taxonomy_concept_scheme"),
				),
			},
		},
		"taxonomy_concept_scheme": schema.SingleNestedAttribute{
			Description: "A taxonomy concept scheme to associate with this content type.",
			Attributes:  ContentTypeMetadataTaxonomyItemConceptSchemeValue{}.SchemaAttributes(ctx),
			CustomType:  NewTypedObjectNull[ContentTypeMetadataTaxonomyItemConceptSchemeValue]().CustomType(ctx),
			Optional:    true,
			Validators: []validator.Object{
				objectvalidator.ExactlyOneOf(
					path.MatchRelative().AtParent().AtName("taxonomy_concept"),
					path.MatchRelative().AtParent().AtName("taxonomy_concept_scheme"),
				),
			},
		},
	}
}

func (v ContentTypeMetadataValue) SchemaAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"annotations": schema.StringAttribute{
			CustomType:  jsontypes.NormalizedType{},
			Description: "Contentful annotations for this content type, encoded as a JSON object string using `jsonencode(...)`.",
			Optional:    true,
			Validators: []validator.String{
				stringvalidator.AtLeastOneOf(
					path.MatchRelative().AtParent().AtName("annotations"),
					path.MatchRelative().AtParent().AtName("taxonomy"),
				),
			},
		},
		"taxonomy": schema.ListNestedAttribute{
			NestedObject: schema.NestedAttributeObject{
				Attributes: ContentTypeMetadataTaxonomyItemValue{}.SchemaAttributes(ctx),
				CustomType: NewTypedObjectNull[ContentTypeMetadataTaxonomyItemValue]().CustomType(ctx),
			},
			CustomType:  NewTypedListNull[TypedObject[ContentTypeMetadataTaxonomyItemValue]]().CustomType(ctx),
			Description: "Taxonomy concepts and concept schemes associated with this content type. Each item must configure exactly one of `taxonomy_concept` or `taxonomy_concept_scheme`. Omission preserves existing taxonomy items; an empty list removes them.",
			Optional:    true,
			Computed:    true,
			Validators: []validator.List{
				listvalidator.NoNullValues(),
				listvalidator.AtLeastOneOf(
					path.MatchRelative().AtParent().AtName("annotations"),
					path.MatchRelative().AtParent().AtName("taxonomy"),
				),
			},
		},
	}
}

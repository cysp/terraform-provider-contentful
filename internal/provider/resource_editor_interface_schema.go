package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

func EditorInterfaceResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Version:     1,
		Description: "Configures a Content Type's entry editor tabs, field controls, layout, and sidebar. Import an existing modified interface before managing it. Destroying this resource removes Terraform management without deleting or resetting the remote Editor Interface.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Composite Terraform resource identifier in `space_id/environment_id/content_type_id` form.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"space_id": schema.StringAttribute{
				Description: "ID of the space containing the Editor Interface. Changing this value replaces the resource.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environment_id": schema.StringAttribute{
				Description: "ID of the environment containing the Editor Interface. Changing this value replaces the resource.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"content_type_id": schema.StringAttribute{
				Description: "ID of the Content Type to configure. Changing this value replaces the resource.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"editor_layout": schema.ListNestedAttribute{
				Description: "Ordered layout groups in the editor. Each top-level item is a group; each group may contain fields and one level of nested groups. Group IDs must be unique throughout the layout.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: EditorInterfaceEditorLayoutItemValue{}.SchemaAttributes(ctx),
					CustomType: NewTypedObjectNull[EditorInterfaceEditorLayoutItemValue]().CustomType(ctx),
				},
				CustomType: TypedList[TypedObject[EditorInterfaceEditorLayoutItemValue]]{}.CustomType(ctx),
				Optional:   true,
				Validators: []validator.List{
					listvalidator.NoNullValues(),
				},
			},
			"controls": schema.ListNestedAttribute{
				Description: "Field-level controls that specify which widget to use for editing each field.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: EditorInterfaceControlValue{}.SchemaAttributes(ctx),
					CustomType: NewTypedObjectNull[EditorInterfaceControlValue]().CustomType(ctx),
				},
				CustomType: TypedList[TypedObject[EditorInterfaceControlValue]]{}.CustomType(ctx),
				Optional:   true,
				Validators: []validator.List{
					listvalidator.NoNullValues(),
				},
			},
			"group_controls": schema.ListNestedAttribute{
				Description: "Group-level controls that specify widgets for field groups.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: EditorInterfaceGroupControlValue{}.SchemaAttributes(ctx),
					CustomType: NewTypedObjectNull[EditorInterfaceGroupControlValue]().CustomType(ctx),
				},
				CustomType: TypedList[TypedObject[EditorInterfaceGroupControlValue]]{}.CustomType(ctx),
				Optional:   true,
				Validators: []validator.List{
					listvalidator.NoNullValues(),
				},
			},
			"editors": schema.ListNestedAttribute{
				Description: "Ordered entry editor tabs. Configure 1 to 10 tabs. By default, omitting `editors` restores Contentful's default tabs on update. `widget_namespace` and `widget_id` each accept 1 to 64 ASCII letters, digits, hyphens, underscores or periods.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: editorInterfaceEditorSchemaAttributes(),
					CustomType: NewTypedObjectNull[EditorInterfaceWidgetValue]().CustomType(ctx),
				},
				CustomType: TypedList[TypedObject[EditorInterfaceWidgetValue]]{}.CustomType(ctx),
				Optional:   true,
				Validators: []validator.List{
					listvalidator.NoNullValues(),
				},
			},
			"sidebar": schema.ListNestedAttribute{
				Description: "Configuration for sidebar widgets in the editor.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: editorInterfaceSidebarSchemaAttributes(),
					CustomType: NewTypedObjectNull[EditorInterfaceWidgetValue]().CustomType(ctx),
				},
				CustomType: TypedList[TypedObject[EditorInterfaceWidgetValue]]{}.CustomType(ctx),
				Optional:   true,
				Validators: []validator.List{
					listvalidator.NoNullValues(),
				},
			},
			"timeouts": timeouts.Attributes(ctx, resourceTimeoutOptions(timeouts.Opts{Create: true, Read: true, Update: true})),
		},
	}
}

func (v EditorInterfaceControlValue) SchemaAttributes(_ context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"field_id": schema.StringAttribute{
			Description: "ID of the field this control configures.",
			Required:    true,
		},
		"widget_namespace": schema.StringAttribute{
			Description: "Namespace of the widget (e.g., 'builtin', 'extension', 'app').",
			Optional:    true,
		},
		"widget_id": schema.StringAttribute{
			Description: "ID of the widget to use for this field.",
			Optional:    true,
		},
		"settings": schema.StringAttribute{
			Description: "Widget settings encoded as a JSON object with `jsonencode(...)`. Supported settings depend on the widget.",
			Validators:  []validator.String{editorInterfaceSettingsValidator()},
			CustomType:  jsontypes.NormalizedType{},
			Optional:    true,
		},
	}
}

func (v EditorInterfaceLayoutFieldValue) SchemaAttributes(_ context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"field_id": schema.StringAttribute{
			Description: "ID of the field to include in this group item.",
			Required:    true,
		},
	}
}

func (v EditorInterfaceEditorLayoutItemGroupItemGroupItemValue) SchemaAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"field": schema.SingleNestedAttribute{
			Description: "Field configuration for this nested group item.",
			Attributes:  EditorInterfaceLayoutFieldValue{}.SchemaAttributes(ctx),
			CustomType:  NewTypedObjectNull[EditorInterfaceLayoutFieldValue]().CustomType(ctx),
			Required:    true,
		},
	}
}

func (v EditorInterfaceEditorLayoutItemGroupItemGroupValue) SchemaAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"group_id": schema.StringAttribute{
			Description: "ID of the nested group.",
			Required:    true,
		},
		"name": schema.StringAttribute{
			Description: "Name of the nested group.",
			Required:    true,
		},
		"items": schema.ListNestedAttribute{
			Description: "Items within this nested group.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: EditorInterfaceEditorLayoutItemGroupItemGroupItemValue{}.SchemaAttributes(ctx),
				CustomType: NewTypedObjectNull[EditorInterfaceEditorLayoutItemGroupItemGroupItemValue]().CustomType(ctx),
			},
			CustomType: NewTypedListNull[TypedObject[EditorInterfaceEditorLayoutItemGroupItemGroupItemValue]]().CustomType(ctx),
			Required:   true,
			Validators: []validator.List{
				listvalidator.NoNullValues(),
			},
		},
	}
}

//nolint:dupl
func (v EditorInterfaceEditorLayoutItemGroupItemValue) SchemaAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"field": schema.SingleNestedAttribute{
			Description: "Field to include in this group item.",
			Attributes:  EditorInterfaceLayoutFieldValue{}.SchemaAttributes(ctx),
			CustomType:  NewTypedObjectNull[EditorInterfaceLayoutFieldValue]().CustomType(ctx),
			Optional:    true,
			Validators: []validator.Object{
				objectvalidator.ExactlyOneOf(
					path.MatchRelative().AtParent().AtName("field"),
					path.MatchRelative().AtParent().AtName("group"),
				),
			},
		},
		"group": schema.SingleNestedAttribute{
			Description: "Nested group within this group item.",
			Attributes:  EditorInterfaceEditorLayoutItemGroupItemGroupValue{}.SchemaAttributes(ctx),
			CustomType:  NewTypedObjectNull[EditorInterfaceEditorLayoutItemGroupItemGroupValue]().CustomType(ctx),
			Optional:    true,
			Validators: []validator.Object{
				objectvalidator.ExactlyOneOf(
					path.MatchRelative().AtParent().AtName("field"),
					path.MatchRelative().AtParent().AtName("group"),
				),
			},
		},
	}
}

func (v EditorInterfaceEditorLayoutItemGroupValue) SchemaAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"group_id": schema.StringAttribute{
			Description: "ID of the layout group.",
			Required:    true,
		},
		"name": schema.StringAttribute{
			Description: "Name of the layout group.",
			Required:    true,
		},
		"items": schema.ListNestedAttribute{
			Description: "Ordered fields and nested groups in this layout group. Each item must configure exactly one of `field` or `group`.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: EditorInterfaceEditorLayoutItemGroupItemValue{}.SchemaAttributes(ctx),
				CustomType: NewTypedObjectNull[EditorInterfaceEditorLayoutItemGroupItemValue]().CustomType(ctx),
			},
			CustomType: NewTypedListNull[TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]]().CustomType(ctx),
			Required:   true,
			Validators: []validator.List{
				listvalidator.NoNullValues(),
			},
		},
	}
}

func (v EditorInterfaceEditorLayoutItemValue) SchemaAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"group": schema.SingleNestedAttribute{
			Description: "Group definition for this editor layout item.",
			Attributes:  EditorInterfaceEditorLayoutItemGroupValue{}.SchemaAttributes(ctx),
			CustomType:  NewTypedObjectNull[EditorInterfaceEditorLayoutItemGroupValue]().CustomType(ctx),
			Required:    true,
		},
	}
}

func (v EditorInterfaceGroupControlValue) SchemaAttributes(_ context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"group_id": schema.StringAttribute{
			Description: "ID of the group this control configures.",
			Required:    true,
		},
		"widget_namespace": schema.StringAttribute{
			Description: "Namespace of the widget.",
			Optional:    true,
		},
		"widget_id": schema.StringAttribute{
			Description: "ID of the widget to use for this group. Built-in top-level groups use `topLevelTab`; nested groups use `fieldset`.",
			Optional:    true,
		},
		"settings": schema.StringAttribute{
			Description: "Widget settings encoded as a JSON object with `jsonencode(...)`. Supported settings depend on the widget.",
			Validators:  []validator.String{editorInterfaceSettingsValidator()},
			CustomType:  jsontypes.NormalizedType{},
			Optional:    true,
		},
	}
}

func editorInterfaceSidebarSchemaAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"widget_namespace": schema.StringAttribute{
			Description: "Namespace of the sidebar widget.",
			Required:    true,
		},
		"widget_id": schema.StringAttribute{
			Description: "ID of the sidebar widget.",
			Required:    true,
		},
		"settings": schema.StringAttribute{
			Description: "Widget settings encoded as a JSON object with `jsonencode(...)`. Supported settings depend on the widget.",
			Validators:  []validator.String{editorInterfaceSettingsValidator()},
			CustomType:  jsontypes.NormalizedType{},
			Optional:    true,
		},
		"disabled": schema.BoolAttribute{
			Description: "Whether this sidebar widget is disabled. Defaults to `false`.",
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(false),
		},
	}
}

func editorInterfaceEditorSchemaAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"widget_namespace": schema.StringAttribute{
			Description: "Editor namespace. Built-in editors use `editor-builtin`. Apps and UI extensions use `app` and `extension`, respectively.",
			Required:    true,
		},
		"widget_id": schema.StringAttribute{
			Description: "Editor widget ID, App Definition ID or UI Extension ID. Built-in IDs include `default-editor`, `reference-tree` and `tags-editor`.",
			Required:    true,
		},
		"settings": schema.StringAttribute{
			Description: "Editor settings encoded with `jsonencode(...)`. Supply an object with string, number or boolean values.",
			CustomType:  jsontypes.NormalizedType{},
			Optional:    true,
		},
		"disabled": schema.BoolAttribute{
			Description: "Whether to disable this editor tab. An omitted value is preserved separately from explicit `false`.",
			Optional:    true,
		},
	}
}

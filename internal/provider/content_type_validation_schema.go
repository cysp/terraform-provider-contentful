package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// The same member definitions drive the resource and discovery schemas and both
// directions of wire conversion. Object keys use Terraform names in state.
type validationShape struct {
	description string
	scalar      attr.Type
	members     map[string]validationShape
	element     *validationShape
	wire        string
	jsonValue   bool
}

func validationObject(description string, members map[string]validationShape) validationShape {
	return validationShape{description: description, members: members}
}

func validationList(description string, element validationShape) validationShape {
	return validationShape{description: description, element: &element}
}

func validationString(description string) validationShape {
	return validationShape{description: description, scalar: types.StringType}
}

func validationNumber(description string) validationShape {
	return validationShape{description: description, scalar: types.NumberType}
}

func validationJSON(description string) validationShape {
	return validationShape{description: description, scalar: jsontypes.NormalizedType{}, jsonValue: true}
}

func (s validationShape) named(name string) validationShape {
	s.wire = name

	return s
}

func nativeValidationShape() validationShape {
	message := validationString("Custom validation error message.")
	bounds := func(description string) validationShape {
		return validationObject(description, map[string]validationShape{
			"min": validationNumber("Inclusive lower bound."),
			"max": validationNumber("Inclusive upper bound."),
		})
	}
	regex := func(description string) validationShape {
		return validationObject(description, map[string]validationShape{
			"pattern": validationString("Regular expression pattern."),
			"flags":   validationString("Optional Contentful regular expression flags."),
		})
	}
	choice := validationObject("One predefined value. Set string or number. An empty object represents a JSON null choice.", map[string]validationShape{
		"string": validationString("String choice."),
		"number": validationNumber("Numeric choice."),
	})
	ids := validationList("Ordered content type IDs.", validationString("Content type ID.")).named("linkContentType")
	scalarID := validationString("One content type ID stored in scalar form.").named("linkContentType")
	nodeRules := validationList("Ordered rules for this Rich Text node.", validationObject("One node rule and its optional message.", map[string]validationShape{
		"size":                     bounds("Minimum or maximum occurrences of this node."),
		"link_content_type":        ids,
		"link_content_type_scalar": scalarID,
		"message":                  message,
		"message_json":             validationJSON("Non-string JSON message preserved by Contentful for a node rule.").named("message"),
	}))
	descriptor := validationObject("Allowed resource descriptor.", map[string]validationShape{
		"type":          validationString("Contentful:Entry or an external resource type ID."),
		"source":        validationString("Contentful source CRN."),
		"content_types": validationList("Content type IDs for a Contentful source.", validationString("Content type ID.")).named("contentTypes"),
	})
	resourceNode := validationObject("Cross-space Rich Text node configuration.", map[string]validationShape{
		"validations":       nodeRules,
		"allowed_resources": validationList("Allowed resource sources for this node.", descriptor).named("allowedResources"),
	})
	nodes := map[string]validationShape{}

	for name := range strings.FieldsSeq("document paragraph text heading-1 heading-2 heading-3 heading-4 heading-5 heading-6 ordered-list unordered-list list-item hr quote blockquote table table-row table-cell table-header-cell hyperlink entry-hyperlink asset-hyperlink embedded-entry-inline embedded-entry-block embedded-asset-block resource-hyperlink embedded-resource-inline embedded-resource-block") {
		node := nodeRules
		if isResourceNode(name) {
			node = resourceNode
		}

		nodes[strings.ReplaceAll(name, "-", "_")] = node.named(name)
	}

	return validationObject("Exactly one validation selector and an optional message.", map[string]validationShape{
		"message":         message,
		"size":            bounds("Minimum or maximum size, in whole units. Counts characters on text, items on an Array and properties on an Object."),
		"range":           bounds("Inclusive numeric range for an Integer or Number."),
		"unique":          {description: "Require unique field values at publication.", scalar: types.BoolType},
		"in":              validationList("Ordered predefined choices. Each element preserves its primitive type.", choice).named("in"),
		"regexp":          regex("Require text to match this regular expression."),
		"prohibit_regexp": regex("Reject text matching this regular expression.").named("prohibitRegexp"),
		"date_range": validationObject("Inclusive Contentful date bounds. Use the number alternative for a numeric wire bound.", map[string]validationShape{
			"min":         validationString("Earliest date or timestamp."),
			"max":         validationString("Latest date or timestamp."),
			"min_number":  validationNumber("Numeric minimum.").named("min"),
			"max_number":  validationNumber("Numeric maximum.").named("max"),
			"before_json": validationJSON("Legacy before companion, encoded as JSON.").named("before"),
			"after_json":  validationJSON("Legacy after companion, encoded as JSON.").named("after"),
		}).named("dateRange"),
		"link_content_type":          ids,
		"link_content_type_scalar":   scalarID,
		"link_mimetype_group":        validationList("Ordered MIME group names.", validationString("MIME group.")).named("linkMimetypeGroup"),
		"link_mimetype_group_scalar": validationString("MIME group stored in scalar form.").named("linkMimetypeGroup"),
		"asset_file_size":            bounds("Minimum or maximum asset file size in bytes.").named("assetFileSize"),
		"asset_image_dimensions": validationObject("Pixel limits on the width and/or height.", map[string]validationShape{
			"width":  bounds("Minimum or maximum image width in pixels."),
			"height": bounds("Minimum or maximum image height in pixels."),
		}).named("assetImageDimensions"),
		"enabled_marks":      validationList("Enabled Rich Text mark names, in order.", validationString("Mark name.")).named("enabledMarks"),
		"enabled_node_types": validationList("Enabled Rich Text node type names, in order.", validationString("Node type.")).named("enabledNodeTypes"),
		"nodes":              validationObject("Per-node Rich Text rules. Resource nodes carry their own allowed resources.", nodes),
	})
}

//nolint:gochecknoglobals // Immutable schema shared by decoding and projection.
var ruleShape = nativeValidationShape()

//nolint:gochecknoglobals // Derived once from the immutable rule definition.
var ruleObjectType = ruleShape.attributeType().(basetypes.ObjectType) //nolint:forcetypeassert // The root definition is an object.

//nolint:ireturn
func (s validationShape) attributeType() attr.Type {
	if s.members != nil {
		members := make(map[string]attr.Type, len(s.members))
		for name, child := range s.members {
			members[name] = child.attributeType()
		}

		return types.ObjectType{AttrTypes: members}
	}

	if s.element != nil {
		return types.ListType{ElemType: s.element.attributeType()}
	}

	return s.scalar
}

func (s validationShape) attributes(computed bool) map[string]schema.Attribute {
	attrs := make(map[string]schema.Attribute, len(s.members))
	for name, child := range s.members {
		attrs[name] = child.attribute(computed)
	}

	return attrs
}

//nolint:ireturn
func (s validationShape) attribute(computed bool) schema.Attribute {
	switch {
	case s.members != nil:
		return schema.SingleNestedAttribute{Description: s.description, Optional: !computed, Computed: computed, Attributes: s.attributes(computed)}
	case s.element != nil && s.element.members != nil:
		return schema.ListNestedAttribute{Validators: []validator.List{listvalidator.NoNullValues()}, Description: s.description, Optional: !computed, Computed: computed, NestedObject: schema.NestedAttributeObject{Attributes: s.element.attributes(computed)}}
	case s.element != nil:
		return schema.ListAttribute{Validators: []validator.List{listvalidator.NoNullValues()}, Description: s.description, Optional: !computed, Computed: computed, ElementType: s.element.scalar}
	case s.scalar == types.NumberType:
		return schema.NumberAttribute{Description: s.description, Optional: !computed, Computed: computed}
	case s.scalar == types.BoolType:
		return schema.BoolAttribute{Description: s.description, Optional: !computed, Computed: computed}
	case s.jsonValue:
		return schema.StringAttribute{Description: s.description, Optional: !computed, Computed: computed, CustomType: jsontypes.NormalizedType{}}
	default:
		return schema.StringAttribute{Description: s.description, Optional: !computed, Computed: computed}
	}
}

func contentTypeValidationsAttribute(ctx context.Context, computed bool) schema.ListNestedAttribute {
	result := schema.ListNestedAttribute{
		Description: "Ordered Contentful validation rules. Each object selects one rule and can include a message. Repeated selectors retain their own messages.", Computed: true, Optional: !computed,
		CustomType:   NewTypedListNull[ContentTypeValidation]().CustomType(ctx),
		NestedObject: schema.NestedAttributeObject{CustomType: contentTypeValidationType{ruleObjectType}, Attributes: ruleShape.attributes(computed)},
	}
	if !computed {
		result.Validators = []validator.List{listvalidator.NoNullValues()}
		result.Default = listdefault.StaticValue(types.ListValueMust(contentTypeValidationType{ruleObjectType}, []attr.Value{}))
	}

	return result
}

package rules

import (
	"maps"
	"math/big"
	"slices"

	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
)

// Check the provided members before Terraform converts a wider object to the
// declared type. Map keys belong to the user; their values still have a type.
func (p position) checkTerraform(shape projection) {
	want := shape.typ
	if want == cty.DynamicPseudoType || want == cty.NilType {
		return
	}

	switch p.data.(type) {
	case unknown, encodedRule:
		return
	}

	if shape.site == validationElement && p.checkRepresentation(want) {
		return
	}

	if p.data == nil {
		return
	}

	switch data := p.data.(type) {
	case object:
		if want.IsMapType() || want.IsObjectType() {
			p.checkObjectMembers(data, shape)

			return
		}
	case array:
		if want.IsListType() || want.IsSetType() || want.IsTupleType() && want.Length() == len(data) {
			for i, val := range data {
				p.index(i, val).checkTerraform(shape.element(i))
			}

			return
		}
	default:
		if convertiblePrimitive(data, want) {
			return
		}
	}

	p.report("cannot be converted to " + want.FriendlyName() + " in the installed Contentful provider schema")
}

func (p position) checkObjectMembers(data object, shape projection) {
	want := shape.typ

	for key, val := range data {
		member := p.child(key, val)
		if want.IsObjectType() && !want.HasAttribute(key) {
			member.unsupported(key, slices.Sorted(maps.Keys(want.AttributeTypes())), "installed Contentful provider schema")
		} else {
			attribute := shape.member(key)
			member.checkTerraform(attribute)

			if shape.site == validationElement && want.IsObjectType() {
				member.checkNativeValues(key, attribute.typ)
			}
		}
	}
}

// Only check selectors declared with a recognized representation by this provider.
func (p position) checkNativeValues(key string, typ cty.Type) {
	if p.data == nil {
		return // Optional native selectors can be unset.
	}

	switch key {
	case "enabled_marks", "enabled_node_types", "link_mimetype_group":
		if (typ.IsListType() || typ.IsSetType()) && typ.ElementType() == cty.String {
			names := p.names(key)

			items, _ := p.data.(array)
			for i, item := range items {
				p.index(i, item).checkName(names)
			}
		}
	case "link_mimetype_group_scalar":
		if typ == cty.String {
			p.checkName(p.names(key))
		}
	case "regexp", "prohibit_regexp":
		if typ.IsObjectType() && typ.HasAttribute("flags") && typ.AttributeType("flags") == cty.String {
			members, _ := p.data.(object)
			p.child("flags", members["flags"]).checkFlags()
		}
	}
}

// Both provider representations require each rule element to be non-null.
func (p position) checkRepresentation(want cty.Type) bool {
	switch {
	case p.data == nil && (want == cty.String || want.IsObjectType()):
		p.expect("an object")
	case want == cty.String:
		p.report("requires a JSON string containing a validation object; use jsonencode for an object expression")
	case want.IsObjectType():
		if _, ok := p.data.(object); ok {
			return false
		}

		p.report("requires a native Terraform validation object; supply the object directly")
	default:
		return false
	}

	return true
}

func convertiblePrimitive(data any, want cty.Type) bool {
	var val cty.Value

	switch v := data.(type) {
	case string:
		val = cty.StringVal(v)
	case bool:
		val = cty.BoolVal(v)
	case *big.Float:
		val = cty.NumberVal(v)
	default:
		return false
	}

	_, err := convert.Convert(val, want)

	return err == nil
}

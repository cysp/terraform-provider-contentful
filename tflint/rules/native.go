package rules

import (
	"maps"
	"slices"

	"github.com/zclconf/go-cty/cty"
)

// Terraform can discard extra object members during conversion to the provider's
// type. Inspect the source members before that conversion. A map admits arbitrary
// keys, although its elements can themselves have a closed object type.
func (p position) checkNativeKeys(want cty.Type) {
	switch data := p.data.(type) {
	case object:
		for key, val := range data {
			member := p.child(key, val)

			switch {
			case want.IsMapType():
				member.checkNativeKeys(want.ElementType())
			case want.IsObjectType():
				if want.HasAttribute(key) {
					member.checkNativeKeys(want.AttributeType(key))
				} else {
					member.unsupported(key, slices.Sorted(maps.Keys(want.AttributeTypes())), "native Terraform validation schema")
				}
			}
		}
	case array:
		if want.IsListType() || want.IsSetType() {
			for i, val := range data {
				p.index(i, val).checkNativeKeys(want.ElementType())
			}
		}
	}
}

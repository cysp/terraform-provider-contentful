package terraformpluginframeworkreflection

import (
	"context"
	"fmt"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

func SetAttributeValues(_ context.Context, value any, attributes map[string]attr.Value) diag.Diagnostics {
	diags := diag.Diagnostics{}

	typ := reflect.TypeOf(value)
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}

	val := reflect.ValueOf(value)
	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}

	attributeKeysRemaining := map[string]struct{}{}
	for key := range attributes {
		attributeKeysRemaining[key] = struct{}{}
	}

	for field := range typ.Fields() {
		if !field.IsExported() {
			continue
		}

		tag := field.Tag.Get("tfsdk")
		if tag == "" {
			continue
		}

		delete(attributeKeysRemaining, tag)

		if !reflect.PointerTo(field.Type).Implements(reflect.TypeFor[attr.Value]()) {
			diags.AddAttributeError(path.Root(tag), "invalid data", fmt.Sprintf("expected field of type attr.Value, got %s", field.Type))

			continue
		}

		fieldValue := reflect.Indirect(reflect.ValueOf(attributes[tag]))
		if !fieldValue.IsValid() {
			diags.AddAttributeError(path.Root(tag), "invalid data", "attribute missing: "+tag)

			continue
		}

		if !fieldValue.Type().AssignableTo(field.Type) {
			diags.AddAttributeError(path.Root(tag), "invalid data", fmt.Sprintf("expected object of type %s, got %s", field.Type, fieldValue.Type()))

			continue
		}

		val.FieldByIndex(field.Index).Set(fieldValue)
	}

	for key := range attributeKeysRemaining {
		diags.AddAttributeError(path.Root(key), "invalid data", "unknown attribute: "+key)
	}

	return diags
}

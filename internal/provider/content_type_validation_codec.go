package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func (s validationShape) wireName(name string) string {
	if s.wire != "" {
		return s.wire
	}
	return name
}

func readValidationJSON(raw string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("decoding JSON: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("unexpected input after JSON value")
	} //nolint:err113
	return value, nil
}

// Decode response and legacy state independently of write applicability. Only
// members represented by the schema can enter state for a later full-field PUT.
func (s validationShape) fromWire(value any, p path.Path, diags *diag.Diagnostics) any {
	switch {
	case s.jsonValue:
		b, err := json.Marshal(value)
		if err != nil {
			diags.AddAttributeError(p, "Invalid validation JSON", err.Error())
		}
		return string(b)
	case s.members != nil:
		obj, ok := value.(map[string]any)
		if !ok {
			break
		}
		result := map[string]any{}
		for _, wire := range slices.Sorted(maps.Keys(obj)) {
			v := obj[wire]
			matched := false
			for _, name := range slices.Sorted(maps.Keys(s.members)) {
				child := s.members[name]
				if child.wireName(name) != wire {
					continue
				}
				// Disambiguate the scalar/list link, string/number date and node message alternatives.
				if !child.accepts(v) {
					continue
				}
				matched = true
				if name == "in" {
					list, ok := v.([]any)
					if !ok {
						break
					}
					choices := make([]any, len(list))
					for i, item := range list {
						choice := map[string]any{}
						switch item.(type) {
						case nil:
						case string:
							choice["string"] = item
						case json.Number:
							choice["number"] = item
						default:
							diags.AddAttributeError(p.AtName(name).AtListIndex(i), "Unrepresentable predefined choice", "Expected a string, number or null.")
						}
						choices[i] = choice
					}
					result[name] = choices
				} else if v != nil || child.jsonValue {
					result[name] = child.fromWire(v, p.AtName(name), diags)
				}
				break
			}
			if !matched {
				diags.AddAttributeError(p, "Unrepresentable Content Type validation", fmt.Sprintf("The CMA member %q or its value cannot be represented at %s. Use a provider version that supports this rule before managing the Content Type.", wire, p))
			}
		}
		return result
	case s.element != nil:
		list, ok := value.([]any)
		if !ok {
			break
		}
		result := make([]any, len(list))
		for i, v := range list {
			if v != nil {
				result[i] = s.element.fromWire(v, p.AtListIndex(i), diags)
			}
		}
		return result
	case s.accepts(value):
		return value
	}
	diags.AddAttributeError(p, "Unrepresentable Content Type validation", fmt.Sprintf("Unexpected CMA value of type %T at %s.", value, p))
	return nil
}

func (s validationShape) accepts(v any) bool {
	if s.jsonValue {
		return true
	}
	if v == nil {
		return s.scalar != nil
	}
	switch v.(type) {
	case map[string]any:
		return s.members != nil
	case []any:
		return s.element != nil
	case json.Number:
		return s.scalar == types.NumberType
	case bool:
		return s.scalar == types.BoolType
	case string:
		return s.scalar == types.StringType
	}
	return false
}

func NewValidationsListFromResponse(ctx context.Context, p path.Path, rules []jx.Raw) (TypedList[ContentTypeValidation], diag.Diagnostics) {
	result := make([]ContentTypeValidation, 0, len(rules))
	var diags diag.Diagnostics
	for i, raw := range rules {
		at := p.AtListIndex(i)
		wire, err := readValidationJSON(string(raw))
		if err != nil {
			diags.AddAttributeError(at, "Invalid Content Type validation", err.Error())
			continue
		}
		native := ruleShape.fromWire(wire, at, &diags)
		if diags.HasError() {
			continue
		}
		data, err := json.Marshal(native)
		if err != nil {
			diags.AddAttributeError(at, "Cannot encode validation", err.Error())
			continue
		}
		tf, err := tftypes.ValueFromJSON(data, ruleObjectType.TerraformType(ctx))
		if err != nil {
			diags.AddAttributeError(at, "Cannot decode native validation", err.Error())
			continue
		}
		val, err := (contentTypeValidationType{ruleObjectType}).ValueFromTerraform(ctx, tf)
		if err != nil {
			diags.AddAttributeError(at, "Cannot decode native validation", err.Error())
			continue
		}
		result = append(result, val.(ContentTypeValidation)) //nolint:forcetypeassert // Converted by contentTypeValidationType.
	}
	return NewTypedList(result), diags
}

// Unknown leaves defer checks that need their eventual values. At the request
// boundary each unresolved leaf instead produces its own attribute diagnostic.
func (s validationShape) toWire(v attr.Value, p path.Path, strict bool, diags *diag.Diagnostics) (any, bool) {
	if v.IsUnknown() {
		if strict {
			diags.AddAttributeError(p, "Unknown Content Type validation", "This value must be known before writing the Content Type.")
		}
		return nil, false
	}
	if v.IsNull() {
		return nil, true
	}
	switch val := v.(type) {
	case types.Object:
		object := map[string]any{}
		known := true
		for _, name := range slices.Sorted(maps.Keys(val.Attributes())) {
			childValue := val.Attributes()[name]
			if childValue.IsNull() {
				continue
			}
			child := s.members[name]
			key := child.wireName(name)
			if _, exists := object[key]; exists {
				diags.AddAttributeError(p.AtName(name), "Conflicting validation arguments", "Select only one representation of "+key+".")
				continue
			}
			item, ok := child.toWire(childValue, p.AtName(name), strict, diags)
			known = known && ok
			if name == "in" && ok {
				choices, _ := item.([]any)
				for i, choice := range choices {
					members, _ := choice.(map[string]any)
					if len(members) > 1 {
						diags.AddAttributeError(p.AtName(name).AtListIndex(i), "Ambiguous predefined choice", "Set either string or number for this choice.")
					}
					choices[i] = nil
					for _, primitive := range members {
						choices[i] = primitive
					}
				}
			}
			object[key] = item
		}
		return object, known
	case types.List:
		list := make([]any, len(val.Elements()))
		known := true
		for i, el := range val.Elements() {
			item, ok := s.element.toWire(el, p.AtListIndex(i), strict, diags)
			list[i] = item
			known = known && ok
		}
		return list, known
	case types.Bool:
		return val.ValueBool(), true
	case types.Number:
		return json.Number(val.ValueBigFloat().Text('g', -1)), true
	case types.String:
		if s.jsonValue {
			item, err := readValidationJSON(val.ValueString())
			if err != nil {
				diags.AddAttributeError(p, "Invalid validation JSON", err.Error())
			}
			if _, ok := item.(string); ok && s.wire == "message" {
				diags.AddAttributeError(p, "Use message for a string", "Use message for a string and message_json for other JSON values.")
			}
			return item, true
		}
		return val.ValueString(), true
	}
	diags.AddAttributeError(p, "Invalid validation value", fmt.Sprintf("Unexpected Terraform value %T.", v))
	return nil, false
}

func (target validationTarget) nativeValidationDiagnostics(p path.Path, list TypedList[ContentTypeValidation]) diag.Diagnostics {
	_, diags := target.nativeRules(p, list, false)
	return diags
}
func (target validationTarget) nativeRequestValidations(p path.Path, list TypedList[ContentTypeValidation]) ([]jx.Raw, diag.Diagnostics) {
	return target.nativeRules(p, list, true)
}
func (target validationTarget) nativeRules(p path.Path, list TypedList[ContentTypeValidation], strict bool) ([]jx.Raw, diag.Diagnostics) {
	var diags diag.Diagnostics
	if list.IsUnknown() && strict {
		diags.AddAttributeError(p, "Unknown Content Type validations", "The rule list must be known before writing the Content Type.")
	}
	rules := make([]jx.Raw, 0, len(list.Elements()))
	deps := resourceNodeDependencies{configured: map[string]bool{}}
	for i, rule := range list.Elements() {
		at := p.AtListIndex(i)
		if rule.IsNull() {
			diags.AddAttributeError(at, "Null Content Type validation", "Supply one validation object.")
			continue
		}
		value, known := ruleShape.toWire(rule.ObjectValue, at, strict, &diags)
		member := validationMember{path: at, diags: &diags}
		object, _ := value.(map[string]any)
		if !known {
			deps.undetermined = true
			count := 0
			for key := range object {
				if key != "message" && object[key] != nil {
					count++
					target.applies(key, member.child(key, object[key]))
				}
			}
			if count > 1 {
				diags.AddAttributeError(at, "Ambiguous Content Type validation", "Each validation object must select exactly one rule.")
			}
			continue
		}
		target.validateMembers(object, member)
		if target.fieldType == "RichText" {
			deps.observe(object, member)
		}
		if strict {
			b, err := json.Marshal(object)
			if err != nil {
				diags.AddAttributeError(at, "Cannot encode Content Type validation", err.Error())
				continue
			}
			rules = append(rules, b)
		}
	}
	deps.check()
	if diags.HasError() {
		return nil, diags
	}
	return rules, diags
}

package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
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

var errTrailingValidationJSON = errors.New("unexpected input after JSON value")

func readValidationJSON(raw string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()

	var value any

	err := decoder.Decode(&value)
	if err != nil {
		return nil, fmt.Errorf("decoding JSON: %w", err)
	}

	if strings.Trim(raw[decoder.InputOffset():], " \t\r\n") != "" {
		return nil, errTrailingValidationJSON
	}

	return value, nil
}

// Decode response and legacy state independently of write applicability. Only
// members represented by the schema can enter state for a later full-field PUT.
func (s validationShape) fromWire(value any, valuePath path.Path, diags *diag.Diagnostics) any {
	switch {
	case s.jsonValue:
		b, err := json.Marshal(value)
		if err != nil {
			diags.AddAttributeError(valuePath, "Invalid validation JSON", err.Error())
		}

		return string(b)
	case s.members != nil:
		obj, ok := value.(map[string]any)
		if !ok {
			break
		}

		result := map[string]any{}

		for _, wire := range slices.Sorted(maps.Keys(obj)) {
			name, child, found := s.memberForWire(wire, obj[wire])
			if !found {
				diags.AddAttributeError(valuePath, "Unrepresentable Content Type validation", fmt.Sprintf("The CMA member %q or its value cannot be represented at %s. Use a provider version that supports this rule before managing the Content Type.", wire, valuePath))

				continue
			}

			if name == "in" {
				choices, _ := obj[wire].([]any)
				result[name] = choicesFromWire(choices, valuePath.AtName(name), diags)
			} else if obj[wire] != nil || child.jsonValue {
				result[name] = child.fromWire(obj[wire], valuePath.AtName(name), diags)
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
			if v == nil {
				diags.AddAttributeError(valuePath.AtListIndex(i), "Unrepresentable null element", "This native list requires non-null elements.")

				continue
			}

			result[i] = s.element.fromWire(v, valuePath.AtListIndex(i), diags)
		}

		return result
	case s.accepts(value):
		if num, ok := value.(json.Number); ok {
			checkValidationNumber(num, valuePath, diags)
		}

		return value
	}

	diags.AddAttributeError(valuePath, "Unrepresentable Content Type validation", fmt.Sprintf("Unexpected CMA value of type %T at %s.", value, valuePath))

	return nil
}

// Scalar and list link restrictions and numeric date bounds have distinct
// Terraform types. Optional null limits, flags and ordinary messages have
// the same native representation as omission.
func (s validationShape) memberForWire(wire string, value any) (string, validationShape, bool) {
	for _, name := range slices.Sorted(maps.Keys(s.members)) {
		child := s.members[name]
		if child.wireName(name) != wire || !child.accepts(value) {
			continue
		}

		if value == nil && !child.jsonValue {
			if name == "message" && s.members["message_json"].jsonValue {
				continue
			}

			switch name {
			case "min", "max", "flags", "message":
			default:
				continue
			}
		}

		return name, child, true
	}

	return "", validationShape{}, false
}

func choicesFromWire(choices []any, valuePath path.Path, diags *diag.Diagnostics) []any {
	result := make([]any, len(choices))
	for index, value := range choices {
		choice := map[string]any{}

		switch primitive := value.(type) {
		case nil:
		case string:
			choice["string"] = value
		case json.Number:
			checkValidationNumber(primitive, valuePath.AtListIndex(index), diags)

			choice["number"] = value
		default:
			diags.AddAttributeError(valuePath.AtListIndex(index), "Unrepresentable predefined choice", "Expected a string, number or null.")
		}

		result[index] = choice
	}

	return result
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

func NewValidationsListFromResponse(ctx context.Context, valuePath path.Path, rules []jx.Raw) (TypedList[ContentTypeValidation], diag.Diagnostics) {
	result := make([]ContentTypeValidation, 0, len(rules))

	var diags diag.Diagnostics

	for i, raw := range rules {
		rulePath := valuePath.AtListIndex(i)

		wire, err := readValidationJSON(string(raw))
		if err != nil {
			diags.AddAttributeError(rulePath, "Invalid Content Type validation", err.Error())

			continue
		}

		native := ruleShape.fromWire(wire, rulePath, &diags)
		if diags.HasError() {
			continue
		}

		data, err := json.Marshal(native)
		if err != nil {
			diags.AddAttributeError(rulePath, "Cannot encode validation", err.Error())

			continue
		}

		terraformValue, err := tftypes.ValueFromJSONWithOpts(data, ruleObjectType.TerraformType(ctx), tftypes.ValueFromJSONOpts{})
		if err != nil {
			diags.AddAttributeError(rulePath, "Cannot decode native validation", err.Error())

			continue
		}

		val, err := (contentTypeValidationType{ruleObjectType}).ValueFromTerraform(ctx, terraformValue)
		if err != nil {
			diags.AddAttributeError(rulePath, "Cannot decode native validation", err.Error())

			continue
		}

		result = append(result, val.(ContentTypeValidation)) //nolint:forcetypeassert // Converted by contentTypeValidationType.
	}

	return NewTypedList(result), diags
}

// Unknown leaves defer checks that need their eventual values. At the request
// boundary each unresolved leaf instead produces its own attribute diagnostic.
func (s validationShape) toWire(v attr.Value, valuePath path.Path, strict bool, diags *diag.Diagnostics) (any, bool) {
	if v.IsUnknown() {
		if strict {
			diags.AddAttributeError(valuePath, "Unknown Content Type validation", "This value must be known before writing the Content Type.")
		}

		return nil, false
	}

	if v.IsNull() {
		return nil, true
	}

	switch val := v.(type) {
	case types.Object:
		return s.objectToWire(val, valuePath, strict, diags)
	case types.List:
		list := make([]any, len(val.Elements()))
		known := true

		for i, element := range val.Elements() {
			if element.IsNull() {
				diags.AddAttributeError(valuePath.AtListIndex(i), "Null validation element", "Supply a value for every list element.")

				continue
			}

			elementPath := valuePath.AtListIndex(i)

			item, ok := s.element.toWire(element, elementPath, strict, diags)
			if s.wire == "in" && ok {
				item = choiceToWire(item, elementPath, diags)
			}

			list[i] = item
			known = known && ok
		}

		return list, known
	case types.Bool:
		return val.ValueBool(), true
	case types.Number:
		number := val.ValueBigFloat()
		if integer, accuracy := number.Int64(); accuracy == big.Exact {
			return json.Number(strconv.FormatInt(integer, 10)), true
		}

		return json.Number(number.Text('g', -1)), true
	case jsontypes.Normalized:
		item, err := readValidationJSON(val.ValueString())
		if err != nil {
			diags.AddAttributeError(valuePath, "Invalid validation JSON", err.Error())
		}

		if _, ok := item.(string); ok && s.wire == "message" {
			diags.AddAttributeError(valuePath, "Use message for a string", "Use message for a string and message_json for other JSON values.")
		}

		return item, true
	case types.String:
		return val.ValueString(), true
	}

	diags.AddAttributeError(valuePath, "Invalid validation value", fmt.Sprintf("Unexpected Terraform value %T.", v))

	return nil, false
}

func (s validationShape) objectToWire(val types.Object, valuePath path.Path, strict bool, diags *diag.Diagnostics) (any, bool) {
	object := map[string]any{}
	known := true

	attributes := val.Attributes()
	for _, name := range slices.Sorted(maps.Keys(attributes)) {
		childValue := attributes[name]
		if childValue.IsNull() {
			continue
		}

		child := s.members[name]

		key := child.wireName(name)
		if previous, exists := object[key]; exists && previous != nil && !childValue.IsUnknown() {
			diags.AddAttributeError(valuePath.AtName(name), "Conflicting validation arguments", "Select only one representation of "+key+".")

			continue
		}

		item, ok := child.toWire(childValue, valuePath.AtName(name), strict, diags)

		known = known && ok

		if !childValue.IsUnknown() || object[key] == nil {
			object[key] = item
		}
	}

	if _, isRule := s.members["message"]; isRule && !known {
		s.validatePartialCardinality(attributes, valuePath, diags)
	}

	return object, known
}

func (s validationShape) validatePartialCardinality(attributes map[string]attr.Value, valuePath path.Path, diags *diag.Diagnostics) {
	selected, unresolved := 0, 0

	for name, value := range attributes {
		if s.members[name].wireName(name) == "message" || value.IsNull() {
			continue
		}

		if value.IsUnknown() {
			unresolved++
		} else {
			selected++
		}
	}

	if selected > 1 || (selected == 0 && unresolved == 0) {
		diags.AddAttributeError(valuePath, "Invalid Content Type field validation", "Each validation object must select exactly one rule.")
	}
}

func choiceToWire(value any, valuePath path.Path, diags *diag.Diagnostics) any {
	members, _ := value.(map[string]any)
	if len(members) > 1 {
		diags.AddAttributeError(valuePath, "Ambiguous predefined choice", "Set either string or number for this choice.")
	}

	for _, primitive := range members {
		return primitive
	}

	return nil
}

func (target validationTarget) nativeValidationDiagnostics(valuePath path.Path, list TypedList[ContentTypeValidation]) diag.Diagnostics {
	_, diags := target.nativeRules(valuePath, list, false)

	return diags
}

func (target validationTarget) nativeRequestValidations(valuePath path.Path, list TypedList[ContentTypeValidation]) ([]jx.Raw, diag.Diagnostics) {
	return target.nativeRules(valuePath, list, true)
}

func (target validationTarget) nativeRules(valuePath path.Path, list TypedList[ContentTypeValidation], strict bool) ([]jx.Raw, diag.Diagnostics) {
	var diags diag.Diagnostics
	if list.IsUnknown() && strict {
		diags.AddAttributeError(valuePath, "Unknown Content Type validations", "The rule list must be known before writing the Content Type.")
	}

	rules := make([]jx.Raw, 0, len(list.Elements()))
	deps := resourceNodeDependencies{configured: map[string]bool{}}

	for i, rule := range list.Elements() {
		rulePath := valuePath.AtListIndex(i)
		if rule.IsNull() {
			diags.AddAttributeError(rulePath, "Null Content Type validation", "Supply one validation object.")

			continue
		}

		value, known := ruleShape.toWire(rule.ObjectValue, rulePath, strict, &diags)
		member := validationMember{path: rulePath, diags: &diags}
		object, _ := value.(map[string]any)

		if !known {
			deps.undetermined = true

			target.validatePartialRule(rule, object, member)

			continue
		}

		target.validateMembers(object, member)

		if target.fieldType == "RichText" {
			deps.observe(object, member)
		}

		if strict {
			encoded, err := json.Marshal(object)
			if err != nil {
				diags.AddAttributeError(rulePath, "Cannot encode Content Type validation", err.Error())

				continue
			}

			rules = append(rules, encoded)
		}
	}

	deps.check()

	if diags.HasError() {
		return nil, diags
	}

	return rules, diags
}

func (target validationTarget) validatePartialRule(rule ContentTypeValidation, object map[string]any, member validationMember) {
	for name, value := range rule.Attributes() {
		if name == "message" || value.IsNull() || value.IsUnknown() {
			continue
		}

		key := ruleShape.members[name].wireName(name)
		if validationValueKnown(value) {
			target.validateMembers(map[string]any{key: object[key]}, member)

			continue
		}

		child := member.child(key, object[key])
		target.applies(key, child)

		switch key {
		case "size", "range", "assetFileSize":
			bounds, _ := child.value.(map[string]any)
			child.checkBounds(bounds, key == "size")
		}
	}
}

func validationValueKnown(value attr.Value) bool {
	if value.IsUnknown() {
		return false
	}

	switch v := value.(type) {
	case types.Object:
		for _, child := range v.Attributes() {
			if !validationValueKnown(child) {
				return false
			}
		}
	case types.List:
		for _, child := range v.Elements() {
			if !validationValueKnown(child) {
				return false
			}
		}
	}

	return true
}

// Terraform uses a 512-bit mantissa for numbers decoded from provider JSON.
// Reject values that would change when sent back in Terraform's numeric form.
func checkValidationNumber(number json.Number, valuePath path.Path, diags *diag.Diagnostics) {
	const decimalBase, terraformPrecision = 10, 512

	parsed, _, err := big.ParseFloat(number.String(), decimalBase, terraformPrecision, big.ToNearestEven)
	if err == nil && !parsed.IsInf() {
		text := parsed.Text('g', -1)
		if text == number.String() {
			return
		}

		original, originalOK := new(big.Rat).SetString(number.String())

		roundTrip, roundTripOK := new(big.Rat).SetString(text)
		if originalOK && roundTripOK && original.Cmp(roundTrip) == 0 {
			return
		}
	}

	diags.AddAttributeError(valuePath, "Unrepresentable validation number", "This CMA number exceeds Terraform's supported precision or range and would change in a subsequent write.")
}

package provider

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

// Inspect known constraints in the effective field or item context. The JSON
// strings themselves remain the source for the CMA request.
func validateContentTypeFieldRules(fields TypedList[TypedObject[ContentTypeFieldValue]]) diag.Diagnostics {
	var diags diag.Diagnostics

	for index, element := range fields.Elements() {
		field, ok := element.GetValue()
		if !ok {
			continue
		}

		fieldPath := path.Root("fields").AtListIndex(index)
		target := validationTarget{fieldType: field.FieldType.ValueString(), linkType: field.LinkType.ValueString()}
		diags.Append(target.validateList(fieldPath.AtName("validations"), field.Validations, false)...)

		if items, ok := field.Items.GetValue(); ok {
			itemTarget := validationTarget{fieldType: items.ItemsType.ValueString(), linkType: items.LinkType.ValueString()}
			diags.Append(itemTarget.validateList(fieldPath.AtName("items").AtName("validations"), items.Validations, false)...)
		}
	}

	return diags
}

type validationTarget struct {
	fieldType, linkType string
}

func (target validationTarget) validateList(listPath path.Path, rules TypedList[jsontypes.Normalized], requireKnown bool) diag.Diagnostics {
	var diags diag.Diagnostics
	if rules.IsUnknown() && requireKnown {
		diags.AddAttributeError(listPath, "Unexpected unknown content type field validations",
			"Content type field validations must be known before they can be sent to Contentful.")

		return diags
	}

	dependencies := resourceNodeDependencies{configured: map[string]bool{}}

	for index, rule := range rules.Elements() {
		elementPath := listPath.AtListIndex(index)

		switch {
		case rule.IsUnknown():
			dependencies.undetermined = true

			if requireKnown {
				diags.AddAttributeError(elementPath, "Unexpected unknown content type field validation",
					"The validation must be known before it can be sent to Contentful.")
			}

			continue
		case rule.IsNull():
			if requireKnown {
				diags.AddAttributeError(elementPath, "Unexpected null content type field validation",
					"Null validations cannot be sent to Contentful.")
			}

			continue
		}

		raw := rule.ValueString()

		object := decodeValidationObject(raw)
		if object == nil {
			// Normalized supplies the syntax diagnostic in configuration.
			if requireKnown || json.Valid([]byte(raw)) {
				diags.Append(contentTypeJSONObjectValidator().validate(raw, elementPath)...)
			}

			continue
		}

		member := validationMember{path: elementPath, diags: &diags}

		names := member.ruleNames(object)
		for _, name := range names {
			target.checkRule(name, member.child(name, object[name]))
		}

		if target.fieldType == "RichText" {
			dependencies.observe(object, names, member)
		}
	}

	dependencies.check()

	return diags
}

func decodeValidationObject(raw string) map[string]any {
	// Inspect the full JSON number domain without rewriting the request.
	var object map[string]any

	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()

	err := decoder.Decode(&object)
	if err != nil || strings.Trim(raw[decoder.InputOffset():], " \t\r\n") != "" {
		return nil
	}

	return object
}

// The CMA Content Types reference lists field and Rich Text node applicability
// separately. Unknown field types, link targets, and node names remain open.
func (target validationTarget) checkRule(name string, member validationMember) {
	if !target.applies(name, member) {
		return
	}

	switch name {
	case "relationshipType":
		target.checkComposeRelationship(member)
	case "message":
		member.expect("string", "null")
	case "size":
		member.numericBounds(true)
	case "range", "assetFileSize":
		member.numericBounds(false)
	case "in":
		member.nonemptyChoices("string", "number", "null")
	case "unique":
		member.expect("boolean")
	case "regexp", "prohibitRegexp":
		if object := member.object(); object != nil {
			member.required(object, "pattern", "string")
			member.rejectEmptyString(object, "pattern")
			member.optional(object, "flags", "string", "null")
		}
	case "dateRange":
		member.dateRange()
	case "linkContentType":
		member.linkChoices("string")
	case "linkMimetypeGroup":
		member.linkChoices("string", "number", "null")
	case "enabledMarks", "enabledNodeTypes":
		member.arrayOf("string", "number", "null")
	case "assetImageDimensions":
		member.imageDimensions()
	case "nodes":
		member.nodes()
	}
}

func (target validationTarget) checkComposeRelationship(member validationMember) {
	// The legacy Compose editor sends this Entry-link rule with the
	// assembly-types feature header. Ordinary CMA writes reject it.
	values, ok := member.value.([]any)
	if ok && len(values) == 1 && values[0] == "Composition" && target.fieldType == "Link" && target.linkType == "Entry" {
		member.problem("the legacy Compose assembly-types header", "an ordinary Contentful draft write")
	}
}

func applicableFieldTypes(rule string) []string {
	switch rule {
	case "size":
		// Contentful's Help Center also documents size on Object fields.
		return []string{"Array", "Text", "Symbol", "RichText", "Object"}
	case "range":
		return []string{"Integer", "Number"}
	case "in":
		return []string{"Text", "Symbol", "Integer", "Number"}
	case "unique":
		return []string{"Symbol", "Integer", "Number"}
	case "regexp", "prohibitRegexp":
		return []string{"Text", "Symbol"}
	case "dateRange":
		return []string{"Date"}
	case "linkContentType", "linkMimetypeGroup", "assetFileSize", "assetImageDimensions":
		return []string{"Link"}
	case "enabledMarks", "enabledNodeTypes", "nodes":
		return []string{"RichText"}
	default:
		return nil
	}
}

func (target validationTarget) applies(rule string, member validationMember) bool {
	fields := applicableFieldTypes(rule)
	if fields == nil {
		return true
	}

	switch target.fieldType {
	case "Array", "Symbol", "Text", "RichText", "Integer", "Number", "Boolean", "Date", "Object", "Location", "Link", "ResourceLink":
		if !slices.Contains(fields, target.fieldType) {
			member.problem("a field of type "+strings.Join(fields, " or "), target.fieldType)

			return false
		}
	default:
		return true
	}

	if target.fieldType == "Link" {
		switch {
		case rule == "linkContentType" && target.linkType == "Asset":
			member.problem("a Link to Entry", "a Link to Asset")

			return false
		case (rule == "linkMimetypeGroup" || rule == "assetImageDimensions" || rule == "assetFileSize") && target.linkType == "Entry":
			member.problem("a Link to Asset", "a Link to Entry")

			return false
		}
	}

	return true
}

type validationMember struct {
	path  path.Path
	diags *diag.Diagnostics
	name  string
	value any
}

// A future selector can supply the rule on its own or add information to a
// known selector. Only two recognized selectors establish ambiguity.
func (member validationMember) ruleNames(object map[string]any) []string {
	names := slices.Sorted(maps.Keys(object))

	var selectors []string

	for _, name := range names {
		if applicableFieldTypes(name) != nil {
			selectors = append(selectors, name)
		}
	}

	if member.name == "" {
		member.name = "The validation object"
	}

	switch {
	case len(names) == 0 || (len(names) == 1 && names[0] == "message"):
		member.problem("a validation rule", "no rule")
	case len(selectors) > 1:
		member.problem("one validation rule per object", strings.Join(selectors, " and "))
	}

	return names
}

func (member validationMember) child(name string, value any) validationMember {
	if member.name != "" {
		name = member.name + "." + name
	}

	member.name, member.value = name, value

	return member
}

func (member validationMember) element(index int, value any) validationMember {
	member.name = fmt.Sprintf("%s[%d]", member.name, index)
	member.value = value

	return member
}

func (member validationMember) problem(expected, observed string) {
	member.diags.AddAttributeError(member.path, "Invalid Content Type field validation",
		fmt.Sprintf("%s requires %s, got %s.", member.name, expected, observed))
}

func (member validationMember) expect(kinds ...string) {
	var kind string

	switch member.value.(type) {
	case map[string]any:
		kind = "object"
	case []any:
		kind = "array"
	case json.Number:
		kind = "number"
	case string:
		kind = "string"
	case bool:
		kind = "boolean"
	default:
		kind = "null"
	}

	if !slices.Contains(kinds, kind) {
		member.problem(strings.Join(kinds, " or "), kind)
	}
}

func (member validationMember) object() map[string]any {
	object, ok := member.value.(map[string]any)
	if !ok {
		member.expect("object")
	}

	return object
}

func (member validationMember) each(visit func(validationMember)) {
	array, ok := member.value.([]any)
	if !ok {
		member.expect("array")

		return
	}

	for index, value := range array {
		visit(member.element(index, value))
	}
}

func (member validationMember) arrayOf(kinds ...string) {
	member.each(func(item validationMember) { item.expect(kinds...) })
}

func (member validationMember) nonemptyChoices(kinds ...string) {
	if choices, ok := member.value.([]any); ok && len(choices) == 0 {
		member.problem("a nonempty array", "an empty array")
	}

	member.arrayOf(kinds...)
}

func (member validationMember) linkChoices(kinds ...string) {
	switch member.value.(type) {
	case string:
	case []any:
		member.nonemptyChoices(kinds...)
	default:
		member.expect("string", "array")
	}
}

func (member validationMember) optional(object map[string]any, key string, kinds ...string) {
	if value, ok := object[key]; ok {
		member.child(key, value).expect(kinds...)
	}
}

func (member validationMember) required(object map[string]any, key string, kind string) {
	value, ok := object[key]

	child := member.child(key, value)
	if !ok {
		child.problem(kind, "missing member")

		return
	}

	child.expect(kind)
}

func (member validationMember) rejectEmptyString(object map[string]any, key string) {
	if object[key] == "" {
		member.child(key, "").problem("a nonempty string", "an empty string")
	}
}

// A novel member may supply a future kind of bound. Missing-bound errors
// need positive evidence that only the known, unconstrained form was given.
func hasOtherMembers(object map[string]any, known ...string) bool {
	for name := range object {
		if !slices.Contains(known, name) {
			return true
		}
	}

	return false
}

var calendarDatePattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

func (member validationMember) dateRange() {
	object := member.object()
	if object == nil {
		return
	}
	// Compare calendar dates only when both endpoints use that exact
	// representation. Contentful also accepts numbers and partial timestamps.
	var minimum string

	for _, key := range []string{"min", "max"} {
		member.optional(object, key, "string", "number", "null")
		member.rejectEmptyString(object, key)

		value, _ := object[key].(string)
		if !calendarDatePattern.MatchString(value) {
			continue
		}

		_, err := time.Parse(time.DateOnly, value)
		switch {
		case err != nil:
			member.child(key, value).problem("a valid calendar date", value)
		case key == "min":
			minimum = value
		case value < minimum:
			member.child(key, value).problem("a date on or after min", value)
		}
	}
	// The web app includes before and after alongside min or max. Those
	// companion members do not supply an endpoint on their own.
	if object["min"] == nil && object["max"] == nil && !hasOtherMembers(object, "min", "max", "before", "after") {
		member.problem("a non-null min or max", "neither bound")
	}
}

func (member validationMember) imageDimensions() {
	object := member.object()
	if object == nil {
		return
	}

	constrained := hasOtherMembers(object, "width", "height")
	for _, axis := range []string{"width", "height"} {
		if value, ok := object[axis]; ok {
			child := member.child(axis, value)

			bounds := child.object()
			if bounds == nil || child.checkBounds(bounds, true) {
				constrained = true
			}
		}
	}

	if !constrained {
		member.problem("a non-null width or height bound", "none")
	}
}

func (member validationMember) numericBounds(count bool) {
	if bounds := member.object(); bounds != nil && !member.checkBounds(bounds, count) {
		member.problem("a non-null min or max", "neither bound")
	}
}

// A malformed bound gets its own error. The return value distinguishes an
// unconstrained axis, which is allowed beside a constrained image dimension.
func (member validationMember) checkBounds(object map[string]any, count bool) bool {
	var minValue *big.Rat

	for _, key := range []string{"min", "max"} {
		value := object[key]
		if value == nil {
			continue
		}

		bound := member.child(key, value)

		number, ok := value.(json.Number)
		if !ok {
			bound.expect("number", "null")

			continue
		}

		exact, parsed := new(big.Rat).SetString(number.String())
		if !parsed {
			continue
		}

		switch {
		case count && (exact.Sign() < 0 || !exact.IsInt()):
			bound.problem("a nonnegative whole number", number.String())
		case key == "min":
			minValue = exact
		case minValue != nil && exact.Cmp(minValue) < 0:
			bound.problem("a value at least as large as min", number.String())
		}
	}

	return object["min"] != nil || object["max"] != nil || hasOtherMembers(object, "min", "max")
}

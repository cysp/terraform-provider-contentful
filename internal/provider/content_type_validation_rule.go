package provider

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cysp/terraform-provider-contentful/schemas/fieldvalidation"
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
		diags.Append(target.nativeValidationDiagnostics(fieldPath.AtName("validations"), field.Validations)...)

		if items, ok := field.Items.GetValue(); ok {
			itemTarget := validationTarget{fieldType: items.ItemsType.ValueString(), linkType: items.LinkType.ValueString()}
			diags.Append(itemTarget.nativeValidationDiagnostics(fieldPath.AtName("items").AtName("validations"), items.Validations)...)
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

		target.validateMembers(object, member)

		if target.fieldType == "RichText" {
			dependencies.observe(object, member)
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

func (target validationTarget) validateMembers(object map[string]any, member validationMember) {
	problems, err := fieldvalidation.Validate(object)
	if err != nil {
		member.diags.AddAttributeError(member.path, "Unable to validate Content Type field rule", err.Error())

		return
	}

	for _, problem := range problems {
		child := member

		child.value = object
		for _, token := range problem.Path {
			switch value := child.value.(type) {
			case []any:
				index, _ := strconv.Atoi(token)
				child = child.element(index, value[index])
			case map[string]any:
				child = child.child(token, value[token])
			}
		}

		if child.name == "" {
			child.name = "The validation object"
		}

		detail := problem.Detail
		if slices.Equal(problem.Path, []string{"relationshipType"}) {
			detail += " Legacy Compose composition relationships require the assembly-types header."
		}

		member.diags.AddAttributeError(member.path, "Invalid Content Type field validation", child.name+" "+detail)
	}

	for _, name := range slices.Sorted(maps.Keys(object)) {
		child := member.child(name, object[name])
		if !target.applies(name, child) {
			continue
		}

		switch name {
		case "size":
			child.numericBounds(true)
		case "range", "assetFileSize":
			child.numericBounds(false)
		case "dateRange":
			child.dateRange()
		case "assetImageDimensions":
			child.imageDimensions()
		case "nodes":
			child.nodes()
		}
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

var validationIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

func (member validationMember) child(name string, value any) validationMember {
	switch {
	case !validationIdentifier.MatchString(name):
		name = member.name + "[" + strconv.Quote(name) + "]"
	case member.name != "":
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

var calendarDatePattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

func (member validationMember) dateRange() {
	object, _ := member.value.(map[string]any)
	if object == nil {
		return
	}
	// Compare calendar dates only when both endpoints use that exact
	// representation. Contentful also accepts numbers and partial timestamps.
	var minimum string

	for _, key := range []string{"min", "max"} {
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
	if object["min"] == nil && object["max"] == nil {
		member.problem("a non-null min or max", "neither bound")
	}
}

func (member validationMember) imageDimensions() {
	object, _ := member.value.(map[string]any)
	if object == nil {
		return
	}

	constrained := false

	for _, axis := range []string{"width", "height"} {
		if value, ok := object[axis]; ok {
			child := member.child(axis, value)

			bounds, _ := child.value.(map[string]any)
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
	if bounds, ok := member.value.(map[string]any); ok && !member.checkBounds(bounds, count) {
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

	return object["min"] != nil || object["max"] != nil
}

package provider

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strings"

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
		diags.Append(target.validateList(fieldPath.AtName("validations"), field.Validations)...)

		if items, ok := field.Items.GetValue(); ok {
			itemTarget := validationTarget{fieldType: items.ItemsType.ValueString(), linkType: items.LinkType.ValueString()}
			diags.Append(itemTarget.validateList(fieldPath.AtName("items").AtName("validations"), items.Validations)...)
		}
	}

	return diags
}

type validationTarget struct {
	fieldType, linkType string
}

func (target validationTarget) validateList(listPath path.Path, rules TypedList[jsontypes.Normalized]) diag.Diagnostics {
	var diags diag.Diagnostics

	for index, rule := range rules.Elements() {
		if rule.IsUnknown() || rule.IsNull() {
			continue
		}

		// Normalized diagnoses malformed configuration itself. Imported rule
		// strings come from complete CMA JSON values.
		raw := rule.ValueString()
		if json.Valid([]byte(raw)) {
			diags.Append(target.validateObject(listPath.AtListIndex(index), raw)...)
		}
	}

	return diags
}

func (target validationTarget) validateObject(elementPath path.Path, raw string) diag.Diagnostics {
	var diags diag.Diagnostics

	// Preserve the JSON number domain, including numbers in opaque members.
	var object map[string]any

	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()

	err := decoder.Decode(&object)
	if err != nil || object == nil || strings.Trim(raw[decoder.InputOffset():], " \t\r\n") != "" {
		return contentTypeJSONObjectValidator().validate(raw, elementPath)
	}

	member := validationMember{path: elementPath, diags: &diags}
	for _, name := range slices.Sorted(maps.Keys(object)) {
		target.checkRule(name, member.child(name, object[name]))
	}

	return diags
}

// The CMA Content Types reference lists field and Rich Text node applicability
// separately. Unknown field types, link targets, and node names remain open.
func (target validationTarget) checkRule(name string, member validationMember) {
	if !target.applies(name, member) {
		return
	}

	switch name {
	case "message":
		member.expect("string", "null")
	case "size":
		// The CMA Content Types reference also illustrates size and regexp
		// with an empty string in its PUT example.
		if member.value != "" {
			member.bounds(target.fieldType == "Array")
		}
	case "range", "assetFileSize":
		member.bounds(false)
	case "in":
		member.arrayOf("string", "number")
	case "unique":
		member.expect("boolean")
	case "regexp", "prohibitRegexp":
		if name == "regexp" && member.value == "" {
			return
		}

		if object := member.object(); object != nil {
			member.required(object, "pattern", "string")
			member.optional(object, "flags", "string", "null")
		}
	case "dateRange":
		if object := member.object(); object != nil {
			for _, bound := range []string{"min", "max", "before", "after"} {
				member.optional(object, bound, "string", "null")
			}
		}
	case "linkContentType", "linkMimetypeGroup", "enabledMarks", "enabledNodeTypes":
		member.arrayOf("string")
	case "assetImageDimensions":
		member.imageDimensions()
	case "nodes":
		member.nodes()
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

func (member validationMember) child(name string, value any) validationMember {
	if member.name != "" {
		name = member.name + "." + name
	}

	member.name, member.value = name, value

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
		item := member
		item.name = fmt.Sprintf("%s[%d]", member.name, index)
		item.value = value
		visit(item)
	}
}

func (member validationMember) arrayOf(kinds ...string) {
	member.each(func(item validationMember) { item.expect(kinds...) })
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

func (member validationMember) imageDimensions() {
	object := member.object()
	for _, axis := range []string{"width", "height"} {
		if value, ok := object[axis]; ok {
			member.child(axis, value).bounds(false)
		}
	}
}

func (member validationMember) bounds(itemCount bool) {
	object := member.object()
	for _, key := range []string{"min", "max"} {
		value, ok := object[key]
		if !ok {
			continue
		}

		bound := member.child(key, value)
		bound.expect("number", "null")

		if number, ok := value.(json.Number); ok && itemCount {
			// An Array size counts whole items. Treat exponent and decimal
			// spellings of integers alike, without rounding through float64.
			exact, parsed := new(big.Rat).SetString(number.String())
			if parsed && !exact.IsInt() {
				bound.problem("a whole number of items", number.String())
			}
		}
	}
}

func (member validationMember) nodes() {
	object := member.object()
	for _, node := range slices.Sorted(maps.Keys(object)) {
		child := member.child(node, object[node])
		switch node {
		case "embedded-entry-block", "embedded-entry-inline", "entry-hyperlink", "embedded-asset-block", "asset-hyperlink":
			child.nodeValidations(node)
		case "embedded-resource-block", "embedded-resource-inline", "resource-hyperlink":
			child.resourceNode(node)
		}
	}
}

func (member validationMember) nodeValidations(node string) {
	member.each(func(item validationMember) {
		object := item.object()
		for _, name := range slices.Sorted(maps.Keys(object)) {
			child := item.child(name, object[name])
			switch name {
			case "size":
				child.bounds(false)
			case "message":
				child.expect("string", "null")
			case "linkContentType":
				switch node {
				case "embedded-entry-block", "embedded-entry-inline", "entry-hyperlink":
					child.arrayOf("string")
				default:
					child.problem("an Entry node", node)
				}
			case "allowedResources":
				child.problem("the allowedResources property of a cross-space resource node", "a validation on "+node)
			default:
				if applicableFieldTypes(name) != nil {
					child.problem("a field validation", "a validation on "+node)
				}
			}
		}
	})
}

func (member validationMember) resourceNode(node string) {
	object := member.object()
	if value, ok := object["validations"]; ok {
		member.child("validations", value).nodeValidations(node)
	}

	if value, ok := object["allowedResources"]; ok {
		sources := map[string]bool{}

		member.child("allowedResources", value).each(func(item validationMember) { item.allowedResource(sources) })
	}
}

func (member validationMember) allowedResource(sources map[string]bool) {
	resource := member.object()
	if resource == nil {
		return
	}

	member.required(resource, "type", "string")

	if resource["type"] != contentfulEntryAllowedResourceType {
		return
	}

	member.required(resource, "source", "string")

	if source, ok := resource["source"].(string); ok {
		if sources[source] {
			member.child("source", source).problem("a distinct source", "a repeated source")
		}

		sources[source] = true
	}

	if types, ok := resource["contentTypes"]; ok {
		member.child("contentTypes", types).arrayOf("string")
	} else {
		member.child("contentTypes", nil).problem("array", "missing member")
	}
}

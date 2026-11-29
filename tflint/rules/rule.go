package rules

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// ContentTypeFieldValidation registers separate TFLint rules so callers can
// suppress suggestions or opt in to reviewing unfamiliar validation names.
func ContentTypeFieldValidation() []tflint.Rule {
	return []tflint.Rule{&rule{class: invalid}, &rule{class: advisory}, &rule{class: unfamiliar}}
}

type class string

const (
	invalid    class = "contentful_field_validation"
	advisory   class = "contentful_field_validation_advisory"
	unfamiliar class = "contentful_field_validation_unknown"
)

type rule struct {
	tflint.DefaultRule

	class class
}

func (r *rule) Name() string  { return string(r.class) }
func (r *rule) Enabled() bool { return r.class != unfamiliar }
func (r *rule) Severity() tflint.Severity {
	if r.class == invalid {
		return tflint.ERROR
	}

	return tflint.WARNING
}

func (r *rule) Check(runner tflint.Runner) error {
	resources, err := runner.GetResourceContent("contentful_content_type", &hclext.BodySchema{
		Attributes: []hclext.AttributeSchema{{Name: "fields"}, {Name: "space_id"}},
	}, &tflint.GetModuleContentOption{ExpandMode: tflint.ExpandModeNone})
	if err != nil {
		return fmt.Errorf("read Content Types: %w", err)
	}

	source := reader{runner: runner}

	for _, resource := range resources.Blocks {
		attr := resource.Body.Attributes["fields"]
		if attr == nil {
			continue
		}

		fields, err := source.inspect(attr.Expr, fieldsList)
		if err != nil {
			return err
		}

		space := ""

		if attr := resource.Body.Attributes["space_id"]; attr != nil {
			id, err := source.inspect(attr.Expr, jsonValue)
			if err != nil {
				return err
			}

			space, _ = id.data.(string)
		}

		for _, issue := range checkFields(fields, space) {
			if issue.class == r.class {
				err := runner.EmitIssue(r, resource.Labels[0]+"."+resource.Labels[1]+"."+issue.message, issue.loc)
				if err != nil {
					return fmt.Errorf("report validation: %w", err)
				}
			}
		}
	}

	return nil
}

type finding struct {
	class   class
	message string
	loc     hcl.Range
}

type position struct {
	value

	path   string
	issues *[]finding
}

func (p position) report(level class, msg string) {
	*p.issues = append(*p.issues, finding{level, p.path + " " + msg, p.loc})
}

func (p position) child(key string, item value) position {
	return position{item, p.path + "." + key, p.issues}
}

func (p position) index(i int, item value) position {
	return position{item, fmt.Sprintf("%s[%d]", p.path, i), p.issues}
}

func (p position) expect(description string) {
	if _, unknown := p.data.(unknown); !unknown {
		p.report(invalid, "must be "+description)
	}
}

func (p position) members(names ...string) object {
	members, ok := p.data.(object)
	if !ok {
		p.expect("an object")

		return nil
	}

	for key, child := range members {
		if !slices.Contains(names, key) {
			p.child(key, child).suggestKey(key, names)
		}
	}

	return members
}

func (p position) require(members object, name string) {
	if _, ok := members[name]; !ok && !p.open && members != nil {
		p.report(invalid, "requires "+name)
	}
}

func (p position) list() array {
	items, ok := p.data.(array)
	if !ok {
		p.expect("an array")
	}

	return items
}

func (p position) stringValue() (string, bool) {
	text, ok := p.data.(string)
	if !ok {
		p.expect("a string")
	}

	return text, ok
}

func (p position) suggestKey(key string, names []string) bool {
	if p.keyLoc.Filename != "" {
		p.loc = p.keyLoc
	}

	return p.suggest(key, names)
}

func (p position) suggest(key string, names []string) bool {
	if match := correction(key, names); match != "" {
		p.report(advisory, fmt.Sprintf("is unrecognized. Did you mean %q?", match))

		return true
	}

	return false
}

func correction(key string, names []string) string {
	normalize := func(name string) string {
		return strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(name))
	}
	actual := normalize(key)
	candidates := []string{}

	for _, name := range names {
		want := normalize(name)
		if name == key {
			return ""
		}

		if actual == want || (len(want) >= 4 && nearSpelling(actual, want)) {
			candidates = append(candidates, name)
		}
	}

	if len(candidates) == 1 {
		return candidates[0]
	}

	return ""
}

// A single inserted, deleted, replaced or transposed byte in the ASCII rule
// vocabulary is sufficient evidence to suggest a unique correction.
func nearSpelling(actual, expected string) bool {
	if len(actual) > len(expected) {
		actual, expected = expected, actual
	}

	for i := range len(actual) {
		if actual[i] == expected[i] {
			continue
		}

		if len(expected) == len(actual)+1 {
			return actual[i:] == expected[i+1:]
		}

		if len(expected) != len(actual) {
			return false
		}

		return actual[i+1:] == expected[i+1:] || (i+1 < len(actual) && actual[i] == expected[i+1] && actual[i+1] == expected[i] && actual[i+2:] == expected[i+2:])
	}

	return len(expected) == len(actual)+1
}

func checkFields(fields value, space string) []finding {
	var (
		issues       []finding
		enabledBlock *position
	)

	referenceFields := 0

	root := position{fields, "fields", &issues}

	items, _ := fields.data.(array)
	for i, field := range items {
		fieldPosition := root.index(i, field)
		enabled := fieldPosition.checkOwner(space)

		members, _ := field.data.(object)
		item := members["items"]

		itemMembers, _ := item.data.(object)
		switch members["type"].data {
		case "RichText":
			if block, ok := enabled["embedded-resource-block"]; ok {
				referenceFields++
				enabledBlock = &block
			}
		case "ResourceLink":
			referenceFields++
		case "Array":
			if itemMembers["type"].data == "ResourceLink" {
				referenceFields++
			}
		}

		if item, ok := members["items"]; ok {
			fieldPosition.child("items", item).checkItem(space, members["type"])
		}
	}

	const maxReferenceFields = 3
	if referenceFields > maxReferenceFields && enabledBlock != nil {
		enabledBlock.report(advisory, "contributes to more than three cross-space reference fields on this Content Type")
	}

	return issues
}

type owner struct {
	fieldType, linkType, node, space string
	enabled                          map[string]position
}

func (p position) checkItem(space string, parentType value) {
	members, _ := p.data.(object)
	validations := members["validations"]

	list, _ := validations.data.(array)
	if len(list) == 0 {
		return
	}

	parent, _ := parentType.data.(string)
	itemType, _ := members["type"].data.(string)

	target := p.child("validations", validations)
	if parent != "Array" && slices.Contains(strings.Fields(knownFieldTypes), parent) {
		target.report(invalid, "requires an enclosing Array field")
	}

	if slices.Contains(strings.Fields(knownFieldTypes), itemType) && !slices.Contains([]string{"Symbol", "Link", "ResourceLink"}, itemType) {
		target.report(advisory, "is on an item type outside Contentful's documented Symbol, Link and ResourceLink array items")
	}

	p.checkOwner(space)
}

func (p position) checkOwner(space string) map[string]position {
	field, _ := p.data.(object)

	validations, ok := field["validations"]
	if !ok {
		return nil
	}

	fieldType, _ := field["type"].data.(string)
	linkType, _ := field["link_type"].data.(string)
	// An omitted/null optional validations attribute is valid Terraform.
	if validations.data == nil {
		return nil
	}

	member := p.child("validations", validations)

	ctx := owner{fieldType: fieldType, linkType: linkType, space: space}
	if fieldType == "RichText" {
		ctx.enabled = member.enabledResources()
	}

	member.checkList(ctx)

	return ctx.enabled
}

func (p position) checkList(ctx owner) {
	seen := map[string]int{}

	items := p.list()
	for i, validation := range items {
		member := p.index(i, validation)

		encoded, err := json.Marshal(validation)
		if err == nil {
			key := string(encoded)
			if first, ok := seen[key]; ok {
				member.report(advisory, fmt.Sprintf("duplicates validations[%d], which Contentful migration disallows", first))
			} else {
				seen[key] = i
			}
		}

		member.checkRule(ctx)
	}

	for name, where := range ctx.enabled {
		if !slices.ContainsFunc(items, func(item value) bool { return mayConfigureResource(item, name) }) {
			where.report(invalid, "requires nodes."+name+".allowedResources")
		}
	}
}

func (p position) checkRule(ctx owner) {
	members, ok := p.data.(object)
	if !ok {
		p.expect("a JSON validation object")

		return
	}

	names := append(slices.Sorted(maps.Keys(fieldTypes)), "message")
	knownRules := 0

	for key, val := range members {
		member := p.child(key, val)
		if key == "message" {
			if ctx.node == "" && val.data != nil {
				member.stringValue()
			}

			continue
		}

		if key == "present" || key == "linkField" {
			member.report(advisory, "is a historical validation omitted from the current CMA field contract")

			continue
		}

		if key == "allowedResources" {
			member.report(advisory, "belongs on a Rich Text resource node beside validations. ResourceLink fields use the Terraform allowed_resources attribute")

			continue
		}

		if _, ok := fieldTypes[key]; !ok {
			if !member.suggestKey(key, names) {
				member.report(unfamiliar, "is an unrecognized validation name")
			}

			continue
		}

		knownRules++

		member.checkApplicability(key, ctx)
		member.checkValue(key, ctx)
	}

	if knownRules > 1 {
		p.report(invalid, "combines validation rules. Use a separate object for each rule")
	}

	_, hasMessage := members["message"]
	if !p.open && (len(members) == 0 || (len(members) == 1 && hasMessage)) {
		p.report(invalid, "contains no validation rule")
	}
}

package rules

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

// ContentTypeFieldValidation checks authored resource and validation objects.
func ContentTypeFieldValidation() []tflint.Rule {
	return []tflint.Rule{&rule{schemas: providerSchemas{roots: make(map[string]*schemaResult)}}}
}

type rule struct {
	tflint.DefaultRule

	schemas providerSchemas
}

func (r *rule) Name() string              { return "contentful_field_validation" }
func (r *rule) Enabled() bool             { return true }
func (r *rule) Severity() tflint.Severity { return tflint.ERROR }

func (r *rule) Check(runner tflint.Runner) error {
	resources, err := contentfulResources(runner)
	if err != nil || len(resources) == 0 {
		return err
	}

	installed, err := r.schemas.forRoot(runner)
	if err != nil {
		return err
	}

	wire, err := validationSchema()
	if err != nil {
		return err
	}

	source := reader{runner: runner}
	for _, resource := range resources {
		issues, err := source.checkResource(resource, installed, wire)
		if err != nil {
			return err
		}

		for _, issue := range issues {
			err := runner.EmitIssue(r, resource.Labels[0]+"."+resource.Labels[1]+"."+issue.message, issue.loc)
			if err != nil {
				return fmt.Errorf("report validation: %w", err)
			}
		}
	}

	return nil
}

type finding struct {
	message string
	loc     hcl.Range
}

type position struct {
	value

	wire *jsonschema.Schema

	path   string
	issues *[]finding
}

func (p position) report(msg string) {
	*p.issues = append(*p.issues, finding{p.path + " " + msg, p.loc})
}

func (p position) child(key string, item value) position {
	p.value = item
	p.path += "." + key

	return p
}

func (p position) index(i int, item value) position {
	p.value = item
	p.path = fmt.Sprintf("%s[%d]", p.path, i)

	return p
}

func (p position) expect(description string) {
	if _, unknown := p.data.(unknown); !unknown {
		p.report("must be " + description)
	}
}

func (p position) list() array {
	items, ok := p.data.(array)
	if !ok {
		p.expect("an array")
	}

	return items
}

func (p position) unsupported(key string, names []string, schemaName string) {
	if p.keyLoc.Filename != "" {
		p.loc = p.keyLoc
	}

	msg := "is unsupported by the " + schemaName
	if match := correction(key, names); match != "" {
		msg += fmt.Sprintf(". Did you mean %q?", match)
	}

	p.report(msg)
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

func (p position) checkFields(space string, fieldsShape projection) {
	items, _ := p.data.(array)
	for i, field := range items {
		fieldPosition := p.index(i, field)
		fieldShape := fieldsShape.element(i)

		if fieldShape.hasJSONValidations() {
			fieldPosition.checkOwner(space)
		}

		members, _ := field.data.(object)
		if item, ok := members["items"]; ok && fieldShape.member("items").hasJSONValidations() {
			fieldPosition.child("items", item).checkItem(space, members["type"])
		}
	}
}

func (p projection) hasJSONValidations() bool {
	typ := p.member("validations").typ
	if typ.IsTupleType() {
		return slices.ContainsFunc(typ.TupleElementTypes(), cty.String.Equals)
	}

	return (typ.IsListType() || typ.IsSetType()) && typ.ElementType() == cty.String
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

	target := p.child("validations", validations)
	if parent != "Array" && slices.Contains(strings.Fields(knownFieldTypes), parent) {
		target.report("requires an enclosing Array field")
	}

	p.checkOwner(space)
}

func (p position) checkOwner(space string) {
	field, _ := p.data.(object)

	validations, ok := field["validations"]
	if !ok {
		return
	}

	fieldType, _ := field["type"].data.(string)
	linkType, _ := field["link_type"].data.(string)
	// An omitted/null optional validations attribute is valid Terraform.
	if validations.data == nil {
		return
	}

	items, ok := validations.data.(array)
	if !ok {
		return
	}
	// Preserve indexes and defer semantic checks for unknown values and
	// representation errors already diagnosed against the installed type.
	payloads := make(array, len(items))
	for i, val := range items {
		payloads[i] = value{data: unknown{}, loc: val.loc}
		if payload, ok := val.data.(encodedRule); ok {
			payloads[i] = payload.value
		}
	}

	validations.data = payloads
	member := p.child("validations", validations)

	ctx := owner{fieldType: fieldType, linkType: linkType, space: space}
	if fieldType == "RichText" {
		ctx.enabled = member.enabledResources()
	}

	member.checkList(ctx)
}

func (p position) checkList(ctx owner) {
	items := p.list()
	for i, validation := range items {
		member := p.index(i, validation)

		member.checkStructure(p.wire)
		member.checkRule(ctx, p.wire)
	}

	for name, where := range ctx.enabled {
		if !slices.ContainsFunc(items, func(item value) bool { return mayConfigureResource(item, name) }) {
			where.report("requires nodes." + name + ".allowedResources")
		}
	}
}

func (p position) checkRule(ctx owner, schema *jsonschema.Schema) {
	members, _ := p.data.(object)
	for key, val := range members {
		if property(schema, key) == nil {
			continue
		}

		member := p.child(key, val)
		if ctx.node == "" {
			member.checkApplicability(key, ctx)
		}

		member.checkValue(key, ctx)
	}
}

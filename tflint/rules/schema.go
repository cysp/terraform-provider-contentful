package rules

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/cysp/terraform-provider-contentful/schemas/fieldvalidation"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"github.com/zclconf/go-cty/cty"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

//go:embed native_type.json
var nativeTypeJSON []byte

type validationSchemas struct {
	wire   *jsonschema.Schema
	native cty.Type
}

// Compile the provider's embedded document once. We use typed schema failures
// to attach TFLint diagnostics to the original HCL key or value expression.
//
//nolint:gochecknoglobals // Immutable compiled schema.
var validationSchema = sync.OnceValues(func() (*validationSchemas, error) {
	const uri = "urn:contentful:content-type-field-validation"

	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(fieldvalidation.SchemaJSON()))
	if err != nil {
		return nil, fmt.Errorf("read field validation schema: %w", err)
	}

	compiler := jsonschema.NewCompiler()

	err = compiler.AddResource(uri, doc)
	if err != nil {
		return nil, fmt.Errorf("register field validation schema: %w", err)
	}

	schema, err := compiler.Compile(uri)
	if err != nil {
		return nil, fmt.Errorf("compile field validation schema: %w", err)
	}

	var native cty.Type

	err = json.Unmarshal(nativeTypeJSON, &native)
	if err != nil {
		return nil, fmt.Errorf("read native validation type: %w", err)
	}

	return &validationSchemas{wire: schema, native: native}, nil
})

// Walk the compiled schema alongside the instance to recover candidate
// spellings and project each JSON Pointer back onto HCL source.
func property(schema *jsonschema.Schema, key string) *jsonschema.Schema {
	if schema == nil {
		return nil
	}

	if target := schema.Properties[key]; target != nil {
		return target
	}

	if target := property(schema.Ref, key); target != nil {
		return target
	}

	if target := property(schema.Then, key); target != nil {
		return target
	}

	return property(schema.Else, key)
}

func propertyNames(schema *jsonschema.Schema) []string {
	if schema == nil {
		return nil
	}

	names := slices.Sorted(maps.Keys(schema.Properties))
	names = append(names, propertyNames(schema.Ref)...)
	names = append(names, propertyNames(schema.Then)...)
	names = append(names, propertyNames(schema.Else)...)
	slices.Sort(names)

	return slices.Compact(names)
}

func itemSchema(schema *jsonschema.Schema) *jsonschema.Schema {
	for schema != nil {
		if schema.Items2020 != nil {
			return schema.Items2020
		}

		schema = schema.Ref
	}

	return nil
}

// The schema engine consumes JSON. Unknown leaves use a null placeholder,
// whose value diagnostics are discarded using the original HCL tree. The
// containing object's known member names and siblings still receive checks.
func (v value) instance() any {
	switch data := v.data.(type) {
	case object:
		m := make(map[string]any, len(data))
		for key, child := range data {
			m[key] = child.instance()
		}

		return m
	case array:
		items := make([]any, len(data))
		for i, child := range data {
			items[i] = child.instance()
		}

		return items
	case *big.Float:
		return json.Number(data.Text('g', -1))
	case unknown, invalidJSON:
		return nil
	default:
		return data
	}
}

func (p position) checkStructure(schema *jsonschema.Schema) {
	err := schema.Validate(p.instance())
	if failure, ok := errors.AsType[*jsonschema.ValidationError](err); ok {
		p.schemaFailure(schema, failure)
	}
}

func (p position) schemaFailure(root *jsonschema.Schema, failure *jsonschema.ValidationError) {
	if len(failure.Causes) != 0 {
		for _, cause := range failure.Causes {
			p.schemaFailure(root, cause)
		}

		return
	}

	target, schema := p.schemaLocation(root, failure.InstanceLocation)
	members, _ := target.data.(object)

	switch reason := failure.ErrorKind.(type) {
	case *kind.AdditionalProperties:
		target.additionalProperties(schema, reason.Properties)
	case *kind.Required:
		if !target.open {
			for _, key := range reason.Missing {
				target.report(invalid, "requires "+key)
			}
		}
	case *kind.MinProperties:
		if !target.open {
			target.report(invalid, "contains no validation rule")
		}
	case *kind.MaxProperties:
		// Removing unsupported keys may leave a valid single selector.
		count := 0

		for key := range members {
			if key != "message" && property(schema, key) != nil {
				count++
			}
		}

		if count > 1 {
			target.report(invalid, "combines validation rules. Use a separate object for each rule")
		}
	case *kind.Type:
		target.expect(typeList(reason.Want))
	case *kind.MinItems:
		target.expect("a nonempty array")
	case *kind.MinLength:
		target.expect("a nonempty string")
	default:
		if _, unresolved := target.data.(unknown); !unresolved {
			target.report(invalid, reason.LocalizedString(message.NewPrinter(language.English)))
		}
	}
}

func (p position) schemaLocation(schema *jsonschema.Schema, path []string) (position, *jsonschema.Schema) {
	target := p
	for _, token := range path {
		switch data := target.data.(type) {
		case object:
			target = target.child(token, data[token])
			schema = property(schema, token)
		case array:
			index, _ := strconv.Atoi(token) // Array index emitted by the schema engine.
			target = target.index(index, data[index])
			schema = itemSchema(schema)
		}
	}

	for schema != nil && schema.Ref != nil && len(schema.Properties) == 0 {
		schema = schema.Ref
	}

	return target, schema
}

func (p position) additionalProperties(schema *jsonschema.Schema, keys []string) {
	members, _ := p.data.(object)
	candidates := schema
	conditional := schema != nil && schema.If != nil

	uncertain := conditional && p.unknownCondition(schema.If)
	if conditional && !uncertain {
		candidates = schema.Else
		if schema.If.Validate(p.instance()) == nil {
			candidates = schema.Then
		}
	}

	for _, key := range keys {
		child := p.child(key, members[key])
		// When the discriminator is unknown, a conditional member could
		// still be valid. Its own known value must fit its declared shape.
		if uncertain {
			if allowed := property(schema, key); allowed != nil {
				child.checkStructure(allowed)

				continue
			}
		}

		child.unsupported(key, propertyNames(candidates), "validation schema")
	}
}

// Conditions in the shared schema depend on member presence or a member's
// constant value. A dynamic key can supply an otherwise missing discriminator.
func (p position) unknownCondition(condition *jsonschema.Schema) bool {
	members, _ := p.data.(object)
	for key := range condition.Properties {
		child, present := members[key]

		_, unresolved := child.data.(unknown)
		if unresolved || (!present && p.open) {
			return true
		}
	}

	return false
}

func typeList(types []string) string {
	if len(types) > 1 && types[0] == "null" {
		types = append(slices.Clone(types[1:]), "null")
	}

	words := strings.Join(types, " or ")
	if strings.HasPrefix(words, "array") || strings.HasPrefix(words, "object") || strings.HasPrefix(words, "integer") {
		return "an " + words
	}

	return "a " + words
}

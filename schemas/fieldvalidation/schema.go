// Package fieldvalidation validates the JSON structure of a Content Type
// field or Array item rule. The schema also works with other Draft 2020-12
// implementations. Callers supply any checks that depend on field context.
package fieldvalidation

import (
	_ "embed"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

//go:embed schema.json
var document string

// SchemaJSON returns the standalone schema for consumers inspecting partial inputs.
func SchemaJSON() string { return document }

//nolint:gochecknoglobals // The immutable embedded schema is compiled once per process.
var compiled = sync.OnceValues(func() (*jsonschema.Schema, error) {
	const uri = "urn:contentful:content-type-field-validation"

	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(document))
	if err != nil {
		return nil, fmt.Errorf("decode embedded validation schema: %w", err)
	}

	compiler := jsonschema.NewCompiler()

	err = compiler.AddResource(uri, doc)
	if err != nil {
		return nil, fmt.Errorf("load embedded validation schema: %w", err)
	}

	return compiler.Compile(uri)
})

// Problem locates a structural error using unescaped JSON Pointer tokens.
// An empty path identifies the complete rule. Detail describes the value there.
type Problem struct {
	Path   []string
	Detail string
}

// Validate checks a decoded JSON value without modifying it. Use json.Number
// when decoding to preserve the precision of numeric input.
func Validate(value any) ([]Problem, error) {
	schema, err := compiled()
	if err != nil {
		return nil, err
	}

	err = schema.Validate(value)
	if err == nil {
		return nil, nil
	}

	validation, ok := errors.AsType[*jsonschema.ValidationError](err)
	if !ok {
		return nil, fmt.Errorf("validate JSON rule: %w", err)
	}

	problems := structuralProblems(validation)
	slices.SortFunc(problems, func(left, right Problem) int {
		if order := slices.Compare(left.Path, right.Path); order != 0 {
			return order
		}

		return strings.Compare(left.Detail, right.Detail)
	})

	return problems, nil
}

// Report the exact unsupported keys. A second selector-count error is useful
// only when removing those keys would still leave too many selectors.
func structuralProblems(validation *jsonschema.ValidationError) []Problem {
	var problems []Problem

	type excessProperties struct {
		path []string
		over int
	}

	var excess []excessProperties

	unsupported := map[string]int{}

	for failure := range leaves(validation) {
		location := failure.InstanceLocation
		switch reason := failure.ErrorKind.(type) {
		case *kind.MaxProperties:
			excess = append(excess, excessProperties{path: location, over: reason.Got - reason.Want})
		case *kind.AdditionalProperties:
			unsupported[fmt.Sprintf("%q", location)] += len(reason.Properties)
			for _, key := range reason.Properties {
				problems = append(problems, Problem{Path: append(slices.Clone(location), key), Detail: "is an unsupported member of this validation schema."})
			}
		case *kind.Required:
			for _, key := range reason.Missing {
				problems = append(problems, Problem{Path: append(slices.Clone(location), key), Detail: "is required but missing."})
			}
		default:
			problems = append(problems, Problem{Path: location, Detail: problemDetail(reason)})
		}
	}

	for _, count := range excess {
		if count.over > unsupported[fmt.Sprintf("%q", count.path)] {
			problems = append(problems, Problem{Path: count.path, Detail: "requires one validation rule per object, got multiple selectors."})
		}
	}

	return problems
}

func leaves(failure *jsonschema.ValidationError) iter.Seq[*jsonschema.ValidationError] {
	return func(yield func(*jsonschema.ValidationError) bool) {
		if len(failure.Causes) == 0 {
			yield(failure)

			return
		}

		for _, cause := range failure.Causes {
			for leaf := range leaves(cause) {
				if !yield(leaf) {
					return
				}
			}
		}
	}
}

func problemDetail(failure jsonschema.ErrorKind) string {
	switch reason := failure.(type) {
	case *kind.Type:
		wanted := reason.Want
		if len(wanted) > 1 && wanted[0] == "null" {
			wanted = append(slices.Clone(wanted[1:]), "null")
		}

		return fmt.Sprintf("requires %s, got %s.", strings.Join(wanted, " or "), reason.Got)
	case *kind.MinProperties:
		return "requires a validation rule, got no rule."
	case *kind.MinItems:
		return "requires a nonempty array, got an empty array."
	case *kind.MinLength:
		return "requires a nonempty string, got an empty string."
	default:
		return reason.LocalizedString(message.NewPrinter(language.English))
	}
}

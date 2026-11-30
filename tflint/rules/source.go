// Package rules checks Content Type validation definitions in Terraform configuration.
package rules

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function/stdlib"
)

// value retains the expression to highlight even when only part of an object is
// known. A dynamic object key can supply a missing member, hence the open flag.
type value struct {
	data   any
	loc    hcl.Range
	keyLoc hcl.Range
	open   bool
}

type (
	unknown     struct{}
	invalidJSON struct{}
	object      map[string]value
	nativeRule  object // An object supplied directly as a validations element.
	array       []value
)

type projection int

const (
	jsonValue projection = iota
	fieldsList
	fieldObject
	itemsObject
	validationsList
	validationElement
)

func (p projection) member(key string) (projection, bool) {
	if p == fieldObject || p == itemsObject {
		switch key {
		case "type", "link_type":
			return jsonValue, true
		case "items":
			return itemsObject, p == fieldObject
		case "validations":
			return validationsList, true
		default:
			return jsonValue, false
		}
	}

	return jsonValue, true
}

func (p projection) element() projection {
	if p == fieldsList {
		return fieldObject
	}

	if p == validationsList {
		return validationElement
	}

	return jsonValue
}

type reader struct {
	runner   tflint.Runner
	locals   map[string]hcl.Expression
	visiting map[string]bool
}

// inspect follows literal constructors before evaluating expressions. In
// particular, jsonencode can turn a partially known object into one unknown
// string. Each value is read by exactly one path.
func (r *reader) inspect(expr hcl.Expression, shape projection) (value, error) {
	traversal, diags := hcl.AbsTraversalForExpr(expr)
	if !diags.HasErrors() && len(traversal) == 2 && traversal.RootName() == "local" {
		if attr, ok := traversal[1].(hcl.TraverseAttr); ok {
			return r.local(attr.Name, expr, shape)
		}
	}

	if shape == validationElement {
		call, diags := hcl.ExprCall(expr)
		if !diags.HasErrors() && call.Name == "jsonencode" && len(call.Arguments) == 1 {
			return r.inspect(call.Arguments[0], jsonValue)
		}

		pairs, diags := hcl.ExprMap(expr)
		if !diags.HasErrors() {
			return r.inspectObject(pairs, expr.Range(), shape)
		}

		return r.evaluated(expr, shape)
	}

	list, diags := hcl.ExprList(expr)
	if !diags.HasErrors() {
		items := make(array, len(list))
		for i, child := range list {
			item, err := r.inspect(child, shape.element())
			if err != nil {
				return value{}, err
			}

			items[i] = item
		}

		return value{data: items, loc: expr.Range()}, nil
	}

	pairs, diags := hcl.ExprMap(expr)
	if !diags.HasErrors() {
		return r.inspectObject(pairs, expr.Range(), shape)
	}

	return r.evaluated(expr, shape)
}

// Inspect a direct local reference in the current module. Evaluating an
// encoded local through the host would discard its keys when any value is unknown.
func (r *reader) local(name string, expr hcl.Expression, shape projection) (value, error) {
	if r.locals == nil {
		body, err := r.runner.GetModuleContent(&hclext.BodySchema{
			Blocks: []hclext.BlockSchema{{Type: "locals", Body: &hclext.BodySchema{Mode: hclext.SchemaJustAttributesMode}}},
		}, nil)
		if err != nil {
			return value{}, fmt.Errorf("read local definitions: %w", err)
		}

		r.locals = map[string]hcl.Expression{}
		r.visiting = map[string]bool{}

		for _, block := range body.Blocks {
			for key, attr := range block.Body.Attributes {
				r.locals[key] = attr.Expr
			}
		}
	}

	def, found := r.locals[name]
	if !found {
		return r.evaluated(expr, shape)
	}

	if r.visiting[name] {
		return value{data: unknown{}, loc: expr.Range()}, nil
	}

	r.visiting[name] = true
	defer delete(r.visiting, name)

	return r.inspect(def, shape)
}

func (r *reader) evaluated(expr hcl.Expression, shape projection) (value, error) {
	val, err := r.evaluate(expr)
	if err != nil {
		return value{}, err
	}

	return fromTerraform(val, expr.Range(), shape), nil
}

func (r *reader) inspectObject(pairs []hcl.KeyValuePair, loc hcl.Range, shape projection) (value, error) {
	members := object{}
	result := value{data: members, loc: loc}

	for _, pair := range pairs {
		key, err := r.evaluate(pair.Key)
		if err != nil {
			return value{}, err
		}

		if key.IsMarked() || !key.IsKnown() || key.IsNull() || key.Type() != cty.String {
			result.open = true

			continue
		}

		name := key.AsString()

		next, wanted := shape.member(name)
		if !wanted {
			continue
		}

		child, err := r.inspect(pair.Value, next)
		if err != nil {
			return value{}, err
		}

		child.keyLoc = pair.Key.Range()
		members[name] = child
	}

	if shape == validationElement {
		result.data = nativeRule(members)
	}

	return result, nil
}

func (r *reader) evaluate(expr hcl.Expression) (cty.Value, error) {
	// This also preserves HCL's literal interpretation of unquoted object keys.
	// A non-nil context preserves Terraform interpolation in .tf.json.
	val, diags := expr.Value(&hcl.EvalContext{})
	if !diags.HasErrors() {
		return val, nil
	}

	err := r.runner.EvaluateExpr(expr, &val, nil)
	if err != nil {
		return cty.NilVal, fmt.Errorf("evaluate %s: %w", expr.Range(), err)
	}

	return val, nil
}

func fromTerraform(val cty.Value, loc hcl.Range, shape projection) value {
	result := value{loc: loc}

	switch {
	case val.IsMarked(), !val.IsKnown():
		result.data = unknown{}
	case shape == validationElement && (val.IsNull() || !val.Type().IsObjectType() && !val.Type().IsMapType()):
		result.data = invalidJSON{}

		if val.Type() == cty.String && !val.IsNull() {
			decoded, err := stdlib.JSONDecode(val)
			if err == nil {
				return fromTerraform(decoded, loc, jsonValue)
			}
		}
	case val.IsNull():
	case val.Type().IsObjectType(), val.Type().IsMapType():
		members := object{}

		for key, child := range val.Elements() {
			name := key.AsString()
			if next, wanted := shape.member(name); wanted {
				members[name] = fromTerraform(child, loc, next)
			}
		}

		result.data = members
		if shape == validationElement {
			result.data = nativeRule(members)
		}
	case val.Type().IsListType(), val.Type().IsTupleType(), val.Type().IsSetType():
		items := array{}
		for _, child := range val.Elements() {
			items = append(items, fromTerraform(child, loc, shape.element()))
		}

		result.data = items
	case val.Type() == cty.Number:
		result.data = val.AsBigFloat()
	case val.Type() == cty.String:
		result.data = val.AsString()
	case val.Type() == cty.Bool:
		result.data = val.True()
	}

	return result
}

var errUnresolved = errors.New("validation is not fully known")

// MarshalJSON compares complete validation objects without their HCL locations.
// encoding/json orders map keys and calls this method for each child.
func (v value) MarshalJSON() ([]byte, error) {
	if v.open {
		return nil, errUnresolved
	}

	switch data := v.data.(type) {
	case unknown, invalidJSON:
		return nil, errUnresolved
	case *big.Float:
		if data.Sign() == 0 {
			return []byte("0"), nil
		}

		return []byte(data.Text('g', -1)), nil
	default:
		encoded, err := json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("encode validation: %w", err)
		}

		return encoded, nil
	}
}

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
	unknown                    struct{}
	invalidJSON                struct{}
	incompatibleRepresentation struct{}
	object                     map[string]value
	encodedRule                struct{ value } // Decoded payload at a declared string validation site.
	array                      []value
)

type site int

const (
	ordinary site = iota
	fieldsList
	fieldObject
	itemsObject
	validationsList
	validationElement
)

// Only these two paths in a Content Type resource can carry the JSON overlay.
// All other attributes use the installed Terraform type alone.
type projection struct {
	typ  cty.Type
	site site
}

func (p projection) member(key string) projection {
	var next projection

	switch {
	case p.typ.IsObjectType() && p.typ.HasAttribute(key):
		next.typ = p.typ.AttributeType(key)
	case p.typ.IsMapType():
		next.typ = p.typ.ElementType()
	}

	switch {
	case p.site == fieldObject && key == "items":
		next.site = itemsObject
	case (p.site == fieldObject || p.site == itemsObject) && key == "validations":
		next.site = validationsList
	}

	return next
}

func (p projection) element(index int) projection {
	var next projection

	switch {
	case p.typ.IsListType(), p.typ.IsSetType():
		next.typ = p.typ.ElementType()
	case p.typ.IsTupleType() && index < p.typ.Length():
		next.typ = p.typ.TupleElementType(index)
	}

	switch p.site {
	case fieldsList:
		next.site = fieldObject
	case validationsList:
		next.site = validationElement
	case ordinary, fieldObject, itemsObject, validationElement:
		// Only the two modelled collections introduce validation paths.
	}

	return next
}

// Even an unknown value can have a type which the validation site cannot accept.
func (p projection) unknownValue(typ cty.Type) any {
	if p.site != validationElement || typ == cty.DynamicPseudoType {
		return unknown{}
	}

	switch {
	case p.typ == cty.String && typ != cty.String:
		return incompatibleRepresentation{}
	case p.typ.IsObjectType() && !typ.IsObjectType() && !typ.IsMapType():
		return incompatibleRepresentation{}
	default:
		return unknown{}
	}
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
	if shape.typ == cty.DynamicPseudoType {
		return value{data: unknown{}, loc: expr.Range()}, nil
	}

	traversal, diags := hcl.AbsTraversalForExpr(expr)
	if !diags.HasErrors() && len(traversal) == 2 && traversal.RootName() == "local" {
		if attr, ok := traversal[1].(hcl.TraverseAttr); ok {
			return r.local(attr.Name, expr, shape)
		}
	}

	if shape.site == validationElement && (shape.typ == cty.String || shape.typ.IsObjectType()) {
		call, diags := hcl.ExprCall(expr)
		if !diags.HasErrors() && call.Name == "jsonencode" && len(call.Arguments) == 1 {
			return r.jsonEncodedRule(call.Arguments[0], expr.Range(), shape.typ)
		}
	}

	list, diags := hcl.ExprList(expr)
	if !diags.HasErrors() {
		items := make(array, len(list))
		for i, child := range list {
			item, err := r.inspect(child, shape.element(i))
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

func (r *reader) jsonEncodedRule(argument hcl.Expression, loc hcl.Range, want cty.Type) (value, error) {
	if want.IsObjectType() {
		// The result is a string even when the encoded value is unknown.
		return value{data: incompatibleRepresentation{}, loc: loc}, nil
	}

	payload, err := r.inspect(argument, projection{})

	return value{data: encodedRule{payload}, loc: loc}, err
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

		if shape.typ.IsObjectType() && !shape.typ.HasAttribute(name) {
			members[name] = value{data: unknown{}, keyLoc: pair.Key.Range(), loc: pair.Value.Range()}

			continue
		}

		child, err := r.inspect(pair.Value, shape.member(name))
		if err != nil {
			return value{}, err
		}

		child.keyLoc = pair.Key.Range()
		members[name] = child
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
	case val.IsMarked():
		result.data = unknown{}
	case !val.IsKnown():
		result.data = shape.unknownValue(val.Type())
	case shape.site == validationElement && shape.typ == cty.String && val.Type() == cty.String && !val.IsNull():
		payload := value{data: invalidJSON{}, loc: loc}

		decoded, err := stdlib.JSONDecode(val)
		if err == nil {
			payload = fromTerraform(decoded, loc, projection{})
		}

		result.data = encodedRule{payload}
	case val.IsNull():
	case val.Type().IsObjectType(), val.Type().IsMapType():
		members := object{}

		for key, child := range val.Elements() {
			name := key.AsString()
			members[name] = fromTerraform(child, loc, shape.member(name))
		}

		result.data = members
	case val.Type().IsListType(), val.Type().IsTupleType(), val.Type().IsSetType():
		items := array{}
		for _, child := range val.Elements() {
			items = append(items, fromTerraform(child, loc, shape.element(len(items))))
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

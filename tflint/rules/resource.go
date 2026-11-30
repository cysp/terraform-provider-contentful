package rules

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	tfjson "github.com/hashicorp/terraform-json"
	tfaddr "github.com/hashicorp/terraform-registry-address"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

func contentfulResources(runner tflint.Runner) (hclext.Blocks, error) {
	requirements := hclext.BlockSchema{Type: "required_providers", Body: &hclext.BodySchema{Mode: hclext.SchemaJustAttributesMode}}
	terraform := hclext.BlockSchema{Type: "terraform", Body: &hclext.BodySchema{Blocks: []hclext.BlockSchema{requirements}}}

	reqs, err := runner.GetModuleContent(&hclext.BodySchema{Blocks: []hclext.BlockSchema{terraform}}, nil)
	if err != nil {
		return nil, fmt.Errorf("read required providers: %w", err)
	}

	names := map[string]bool{}

	for _, block := range reqs.Blocks {
		for _, req := range block.Body.Blocks {
			for name, attr := range req.Body.Attributes {
				if isContentfulSource(attr.Expr) {
					names[name] = true
				}
			}
		}
	}

	if len(names) == 0 {
		return nil, nil
	}

	files, err := runner.GetFiles()
	if err != nil {
		return nil, fmt.Errorf("read module resources: %w", err)
	}

	// Discover names (including typos) in source, then ask TFLint for the
	// effective arguments. Its merge retains per-attribute override ranges and
	// the base provider binding when an override only replaces fields.
	resource := hclext.BlockSchema{Type: "resource", LabelNames: []string{"type", "name"}, Body: argumentSchema(files)}

	body, err := runner.GetModuleContent(&hclext.BodySchema{Blocks: []hclext.BlockSchema{resource}}, &tflint.GetModuleContentOption{ExpandMode: tflint.ExpandModeNone})
	if err != nil {
		return nil, fmt.Errorf("read effective resource arguments: %w", err)
	}

	var resources hclext.Blocks

	for _, block := range body.Blocks {
		if names[localProvider(block)] {
			resources = append(resources, block)
		}
	}

	return resources, nil
}

func argumentSchema(files map[string]*hcl.File) *hclext.BodySchema {
	names := map[string]bool{}

	for _, file := range files {
		body, _, _ := file.Body.PartialContent(&hcl.BodySchema{Blocks: []hcl.BlockHeaderSchema{{Type: "resource", LabelNames: []string{"type", "name"}}}})
		for _, block := range body.Blocks {
			attrs, _ := block.Body.JustAttributes() // HCL returns attributes alongside nested blocks.
			for name := range attrs {
				names[name] = true
			}
		}
	}

	var schema hclext.BodySchema
	for name := range names {
		schema.Attributes = append(schema.Attributes, hclext.AttributeSchema{Name: name})
	}

	return &schema
}

func isContentfulSource(expr hcl.Expression) bool {
	pairs, _ := hcl.ExprMap(expr)
	for _, pair := range pairs {
		key, diags := pair.Key.Value(nil)
		if diags.HasErrors() || key.Type() != cty.String || key.IsNull() || !key.IsKnown() || key.AsString() != "source" {
			continue
		}

		val, diags := pair.Value.Value(nil)
		if diags.HasErrors() || val.Type() != cty.String || val.IsNull() || !val.IsKnown() {
			return false
		}

		addr, err := tfaddr.ParseProviderSource(val.AsString())

		return err == nil && addr.String() == providerAddress
	}
	// An undeclared source defaults to the hashicorp namespace.
	return false
}

func localProvider(block *hclext.Block) string {
	attr := block.Body.Attributes["provider"]
	if attr == nil {
		name, _, _ := strings.Cut(block.Labels[0], "_")

		return name
	}

	const aliasedProviderParts = 2

	traversal, diags := hcl.AbsTraversalForExpr(attr.Expr)
	if !diags.HasErrors() {
		switch len(traversal) {
		case 1:
			return traversal.RootName()
		case aliasedProviderParts:
			if _, ok := traversal[1].(hcl.TraverseAttr); ok {
				return traversal.RootName()
			}
		}
	}
	// Quoted provider references in legacy HCL and Terraform JSON syntax.
	val, d := attr.Expr.Value(nil)
	if !d.HasErrors() && val.Type() == cty.String && !val.IsNull() && val.IsKnown() {
		parts := strings.Split(val.AsString(), ".")
		if len(parts) == 1 || len(parts) == aliasedProviderParts && hclsyntax.ValidIdentifier(parts[1]) {
			return parts[0]
		}
	}

	return ""
}

func (r *reader) checkResource(block *hclext.Block, installed *tfjson.ProviderSchema, wire *jsonschema.Schema) ([]finding, error) {
	kind := block.Labels[0]

	schema := installed.ResourceSchemas[kind]
	if schema == nil {
		return []finding{{invalid, "resource type is unsupported by the installed Contentful provider", block.LabelRanges[0]}}, nil
	}

	if schema.Block == nil {
		return nil, fmt.Errorf("%w: installed schema for %s is missing its block", errInvalidSchema, kind)
	}

	var issues []finding

	space := ""

	var (
		fields     position
		fieldShape projection
	)

	for name, attr := range block.Body.Attributes {
		if terraformMeta(name) || schema.Block.NestedBlocks[name] != nil {
			continue
		}

		pos := position{keyLoc: attr.NameRange, wire: wire, path: name, issues: &issues}

		decl, ok := schema.Block.Attributes[name]
		if !ok {
			pos.unsupported(name, slices.Sorted(maps.Keys(schema.Block.Attributes)), "installed Contentful provider schema")

			continue
		}

		typ, err := attributeType(decl)
		if err != nil {
			return nil, fmt.Errorf("schema for %s.%s: %w", kind, name, err)
		}

		shape := projection{typ: typ}
		if kind == "contentful_content_type" && name == "fields" {
			shape.site = fieldsList
		}

		val, err := r.inspect(attr.Expr, shape)
		if err != nil {
			return nil, err
		}

		pos.value = val
		pos.checkTerraform(shape)

		if shape.site == fieldsList {
			fields = pos
			fieldShape = shape
		}

		if name == "space_id" {
			space, _ = val.data.(string)
		}
	}

	if fieldShape.site == fieldsList {
		fields.checkFields(space, fieldShape)
	}

	return issues, nil
}

func terraformMeta(name string) bool {
	switch name {
	case "count", "for_each", "depends_on", "provider", "lifecycle", "connection", "provisioner", "dynamic", "_":
		return true
	default:
		return false
	}
}

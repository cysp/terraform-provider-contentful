package rules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	tfjson "github.com/hashicorp/terraform-json"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

const (
	providerAddress = "registry.terraform.io/cysp/contentful"
	schemaEnv       = "TFLINT_CONTENTFUL_PROVIDER_SCHEMA"
)

var (
	errRootMissing   = errors.New("cannot locate Terraform root containing the Contentful resource")
	errInvalidSchema = errors.New("invalid Terraform provider schema")
)

type schemaResult struct {
	schema *tfjson.ProviderSchema
	err    error
}

// The two rules and all visited modules of a root share its provider selection.
type providerSchemas struct {
	mu    sync.Mutex
	roots map[string]*schemaResult
}

func (s *providerSchemas) forRoot(runner tflint.Runner) (*tfjson.ProviderSchema, error) {
	root, err := rootDirectory(runner)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if result := s.roots[root]; result != nil {
		return result.schema, result.err
	}

	schema, err := loadProviderSchema(root)
	s.roots[root] = &schemaResult{schema: schema, err: err}

	return schema, err
}

func rootDirectory(runner tflint.Runner) (string, error) {
	// TFLint reports source ranges relative to its original directory, even
	// with --chdir and --recursive. Child modules share this root's schema.
	body, err := runner.GetModuleContent(&hclext.BodySchema{Blocks: []hclext.BlockSchema{
		{Type: "terraform"}, {Type: "module", LabelNames: []string{"name"}}, {Type: "resource", LabelNames: []string{"type", "name"}},
	}}, &tflint.GetModuleContentOption{ModuleCtx: tflint.RootModuleCtxType, ExpandMode: tflint.ExpandModeNone})
	if err != nil {
		return "", fmt.Errorf("locate Terraform root: %w", err)
	}

	if len(body.Blocks) == 0 {
		return "", errRootMissing
	}

	filename := body.Blocks[0].DefRange.Filename
	if filepath.IsAbs(filename) {
		return filepath.Dir(filename), nil
	}

	base, err := runner.GetOriginalwd()
	if err != nil {
		return "", fmt.Errorf("resolve Terraform root: %w", err)
	}

	return filepath.Join(base, filepath.Dir(filename)), nil
}

func loadProviderSchema(root string) (*tfjson.ProviderSchema, error) {
	data, err := readSchemaExport(root)
	if err != nil {
		return nil, err
	}

	var export tfjson.ProviderSchemas

	err = json.Unmarshal(data, &export)
	if err != nil {
		return nil, fmt.Errorf("decode Terraform provider schema for %s: %w", root, err)
	}

	schema := export.Schemas[providerAddress]
	if schema == nil {
		return nil, fmt.Errorf("%w: export for %s does not contain %s", errInvalidSchema, root, providerAddress)
	}

	return schema, nil
}

func readSchemaExport(root string) ([]byte, error) {
	if file := os.Getenv(schemaEnv); file != "" {
		if !filepath.IsAbs(file) {
			file = filepath.Join(root, file)
		}
		// The practitioner selects the schema export, including absolute paths shared by CI.
		data, err := os.ReadFile(file) //nolint:gosec // User-specified schema input.
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", schemaEnv, err)
		}

		return data, nil
	}

	cmd := exec.CommandContext(context.Background(), "terraform", "providers", "schema", "-json")
	cmd.Dir = root

	data, err := cmd.Output()
	if err != nil {
		detail := ""
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			detail = strings.TrimSpace(string(exit.Stderr))
		}

		return nil, fmt.Errorf("terraform providers schema -json in %s: %w. Initialize this root or set %s to its schema export. %s", root, err, schemaEnv, detail)
	}

	return data, nil
}

func attributeType(attribute *tfjson.SchemaAttribute) (cty.Type, error) {
	if attribute == nil {
		return cty.NilType, fmt.Errorf("%w: missing attribute definition", errInvalidSchema)
	}

	if attribute.AttributeType != cty.NilType {
		return attribute.AttributeType, nil
	}

	nested := attribute.AttributeNestedType
	if nested == nil {
		return cty.NilType, fmt.Errorf("%w: expected type or nested_type", errInvalidSchema)
	}

	members := make(map[string]cty.Type, len(nested.Attributes))
	for name, attr := range nested.Attributes {
		typ, err := attributeType(attr)
		if err != nil {
			return cty.NilType, fmt.Errorf("attribute %s: %w", name, err)
		}

		members[name] = typ
	}

	obj := cty.Object(members)

	switch nested.NestingMode {
	case tfjson.SchemaNestingModeSingle, tfjson.SchemaNestingModeGroup:
		return obj, nil
	case tfjson.SchemaNestingModeList:
		return cty.List(obj), nil
	case tfjson.SchemaNestingModeSet:
		return cty.Set(obj), nil
	case tfjson.SchemaNestingModeMap:
		return cty.Map(obj), nil
	default:
		return cty.NilType, fmt.Errorf("%w: unknown nested attribute mode %q", errInvalidSchema, nested.NestingMode)
	}
}

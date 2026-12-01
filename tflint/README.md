# Lint Contentful resource arguments and Content Type validations

Run TFLint to find misspelled arguments and nested object keys in managed resources from `registry.terraform.io/cysp/contentful`. The ruleset uses the selected provider's Terraform schema. It also checks Contentful JSON payloads when the schema declares a string element at `contentful_content_type.fields[*].validations[*]` or `fields[*].items.validations[*]`. No plan or Contentful token is needed.

## Install

Use Git, TFLint 0.66.0 and Go 1.27.4 for the tested installation. In your Terraform module, save the full Git commit SHA of the ruleset revision you reviewed in `.contentful-tflint-revision`. Commit that file alongside your TFLint configuration. Build the pinned CLI plugin into the module's TFLint plugin directory:

```sh
(
  set -eu
  ruleset_src=$(mktemp -d)
  trap 'rm -rf "$ruleset_src"' EXIT
  git -C "$ruleset_src" init -q
  git -C "$ruleset_src" fetch --depth 1 https://github.com/cysp/terraform-provider-contentful.git \
    "$(cat .contentful-tflint-revision)"
  git -C "$ruleset_src" checkout --quiet --detach FETCH_HEAD
  GOBIN="$PWD/.tflint.d/plugins" go -C "$ruleset_src/tflint" install ./cmd/tflint-ruleset-contentful
)
```

Add this block to `.tflint.hcl`, keeping any other rulesets you already use:

```hcl
plugin "contentful" {
  enabled = true
}
```

Declare `source = "cysp/contentful"` in each module's `required_providers`. The plugin resolves local names and provider aliases there. From an initialized Terraform root, run `tflint`. The first applicable managed resource triggers `terraform providers schema -json` in that root. All visited modules reuse the result for that root within the process. A schema-loading failure stops the check and identifies the missing input.

For repeated or offline runs, export the schema from a root initialized with the same provider selection. Supply that file when linting:

```sh
terraform providers schema -json > provider-schema.json
TFLINT_CONTENTFUL_PROVIDER_SCHEMA=provider-schema.json tflint
```

A relative export path resolves against each linted Terraform root, including with `--chdir` and `--recursive`. An absolute path can be shared by roots using the same selection. Refresh the export after changing the provider version. With an explicit export, linting works in an uninitialized checkout without running Terraform. Installing or initializing providers remains a separate step. Use `tflint --var-file=production.tfvars` to supply variable values.

## Example

With a string validation element in the installed schema, this excerpt defines an Array of Entry links. Even with no value for `var.article_types`, TFLint can see the spelling mistake in the JSON key:

```hcl
fields = [{
  id   = "articles"
  name = "Articles"
  type = "Array"
  items = {
    type      = "Link"
    link_type = "Entry"
    validations = [
      jsonencode({ link_content_type = var.article_types })
    ]
  }
}]
```

The error identifies `fields[0].items.validations[0].link_content_type` and suggests `linkContentType`. Correct the JSON member:

```hcl
validations = [jsonencode({ linkContentType = var.article_types })]
```

Keep `link_type` on the Terraform item. A size bound on the enclosing Array uses its own `validations`, for example `[jsonencode({ size = { min = 1 } })]`. Quoting a nonnumeric bound such as `"banana"` produces an error at `size.min`.

### Native Terraform objects

With an object validation element in the installed schema, write a validation as an HCL object. For example, `validations = [{ size = { max = 80, mx = 4 } }]` contains a valid maximum and a stray key. Terraform can discard `mx` during conversion to the provider's object type. TFLint points to `mx`. Removing it leaves `validations = [{ size = { max = 80 } }]`. [Terraform object conversion](https://developer.hashicorp.com/terraform/language/expressions/type-constraints#conversion-of-complex-types)

The installed provider determines which representation Terraform accepts. The declared field and item element types independently select the vocabulary. A bare object at a string site and a string at an object site each produce a representation error. An Entry-link restriction uses `link_content_type` in a native object and `linkContentType` in a JSON string or `jsonencode` argument. Inside `nodes`, the native path `embedded_resource_inline.allowed_resources` corresponds to `embedded-resource-inline.allowedResources` on the wire. The ruleset checks authored keys and incompatible value types before Terraform can discard extra members. Terraform and the provider check required attributes, selector combinations and lifecycle behavior.

## Diagnostics

The enabled rule `contentful_field_validation` reports errors. Rich Text marks, node types, asset MIME groups and regex flags use Contentful’s known values in both serialized JSON and native HCL. For example, `enabledMarks = ["itlaic", "futureMark"]` inside `jsonencode` produces two errors. The first suggests `italic`. The second identifies the unsupported value. The native selector `enabled_marks` gives the same diagnostics. A new Contentful name may require a ruleset update. Content Type IDs, predefined choices in `in`, and integration-specific resource types remain user-defined.

TFLint normally exits with status 2 for findings. To suppress an individual finding, place the ignore comment immediately above the reported line:

```hcl
validations = [
  # tflint-ignore: contentful_field_validation
  jsonencode({ link_content_type = var.article_types })
]
```

For serialized validation payloads, the ruleset uses the closed authored JSON schema. Unsupported selectors, extra members and unsupported Rich Text node keys produce errors as soon as their names are known. Contentful can store a broader object, including extra members in some Rich Text rules. Newly introduced names can require a provider or ruleset update. Data such as content type IDs, message text and integration-specific resource types remain open within their declared shapes.

## Scope and static evaluation

The provider schema checks cover supplied managed-resource arguments and nested attribute values, including field definitions, Array items and other resources such as webhook headers. Map keys are user data and each mapped value has its declared type. Dynamic attributes accept arbitrary data. Known primitive values follow Terraform conversion rules. Both alternatives require non-null validation elements. An optional null validation list is accepted.

TFLint supplies the effective arguments after merging Terraform override files. Provider configuration, data sources, nested blocks, Terraform meta-arguments, and required or computed-only attribute diagnostics are left to Terraform. Modules checked via `--call-module-type=local` follow TFLint's normal caller attribution. Run TFLint directly in a child module to inspect its module-local findings.

The ruleset follows direct local references and inspects object constructors, lists and `jsonencode` arguments. TFLint evaluates other expressions, including literal JSON strings, comprehensions and supplied variables. A diagnostic points to the member expression where available, or the expression supplying a computed value. The message includes the resource address, field and validation indices, item context, and member path. Keys discarded by an earlier conversion, such as a caller passing a wider object through a typed module variable, are no longer visible in the evaluated value.

A wholly unknown JSON string, a dynamically generated key that TFLint cannot resolve, or a sensitive value can hide details until apply. Known siblings still receive checks. Source-level inspection does not expand every possible result of conditionals, comprehensions or iteration. Contentful checks referenced resources, organization membership, entry contents and uniqueness at publication. See the [constraint inventory and first-party evidence](CONTRACT.md) for accepted forms and differences between the CMA, SDKs and migration tooling.

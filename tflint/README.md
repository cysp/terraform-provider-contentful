# Lint Content Type field validations

Run TFLint in a Terraform module to check `contentful_content_type.fields[*].validations` and `fields[*].items.validations`. Serialized JSON rules receive structural and semantic checks, including nested Rich Text rules. For the provider proposal that accepts native Terraform objects, the ruleset also checks authored attribute names. It runs offline after installation, including before `terraform init`, and needs no Contentful token.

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

Run `tflint` from that directory. Use `tflint --var-file=production.tfvars` to supply variable values. For CI, run the same install command with the committed revision before linting, or reuse the resulting binary on the same OS and architecture. Change the pin and rebuild to update the ruleset.

## Example

This excerpt from a Content Type defines an Array of Entry links. Even with no value for `var.article_types`, TFLint can see the spelling mistake in the JSON key:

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

With the typed provider proposal, write a validation as an HCL object. For example, `validations = [{ size = { max = 80, mx = 4 } }]` contains a valid maximum and a stray key. Terraform can discard `mx` during conversion to the provider's object type. TFLint points to `mx`. Removing it leaves `validations = [{ size = { max = 80 } }]`. [Terraform object conversion](https://developer.hashicorp.com/terraform/language/expressions/type-constraints#conversion-of-complex-types)

The installed provider determines which representation Terraform accepts. The ruleset selects the vocabulary per element. An Entry-link restriction uses `link_content_type` in a native object and `linkContentType` in a JSON string or `jsonencode` argument. Inside `nodes`, the native path `embedded_resource_inline.allowed_resources` corresponds to `embedded-resource-inline.allowedResources` on the wire. Native checks cover extra keys. Terraform and the typed provider check value types, required selectors and their semantics.

## Diagnostics

| TFLint rule | Default | What it reports |
| --- | --- | --- |
| `contentful_field_validation` | Error, enabled | An authored object uses an unsupported name, or a known value contradicts the modeled shape, bound or context. A close spelling match is included with the error. |
| `contentful_field_validation_advisory` | Warning, enabled | Editor and migration conventions, regex compatibility, and likely misspellings in open data values. |

TFLint normally exits with status 2 for findings. To display warnings while failing CI only for errors, run `tflint --minimum-failure-severity=error`. To suppress an individual finding, place the ignore comment immediately above the reported line:

```hcl
validations = [
  # tflint-ignore: contentful_field_validation
  jsonencode({ link_content_type = var.article_types })
]
```

The provider and ruleset use a closed schema for authored validation objects. Unsupported selectors, extra members and unsupported Rich Text node keys produce errors as soon as their names are known. Contentful can store a broader object, including extra members in some Rich Text rules. Newly introduced names can require a provider or ruleset update. Data such as content type IDs, message text and integration-specific resource types remain open within their declared shapes.

## Static evaluation

The ruleset follows direct local references and inspects object constructors, lists and `jsonencode` arguments. TFLint evaluates other expressions, including literal JSON strings, comprehensions and supplied variables. A diagnostic points to the member expression where available, or the expression supplying a computed value. The message includes the resource address, field and validation indices, item context, and member path. Keys discarded by an earlier conversion, such as a caller passing a wider object through a typed module variable, are no longer visible in the evaluated value.

A wholly unknown JSON string, a dynamically generated key that TFLint cannot resolve, or a sensitive value can hide details until apply. Known siblings still receive checks. Source-level inspection does not expand every possible result of conditionals, comprehensions or iteration. Contentful checks referenced resources, organization membership, entry contents and uniqueness at publication. See the [constraint inventory and first-party evidence](CONTRACT.md) for accepted forms, advisory checks and differences between the CMA, SDKs and migration tooling.

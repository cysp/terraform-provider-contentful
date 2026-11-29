# Lint Content Type field validations

Run TFLint in a Terraform module to check the JSON validation objects in `contentful_content_type.fields[*].validations` and `fields[*].items.validations`. The ruleset checks both field-level rules and nested Rich Text rules. It runs offline after installation, including before `terraform init`, and needs no Contentful token.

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

The warning identifies `fields[0].items.validations[0].link_content_type` and suggests `linkContentType`. Correct the JSON member:

```hcl
validations = [jsonencode({ linkContentType = var.article_types })]
```

Keep `link_type` on the Terraform item. A size bound on the enclosing Array uses its own `validations`, for example `[jsonencode({ size = { min = 1 } })]`. Quoting a nonnumeric bound such as `"banana"` produces an error at `size.min`.

## Diagnostics

| TFLint rule | Default | What it reports |
| --- | --- | --- |
| `contentful_field_validation` | Error, enabled | A known rule contradicts a supported wire shape, bound or context, such as `linkContentType` on an Asset link. |
| `contentful_field_validation_advisory` | Warning, enabled | A clear spelling correction, conflicting first-party examples, or a constraint established by migration or editor tooling. |
| `contentful_field_validation_unknown` | Warning, disabled | Unfamiliar validation names without a spelling suggestion. Enable it to review extensions against the current inventory. |

TFLint normally exits with status 2 for findings. To display warnings while failing CI only for errors, run `tflint --minimum-failure-severity=error`. To suppress an individual suggestion, place the ignore comment immediately above the reported line:

```hcl
validations = [
  # tflint-ignore: contentful_field_validation_advisory
  jsonencode({ link_content_type = var.article_types })
]
```

Enable the additional name check with `tflint --enable-rule=contentful_field_validation_unknown`. New rule names, enum values and additive members are quiet by default unless there is evidence of a typo. A new member alongside a known invalid member leaves the known diagnostic visible.

## Static evaluation

The ruleset follows direct local references and inspects object constructors, lists and `jsonencode` arguments. TFLint evaluates other expressions, including literal JSON strings, comprehensions and supplied variables. A diagnostic points to the member expression where available, or the expression supplying a computed value. The message includes the resource address, field and validation indices, item context, and JSON member path.

A wholly unknown JSON string, a dynamically generated key that TFLint cannot resolve, or a sensitive value can hide details until apply. Known siblings still receive checks. Source-level inspection does not expand every possible result of conditionals, comprehensions or iteration. Contentful checks referenced resources, organization membership, entry contents and uniqueness at publication. See the [constraint inventory and first-party evidence](CONTRACT.md) for accepted forms, advisory checks and differences between the CMA, SDKs and migration tooling.

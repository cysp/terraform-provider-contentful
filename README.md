# Terraform Provider Contentful

Manage content models, Entries, and settings in existing Contentful spaces. The provider also manages organization resources, including teams and App Definitions, and account credentials.

[![Version](https://img.shields.io/github/v/release/cysp/terraform-provider-contentful?display_name=tag&sort=semver&logo=terraform&label=version)](https://registry.terraform.io/providers/cysp/contentful)
[![Tests](https://github.com/cysp/terraform-provider-contentful/actions/workflows/test.yml/badge.svg)](https://github.com/cysp/terraform-provider-contentful/actions/workflows/test.yml)
[![Code Coverage](https://codecov.io/gh/cysp/terraform-provider-contentful/graph/badge.svg)](https://codecov.io/gh/cysp/terraform-provider-contentful)

## Use the provider

[Configure the provider](https://registry.terraform.io/providers/cysp/contentful/latest/docs) with a Content Management API token. The Terraform Registry has the resource reference, import examples, and guides for each release. For the version in this checkout, see the [provider overview](docs/index.md) and [examples](examples/).

Use the optional [Contentful TFLint ruleset](tflint/README.md) to check managed-resource arguments against the installed provider schema and lint Content Type field and Array item validation objects.

## Contribute

- [Build and test the provider](DEVELOPMENT.md)
- [Find the design contract for a resource](docs/design/README.md)
- [Look up Contentful API behavior and observations](docs/research/README.md)
- [Prepare and publish a release](docs/releasing.md)

## License

Licensed under the Mozilla Public License 2.0. See [LICENSE](LICENSE).

# Content Type field validation contract

The CMA field and Rich Text tables are the primary wire references. The table below also incorporates the maintainer's 29 November 2026 study of 793 configuration observations (220 activated and read back, 573 rejected with HTTP 422) and separate portal-authored models. The provider module owns the closed JSON Schema and structural fixtures. This plugin compiles that pinned, embedded document and maps its structural errors back to Terraform source. The CLI suite reads the fixtures from the same Go module revision. They preserve the returned JSON, including nulls and regular-expression literals. [CMA field table][cma] · [CMA Rich Text table][nodes] · [Shared schema][schema] · [Shared fixtures][corpus] · [CLI cases](test_cli.py)

## Installed Terraform schema

The module's `required_providers` and the resource's provider reference identify the provider source. For managed resources from `registry.terraform.io/cysp/contentful`, the provider schema export supplies the declared argument names, object members and collection types. Field and item validation element types are resolved independently. A string at either declared site uses the JSON contract below. An object uses the installed Terraform type, including keys introduced in that provider version. Both representations check the Rich Text, MIME group and regex flag vocabularies below when the corresponding selectors are declared. Terraform can discard surplus object attributes during conversion, so the linter checks the authored expression first. [Terraform schema export](https://developer.hashicorp.com/terraform/cli/commands/providers/schema) · [Object conversion](https://developer.hashicorp.com/terraform/language/expressions/type-constraints#conversion-of-complex-types) · [Configuration and scope](README.md)

## Field and item rules

An Array's own rules apply to the collection. Its `items.validations` apply to each item using the item's `type` and `link_type`. Symbol items support the Symbol rows below. Link items support the rows for their target. ResourceLink fields and items accept none of the 14 ordinary selectors below. An Array of ResourceLink accepts `size`. A nonempty item validation list under a known non-Array field is an error. The field-level Terraform `allowed_resources` attribute follows its installed Terraform type. The cross-space JSON validation rules below apply inside serialized validation objects. [Provider schema][provider] · [Migration field and item schemas][fields] · [CMA cross-space references][cross]

| CMA selector | Field or item | Configuration checked |
| --- | --- | --- |
| `in` | Symbol, Text, Integer, Number | Nonempty array of strings, numbers or null. The CMA preserved mixed values, duplicates, fractional choices on Integer and 51 choices. The editor documents a limit of 50. [Help Center][help] · [JS SDK][js] |
| `size` | Symbol, Text, RichText, Object, Array | Ordered nonnegative whole-number bounds. Counts characters, Object properties or Array items according to the field. A Symbol Array can constrain the list and the individual strings independently. Quoted numbers failed even on the Array of ResourceLink in the cross-space example. [CMA field table][cma] · [Help Center][help] · [Cross-space example][cross] |
| `range` | Integer, Number | Ordered numeric bounds. Signed and fractional cutoffs work for both types. The .NET guide's use on text failed the live field-type matrix. [CMA field table][cma] · [.NET guide][netguide] |
| `dateRange` | Date | At least one non-null `min` or `max`. The CMA accepted a year, date only, offsetless minute precision, timestamps with offsets and JSON numbers. It retained `before` and `after` alongside a usable endpoint, including null and non-date alias values. Aliases alone failed. Empty or impossible ISO dates and reversed comparable dates produce errors. Numeric units, mixed-type ordering and the meaning of aliases at publication are deferred. [Date formats][dates] · [Bulk Edit fixtures][datefixtures] · [Migration schema][migration] · [.NET serialization][nettests] |
| `regexp`, `prohibitRegexp` | Symbol, Text | Object with nonempty string `pattern` and optional string or null `flags`. Both generic PUT example placeholders (`regexp: ""` and `size: ""`) produced 422. See regex compatibility below. [CMA field table][cma] · [Migration regex fixtures][e2e] |
| `unique` | Symbol, Integer, Number | Boolean. Both true and false activated. The .NET guide's Text example failed the placement matrix. Entry uniqueness requires publication. [CMA field table][cma] · [.NET guide][netguide] · [.NET validators][net] |
| `linkContentType` | Link to Entry | String or nonempty array of strings. The editor saves a singleton array. The CMA preserved scalar, duplicate, empty, punctuated and unprovisioned target names. [CMA field table][cma] · [PHP CMA recording][wire] |
| `linkMimetypeGroup` | Link to Asset | A supported name or a nonempty array of supported names. The portal saved `attachment`, `plaintext`, `image`, `audio`, `video`, `richtext`, `presentation`, `spreadsheet`, `pdfdocument`, `archive`, `code`, `markup` and `message`. A scalar also activated on an Asset item. [CMA field table][cma] · [.NET converter][mime] · [Portal fixtures][corpus] |
| `assetFileSize` | Link to Asset | Ordered numeric bounds in bytes. Signed and fractional values activated. The portal emits null for an unused endpoint. [CMA field table][cma] · [.NET serialization][nettests] |
| `assetImageDimensions` | Link to Asset | Object with `width`, `height` or both. Each supplied axis holds ordered nonnegative whole-number pixel bounds. At least one endpoint across the axes must be non-null. The other axis can be empty or have two null endpoints. [Help Center][help] · [JS SDK][js] · [Migration fixtures][e2e] |
| `enabledMarks`, `enabledNodeTypes` | RichText | Arrays of supported names. Empty arrays and repeated names are valid. An unrecognized value produces an error, with a spelling suggestion when a single correction is clear. See node dependencies below. [Rich Text marks][marks] · [Block names][blocks] · [Inline names][inlines] |
| `nodes` | RichText | Object of node-specific restrictions. An empty object activated. The editor can retain child restrictions even with empty enabled marks and nodes. [CMA Rich Text table][nodes] · [Portal fixtures][corpus] |

Every numeric bounds object uses `min`, `max` or both. Either endpoint may be omitted or null when another endpoint constrains the rule. Equal endpoints are valid. The ruleset defers a missing-bound diagnostic when a dynamic key or unresolved endpoint could supply a constraint. A known malformed endpoint still receives an error. [Migration schema][migration] · [.NET serialization][nettests] · [PHP CMA recording][wire]

Each object carries one selector. Two known selectors, an empty object, and a message-only object failed draft update. At field or item level, the optional sibling `message` accepts a string or null. The linter permits repeated selectors, including identical rules. The CMA preserved them. Migration rejects identical rules. [Migration fixtures][fixtures] · [Migration field schema][fields]

**Legacy rules.** The Compose editor stored `{"relationshipType":["Composition"]}` on an Entry Link or an Entry-link item. An ordinary PUT rejected it and an ordinary GET hid it. The same version returned the rule with `X-Contentful-Enable-Alpha-Feature: assembly-types`. The shared schema for ordinary draft writes excludes this header-dependent selector. Its use in authored Terraform produces an unsupported-name error. The customizable Compose model uses annotations. Historical `present` and `linkField` selectors are unsupported in authored objects. A 2014 SDK recording included them and the tested modern ordinary requests rejected them. [Legacy CLI examples][compose] · [Experimental migration gate][composegate] · [Compose upgrade guide][upgrade] · [Historical recording][legacy]

## Rich Text

The mark vocabulary includes bold, code, italic, strikethrough, subscript, superscript and underline. The node vocabulary includes headings 1–6, lists, tables, links, embeds and structural nodes. The CMA example's `quote`, the Rich Text library's `blockquote`, and the tutorial's `paragraph` and `text` all activated. The lint vocabulary includes those names. The CMA also preserved unfamiliar formatting names, numbers and null elements. These produce lint errors because they do not name a known formatting option. Whether a particular editor offers a switch or renders the value is a separate question. [Rich Text tutorial][tutorial] · [Migration example][rtexample] · [Blocks][blocks] · [Inlines][inlines]

| Member of `nodes` | Saved shape and constraints |
| --- | --- |
| `embedded-entry-block`, `embedded-entry-inline`, `entry-hyperlink` | Array of separate `size` and `linkContentType` rules. Size counts occurrences here. [CMA node table][nodes] · [.NET serialization][nettests] |
| `embedded-asset-block`, `asset-hyperlink`, `hyperlink` | Array of rules. Size is documented for Asset nodes and exercised for hyperlinks by migration. The service also accepted `linkContentType` on these nodes and rejected `linkMimetypeGroup` on Asset nodes. [CMA node table][nodes] · [Migration fixtures][fixtures] |
| `paragraph` and other ordinary node names | Both `paragraph` and a fabricated node name accepted arrays of `size` or `linkContentType` rules. The service rejected a scalar or null `paragraph` rule list. The authored schema rejects node keys outside its maintained vocabulary. [CLI cases](test_cli.py) |
| `embedded-resource-block`, `embedded-resource-inline`, `resource-hyperlink` | Object with sibling `allowedResources` and `validations`. The latter, when supplied, holds an array of rules. All three enabled nodes accepted separate `size` and `linkContentType` rules with a foreign Contentful source. Each rejected the other twelve ordinary selectors. [CMA node table][nodes] · [JS SDK][js] · [Migration resource fixtures][resources] |

Nested rule objects need a selector and can repeat. The sampled nested Entry rule accepted numeric, boolean, array and object `message` values. It also retained extra members beside a valid selector or inside valid `size` bounds. The closed authored schema intentionally reports those extra members as errors. Enabled resource nodes each require their own configuration. A resource-node object requires a nonempty `allowedResources` array. A same-space descriptor survived with the node disabled and failed with the node explicitly enabled. Omitting the nested `validations` list is allowed by migration's schema, although the JS interface includes it. [Migration schema][migration] · [Migration dependency check][dependencies] · [CMA Rich Text table][nodes]

A Contentful source has `type: "Contentful:Entry"`, a space or environment `source` CRN and a nonempty `contentTypes` array of strings. The source takes the form `crn:contentful:::content:spaces/<space>` with an optional `/environments/<environment>`. Omitted environment means `master`. Duplicate Contentful sources violate the documented distinct-source requirement. The linter defers organization membership, permissions, target existence and external-provider registration. External descriptors use a provider-qualified type such as `Shopify:Product`. The external provider defines its own resource types. The schema requires a string `type` and rejects Contentful-specific members on an external descriptor. The conflicting array-valued external type illustration is outside this authored schema. Misplaced `allowedResources` is a schema error. A registered third-party picker was outside the experiment. [CMA cross-space references][cross] · [External references][external] · [Resource ID grammar][ids] · [Migration resources][allowed]

The Help Center documents 20 sources per field and three cross-space reference fields per Content Type. The linter leaves these product limits to Contentful. The separate limit of 50 linked entries spans actual content across locales. [Product limits][limits] · [Migration dependency check][dependencies]

## Regex compatibility and new vocabulary

The CMA table mentions JavaScript regexes. Contentful's later engine notice and Help Center specify RE2JS. The editor persisted all eight preset patterns, including the trailing brace in the US ZIP preset, and the flag order `sumi`. Repetition (`ii`), empty flags, null flags and the ignored global flag `g` activated. Lint accepts `g`, `i`, `m`, `s` and `u` in any order and reports the first unsupported flag. Contentful evaluates pattern syntax. [Change notice][re2change] · [Regex Help Center][re2] · [Portal presets][corpus]

The authored schema closes modeled objects, including selector names, bounds, regex options, resource descriptors and named Rich Text nodes. An unsupported key produces an error, with a spelling correction when there is a clear match. This reports the supported provider/ruleset contract. Contentful can accept other keys, and newly introduced names can require a provider or ruleset update. IDs, message text and integration-specific resource types are data values. Their object’s closed set of member names does not restrict those strings to a fixed vocabulary. [Consumer configuration](README.md)

[provider]: ../docs/resources/content_type.md
[cma]: https://www.contentful.com/developers/docs/references/content-management-api/content-types/#validations
[nodes]: https://www.contentful.com/developers/docs/references/content-management-api/content-types/#rich-text-node-type-validations
[ids]: https://www.contentful.com/developers/docs/references/content-management-api/overview/#resource-ids
[dates]: https://www.contentful.com/developers/docs/references/content-management-api/overview/#date-and-time-format
[cross]: https://www.contentful.com/developers/docs/references/content-management-api/cross-space-references/
[limits]: https://www.contentful.com/help/connect-content/cross-space-references/
[external]: https://www.contentful.com/developers/docs/references/content-management-api/native-external-references/
[help]: https://www.contentful.com/help/fields/available-validations/
[datefixtures]: https://github.com/contentful/apps/blob/0c5e4f6736eaebc5920286476984d45fd37fb195/apps/bulk-edit/test/validations/DateRangeValidation.test.ts
[re2]: https://www.contentful.com/help/fields/available-validations/regular-expression/
[re2change]: https://www.contentful.com/developers/api-changes/new-enforcement-date-for-the-switch-to-re2-as-our-regular-expressions-engine/
[tutorial]: https://www.contentful.com/developers/docs/tutorials/general/getting-started-with-rich-text-field-type/
[js]: https://github.com/contentful/contentful-management.js/blob/722a8efde640ac74571a0730e3f56e339a2d7a69/lib/entities/content-type-fields.ts
[nettests]: https://github.com/contentful/contentful.net/blob/2ee397e208b32cb118e8027bf6162746eb702e7d/Contentful.Core.Tests/Models/Management/IFieldValidationTests.cs
[netguide]: https://www.contentful.com/developers/docs/sdks/net/tutorials/management-api/
[net]: https://github.com/contentful/contentful.net/blob/2ee397e208b32cb118e8027bf6162746eb702e7d/Contentful.Core/Models/Management/IFieldValidation.cs
[migration]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/src/lib/offline-api/validator/schema/field-validations-schema.ts
[fields]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/src/lib/offline-api/validator/schema/fields-schema.ts
[allowed]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/src/lib/offline-api/validator/schema/allowed-resources-schema.ts
[dependencies]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/src/lib/offline-api/validator/resource-links.ts
[fixtures]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/test/unit/lib/offline-api/validation/payload-validation-field-validations.spec.ts
[resources]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/test/unit/lib/offline-api/validation/payload-validation-rich-text-resource-link-embeds.spec.ts
[e2e]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/test/end-to-end/validations.spec.ts
[rtexample]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/examples/22-create-rich-text-field-with-validation.js
[blocks]: https://github.com/contentful/rich-text/blob/afe4b1bac51f649ba15a2bb9bf2dea8a7a54b966/packages/rich-text-types/src/blocks.ts
[inlines]: https://github.com/contentful/rich-text/blob/afe4b1bac51f649ba15a2bb9bf2dea8a7a54b966/packages/rich-text-types/src/inlines.ts
[marks]: https://github.com/contentful/rich-text/blob/afe4b1bac51f649ba15a2bb9bf2dea8a7a54b966/packages/rich-text-types/src/marks.ts
[wire]: https://github.com/contentful/contentful-management.php/blob/d507181a6d525ceebc790435753b33414ae0b8b8/tests/Recordings/e2e_content_type_full_fields.json#L2-L95
[mime]: https://github.com/contentful/contentful.net/blob/2ee397e208b32cb118e8027bf6162746eb702e7d/Contentful.Core/Configuration/ValidationsJsonConverter.cs#L59-L73
[legacy]: https://github.com/contentful/contentful-management.rb/blob/bc118aa6150e814570749c9d939a8d75c782df79/spec/fixtures/vcr_cassettes/content_type/validation/present.yml#L747-L763
[compose]: https://www.contentful.com/developers/docs/compose/legacy/cli-tools/
[composegate]: https://github.com/contentful/contentful-migration/blob/67278788d92434a9edb2c5411b666d498ae55255/test/unit/lib/offline-api/field-validations-schema.spec.ts#L9-L24
[upgrade]: https://www.contentful.com/developers/docs/compose/upgrade-to-customizable-compose-content-model/
[schema]: https://github.com/cysp/terraform-provider-contentful/blob/7023a5cd44dd23e0936d556621f13835018eee89/schemas/fieldvalidation/schema.json
[corpus]: https://github.com/cysp/terraform-provider-contentful/blob/7023a5cd44dd23e0936d556621f13835018eee89/schemas/fieldvalidation/testdata/structural.json

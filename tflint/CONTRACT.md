# Content Type field validation contract

The CMA tables and linked Help Center pages are unversioned. They were checked on 2026-11-29. Repository links below pin the revisions of the SDKs, migration schemas and fixtures, and Rich Text definitions.

Each element of a field's `validations` or `items.validations` is a JSON object. Property names below are case-sensitive CMA names. The enclosing Terraform field uses `link_type`. For an Array, `fields[i].validations` constrains the collection and `fields[i].items.validations` constrains each item using the item's own `type` and `link_type`. Contentful models Symbol, Link and ResourceLink items. A populated item validation list on another established item type receives an advisory. Item validations under a known non-Array field produce an error. [CMA Array fields](https://www.contentful.com/developers/docs/concepts/data-model/#array-fields) A ResourceLink field's Terraform `allowed_resources` is a separate attribute. [Provider schema][provider] · [Migration field and item schemas][fields]

## Field and item rules

| JSON key | Documented context | Value and constraints |
| --- | --- | --- |
| `in` | Symbol, Text, Integer, Number | Array of candidate values of the field's type. Strings for text, whole JSON numbers for Integer, JSON numbers for Number. The Help Center documents a 50-value limit. Migration types distinguish string and number lists, although its Joi schema accepts any array. [CMA validations][cma] · [Available validations][help] · [Migration types][types] |
| `size` | Array, Symbol, Text, RichText | Range of sizes. Array bounds count items and take whole numbers. The Help Center also lists Object, which the CMA table omits. [CMA validations][cma] · [Available validations][help] |
| `range` | Integer, Number | Numeric range. Negative and fractional bounds are meaningful, including a fractional cutoff on an Integer. The .NET tutorial also describes a range on text, while the CMA specifies `size` for text length. [CMA validations][cma] · [Available validations][help] · [.NET guide][netguide] |
| `dateRange` | Date | Object with optional `min` and `max`. Migration also recognizes `after` and `before`. Each bound is a string or null. Both null occur in SDK serialization. The CMA documents ISO dates and datetimes, including date only, minute precision, seconds, fractional seconds, UTC, numeric offsets, and local time interpreted as UTC. The min and max endpoints are inclusive in the bulk-edit app's tests. The sources do not define ordering precedence when aliases coexist. [CMA validations][cma] · [CMA date formats][dates] · [Date fixtures][datefixtures] · [Migration schema][migration] · [.NET serialization][nettests] |
| `regexp`, `prohibitRegexp` | Symbol, Text | Object with string `pattern` and optional string or null `flags`. JSON carries a string even though migration also accepts a JavaScript RegExp at its own input. The positive rule requires a match and the prohibited rule forbids one. See engine compatibility below. [CMA validations][cma] · [Migration fixtures][fixtures] · [Migration end-to-end cases][e2e] |
| `unique` | Symbol, Integer, Number | Boolean. CMA illustrates true. JS types and migration's runtime schema accept false. The .NET SDK emits only true and the migration declaration types it as true. The .NET guide also illustrates a Text field, outside the CMA list. Contentful evaluates uniqueness at publication. [CMA validations][cma] · [JS SDK][js] · [Migration types][types] · [.NET validators][net] · [.NET guide][netguide] |
| `linkContentType` | Link to Entry | Array of content type ID strings. The format of a resource ID is 1–64 ASCII letters, digits, dots, underscores or hyphens. Contentful resolves the referenced content types. [CMA validations][cma] · [CMA IDs][ids] · [.NET serialization][nettests] |
| `linkMimetypeGroup` | Link to Asset | Array of MIME group names. Published values are `archive`, `attachment`, `audio`, `code`, `image`, `markup`, `pdfdocument`, `plaintext`, `presentation`, `richtext`, `spreadsheet`, `video`. The .NET tutorial shows a Text field in its asset example, contradicting its prose and the CMA table. [CMA validations][cma] · [Migration types][types] · [.NET validators][net] · [.NET guide][netguide] |
| `assetFileSize` | Link to Asset | Numeric range in bytes. .NET converts its optional unit arguments to bytes during serialization. [CMA validations][cma] · [.NET serialization][nettests] |
| `assetImageDimensions` | Link to Asset | Object with an optional `width` range, an optional `height` range, or both. Each range is in pixels. Images are the assets to which Contentful applies it. [Available validations][help] · [JS SDK][js] · [Migration end-to-end cases][e2e] |
| `enabledMarks`, `enabledNodeTypes`, `nodes` | RichText | Two string arrays and one node-specific object. Their separate vocabularies and nested rules are below. [CMA Rich Text table][nodes] · [JS SDK][js] · [Migration schema][migration] |
| `message` | Companion to a rule | Optional string or null. A message alone specifies no validation. The SDK tests include explicit null and the migration fixtures include messages on multiple different rule types. [Migration fixtures][fixtures] · [.NET serialization][nettests] |

**Bounds and collections.** The numeric range object has `min`, `max`, or both, with inclusive bounds. Either endpoint can be absent or null. The .NET fixtures explicitly serialize null bounds and the migration end-to-end fixture exercises a null width bound. A reversed numeric range admits no values. Counts, bytes and pixels measure nonnegative quantities. Migration uses plain numbers across these forms, whereas the Help Center explicitly requires integer item counts. The cross-space CMA Array example quotes numeric `size` bounds, in contrast to the numeric bounds in the field table, SDKs and fixtures. [.NET serialization][nettests] · [Migration end-to-end cases][e2e] · [Available validations][help] · [Cross-space example][cross]

Use the property-specific examples in the CMA table for types. The generic update example below the table uses empty-string placeholders for both `size` and `regexp`, contrary to the property-specific descriptions and migration’s explicit types. [CMA validations][cma] · [Migration fixtures][fixtures]

The migration schema models one rule per object and permits an optional companion message. Its field and item schemas prohibit duplicate *complete objects*. Different objects sharing a rule name can carry different parameters. Migration imposes no equivalent uniqueness rule on the nested Rich Text arrays, individual `in` values, link type IDs, marks or node names. It gives no minimum list length for those arrays. The evidence for `allowedResources` is more specific below. [Migration schema][migration] · [Field and item schemas][fields] · [Duplicate and combination fixtures][fixtures]

**Regex engine.** The CMA validation table still describes JavaScript regexes. Contentful's later change notice names RE2JS for both match and prohibit rules at publication. The documented flags are `i`, `m`, `s`, `u`, with `g` also accepted and ignored. Lookarounds, backreferences and certain nested quantifiers are documented incompatibilities. A local regex parser can detect many syntax errors, but other RE2 implementations differ from RE2JS. In particular, the library accepting a pattern does not establish that Contentful accepts it. [Engine change][re2change] · [Supported features and flags][re2]

## Rich Text

`enabledMarks` accepts `bold`, `code`, `italic`, `strikethrough`, `subscript`, `superscript` and `underline`. [Rich Text marks][marks] · [Migration schema][migration]

`enabledNodeTypes` includes `heading-1` through `heading-6`, `ordered-list`, `unordered-list`, `hr`, `blockquote`, `table` and the nine link or embed names below. The CMA example uses `quote`, while Rich Text and the migration fixture use `blockquote`. The Rich Text tutorial demonstrates `paragraph` and `text`, both omitted from migration's allowlist. The JS SDK's broader block enum also includes `document`, `list-item`, `table-row`, `table-cell` and `table-header-cell`. These are real document nodes, with limited evidence for individually switching them on or off. [CMA validations][cma] · [Rich Text tutorial][tutorial] · [Blocks][blocks] · [Inlines][inlines] · [Migration Rich Text example][rtexample]

| Member of `nodes` | Shape | Supported constraints |
| --- | --- | --- |
| `embedded-entry-block`, `embedded-entry-inline`, `entry-hyperlink` | Array of validation objects | `size` counts occurrences, `linkContentType` selects entry types. [CMA Rich Text table][nodes] · [.NET serialization][nettests] |
| `embedded-asset-block`, `asset-hyperlink` | Array of validation objects | `size` counts occurrences. The field-level Asset validators apply to ordinary Link fields and items. [CMA Rich Text table][nodes] · [JS SDK][js] |
| `hyperlink` | Array of validation objects | Migration accepts and tests `size`. The CMA node table and JS node interface omit this member. [Migration fixtures][fixtures] |
| `embedded-resource-block`, `embedded-resource-inline`, `resource-hyperlink` | Object | `validations` is an array of `size` rules with optional messages. `allowedResources` is a sibling array, described below. [CMA Rich Text table][nodes] · [JS SDK][js] · [Migration resource fixtures][resources] |

**Cross-space and external references.** Each `allowedResources` element describes an eligible source. Contentful entry sources carry `type: "Contentful:Entry"`, `source`, and `contentTypes`. The source is `crn:contentful:::content:spaces/<id>` with an optional `/environments/<id>` suffix. An omitted environment means `master`. An entry CRN identifies content, so cannot stand in for the source environment. The source must be outside the owning space and in the same organization. Each source takes at least one content type ID. An external source uses a provider-qualified `type` such as `Shopify:Product`. Migration's external name grammar is `^[a-zA-Z][a-zA-Z0-9]*:[A-Za-z0-9]+$`, and it accepts an object with just that type. Check known `Contentful:Entry` members independently of unknown additions. [CMA allowed resources][cross] · [External references][external] · [Migration resource schema][allowed] · [JS SDK][js]

The detailed cross-space reference and migration fixtures require 1–20 distinct sources, although the abbreviated Rich Text table illustrates an empty array. Compare Contentful sources by source and external sources by type. Migration requires the block's `allowedResources` when `embedded-resource-block` is explicitly enabled, even if no `nodes` object exists. Its dependency logic specifically names the block. The JS interface includes both `validations` and `allowedResources` for all three resource-node kinds, while migration's per-node schema makes the two members optional before checking that separate dependency. Empty `validations` is an exercised form. [CMA Rich Text table][nodes] · [Cross-space limits][limits] · [Resource dependency][dependencies] · [Migration resource fixtures][resources]

The published limit of three cross-space reference fields applies to the whole content type. Migration counts ResourceLink fields, Arrays of ResourceLink and RichText fields explicitly enabling embedded resource blocks. The 50 linked entries limit applies to entry data across locales. It is distinct from both the 20 sources per field and the field validation `in` limit. [Cross-space limits][limits] · [Resource dependency][dependencies] · [Migration constants][constants]

## Interpreting diagnostics

A known rule with the wrong JSON type, an invalid required member, a reversed pair of comparable min/max bounds, or an unambiguous field, item or node mismatch produces an error. A validation's optional `message` takes a string or null. A known `Contentful:Entry` resource with an empty content type list, malformed source CRN, source in the owning space (when known), or duplicate source also produces an error. Source comparison treats an omitted environment and explicit `master` as equal. [Field rules](rules/validation.go) · [Resource rules](rules/rich_text.go)

| Case | Ruleset behavior |
| --- | --- |
| Unrecognized JSON name | Suggest a unique close spelling as a warning. Genuinely new rules are silent by default. The optional unfamiliar-rule diagnostic also reports those names. Additive members and enum values remain usable. Known siblings are still checked. [Rule dispatch](rules/rule.go) |
| Lists and rule combinations | Warn on identical field or item validation objects, multiple known rules in one object, an empty or message-only rule, and more than 50 predefined values. Different complete objects that repeat a rule name, or repeated scalar values inside a set, do not by themselves produce a diagnostic. |
| Bounds | Warn on empty range or dimension objects, negative or fractional counts/bytes/pixels, quoted numeric `size` bounds, the general CMA example's empty-string placeholders, and dates outside the supported layouts. Null endpoints are accepted. A reversed migration `after` and `before` pair receives an advisory. |
| Applicability disagreements | Accept `size` on Object and RichText. Warn on `unique` or `linkMimetypeGroup` on Text and on `range` on Text or Symbol. Accept all documented Rich Text node spellings above, including `quote`, and migration’s nested `hyperlink` size. |
| Pattern and flags | Warn on repeated or unfamiliar flags and recognizable syntax defects, including documented lookaround, numeric backreference and nested-repetition cases. The parser checks a subset of RE2JS compatibility. The CMA determines whether a particular pattern and flags work together at publication. [Regex checks](rules/regexp.go) |
| Cross-space configuration | Warn on source counts outside 1–20, duplicate external types, external types outside migration's grammar, and `source` or `contentTypes` supplied for a known external form. The native-external CMA example presents `type` as an array while the SDKs specify a string, so the array form receives a warning. Misplaced `allowedResources` and explicit resource nodes missing it receive an advisory. The three-field advisory counts known ResourceLink fields alongside Rich Text block embeds and points to an enabling Rich Text validation. An explicitly enabled embedded resource block needs a matching `allowedResources` member when all potential sibling rules can be inspected. |
| Optional resource node members | An omitted resource-node `validations` list is accepted. Its absence does not imply an incorrectly typed list. A supplied list is checked, including each known nested size rule. |

Content type existence, space membership, permissions, entitlements, published entry uniqueness, file dimensions and actual Rich Text or field content require Contentful. This inventory concerns configuration of the validation definitions. [CMA validations][cma] · [Cross-space references][cross]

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
[types]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/index.d.ts
[migration]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/src/lib/offline-api/validator/schema/field-validations-schema.ts
[fields]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/src/lib/offline-api/validator/schema/fields-schema.ts
[allowed]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/src/lib/offline-api/validator/schema/allowed-resources-schema.ts
[dependencies]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/src/lib/offline-api/validator/resource-links.ts
[constants]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/src/lib/utils/resource-links.ts
[fixtures]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/test/unit/lib/offline-api/validation/payload-validation-field-validations.spec.ts
[resources]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/test/unit/lib/offline-api/validation/payload-validation-rich-text-resource-link-embeds.spec.ts
[e2e]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/test/end-to-end/validations.spec.ts
[rtexample]: https://github.com/contentful/contentful-migration/blob/e0f2f80a1d8b0dcc6ce0730a230a096693ddf27a/examples/22-create-rich-text-field-with-validation.js
[blocks]: https://github.com/contentful/rich-text/blob/afe4b1bac51f649ba15a2bb9bf2dea8a7a54b966/packages/rich-text-types/src/blocks.ts
[inlines]: https://github.com/contentful/rich-text/blob/afe4b1bac51f649ba15a2bb9bf2dea8a7a54b966/packages/rich-text-types/src/inlines.ts
[marks]: https://github.com/contentful/rich-text/blob/afe4b1bac51f649ba15a2bb9bf2dea8a7a54b966/packages/rich-text-types/src/marks.ts

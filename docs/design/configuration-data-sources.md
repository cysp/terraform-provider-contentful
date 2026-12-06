# Configuration data sources

Space, Environment, Environment Alias, Locale, Role, and Content Type data sources
provide read-only reference and discovery. Singular forms require addressing
IDs. Plural forms use scoped collections. Space, Environment, Environment
Alias, and Locale results are sorted by addressing ID; Role and Content Type results
retain response order.
The [practitioner guide](../guides/existing-configuration.md) supplies composition
and exact-name/code/default selection patterns.

## Identity and projection

A singular `id` joins its endpoint IDs with `/`; collection IDs contain only
addressing scope. The all-accessible Spaces view uses `spaces`, and organization
scope uses `organizations/{organization_id}/spaces`. Credentials and mutable
names, targets, codes, statuses, and versions never enter lookup identity.
Input IDs must be known and non-null at Read, nonempty, contain no `/`, and differ
from `.` and `..`. These bounds protect slash-joined identity and HTTP routing;
they are not a declaration of Contentful's complete ID grammar. The generated
client escapes path segments and preserves the configured API base path.

Singular returned IDs and requested Space or organization scope must match the
request. Computed references and collection item IDs preserve decoded values,
even when those values would be invalid as inputs to a later lookup. Projection
does not reapply request-ID validation. Locale environment links must echo the
requested environment or environment alias ID. Other links are diagnosed as
unsupported response identity, rather than proof that the service routed incorrectly. This
bound follows the retained [Locale reads through environment aliases](../research/environment-aliases.md).
It introduces no alias resolution or parent preflight requests.

Locale resource ID, content code, and fallback code remain distinct. Explicit
null or omitted `fallbackCode` becomes Terraform null; an empty string remains
empty. No `internal_code`, audit metadata, billing metadata, or credentials enter
these schemas. Other advertised Locale fields are required by the curated
response decoder. The [Locale evidence](../research/locales.md) separates raw
observations from SDK projection.

Unlike the managed Content Type resource and list resource, the data sources map
omitted description and null displayField to Terraform null; explicit empty
strings remain empty. The generated decoder requires `displayField` to be
present but permits null or empty. Nested values reuse response conversion
without applying request validators or defaults to computed output.

Content Type response environment links must echo the requested address.
A different link is diagnosed as unsupported response identity, even when it
may identify an alias target. A [recorded CMA detail GET](../research/environment-aliases.md#entry-and-content-type-detail-reads)
supports this check for the singular data source. The plural data source applies
the same check to each item. Collection response links through aliases remain unverified.

Environment and Environment Alias use the same generated HTTP operations and
entity decoders as their managed counterparts. Data-source schemas and timeouts
are separate from resource planning and lifecycle ownership; singular and plural
sources share each family's item projection. Environment data sources expose the
optional decoded `aliasedEnvironment` link as `aliased_environment_id`. It never
replaces the addressing ID. Both published
`Environment Alias` and established `EnvironmentAlias` type spellings decode.

General Environment reads do not poll or classify statuses as failures. The
readiness waiter owns polling, failure classification, and its timeout contract.
Before publishing each observation, it requires the returned Space link and
`sys.id` to match the requested space and environment address. A mismatch ends
polling with an error and leaves the response state at its last validated
observation, or its initial value if none was accepted. An environment alias
remains the addressed ID; `aliasedEnvironment` is target metadata and does not
substitute for that ID. No alias resolution or parent preflight is added. This
publication rule does not claim preservation of a prior persisted data-source
state across an errored Terraform apply.
The curated Environment decoder requires `name` and `sys.status`:
the [published detail example][environment-detail] omits both, while the pinned
SDK and [alias reference][aliases] include them. A reduced response fails decoding;
no defaults are synthesized. This discrepancy remains an evidence limit, not a
live-verified assertion that every collection/detail response contains those fields.

## Offset traversal

Teams, Spaces, Environments, Environment Aliases, Locales, and Content Types
share one collection reader. Each endpoint decodes its generated response into
a typed collection or diagnostics before traversal. The collection element
type and item projection input must agree at compile time. As with Terraform
list resources, traversal advances by the number of returned items and
stops on an empty page or when the latest reported total is reached. Generated
collection decoders require `sys` and `items`; pagination metadata is optional.
Returned `skip` and `limit` do not control progress. Changing totals and duplicate
IDs are accepted, and duplicates are retained in the result.

Empty successful collections produce empty lists. Request, decoding, and
projection errors abort the lookup without publishing partial state; not-found
and permission errors are not reclassified as empty inventories.
The reader projects each item at its global response-order index and retains
page and projection diagnostics across the traversal, including warnings before
a later error. Content Type diagnostic paths therefore refer directly
to the returned list positions without an additional projection pass.

All pages share the data source's operation timeout and the existing
[read retry policy](contentful-http-retry-policy.md). No cursor or continuation
URLs are followed, and no N+1 detail reads fill list results. Offset support is
grounded in the [family endpoint evidence](../research/configuration-discovery.md).

Offset traversal does not establish a snapshot. Concurrent edits can cause
omissions or duplicates, and alias reads do not establish uninterrupted target
stability. A single-read Environment alias projection avoids a resolution race
but does not promise stability after that response.

## Role traversal

Roles use a dedicated reader for the
[announced cursor migration](../research/collections-and-errors.md#space-role-cursor-migration).
The initial request supplies only `limit=100`. An offset member (`total` or
`skip`) establishes legacy traversal. The reader advances by the number of
returned items and stops at an empty page or the reported total. Later offset
pages may omit all pagination metadata.

A `pages` object establishes cursor traversal. An absent `next` ends the read.
After a cursor request, an absent `pages` also ends it. Mixing offset and cursor
metadata, or returning cursor metadata for an offset request, is an error.

A nonempty initial page without `total`, `skip`, or `pages` is ambiguous. To
preserve legacy reads the provider tries the next offset. It continues through
distinct pages and permits one consecutive duplicate of a whole page. Three
identical consecutive nonempty pages without any offset metadata could mean
the server ignores `skip`. The read then returns an error without publishing
state, including when the service genuinely has three such pages. This guard
compares complete decoded items in order and applies only until the first
explicit offset member. A server that rejects the tentative offset also returns
a read error. An empty initial response without navigation is terminal. The
eventual Role-specific cursor contract for this ambiguous shape is unverified.

The reader extracts exactly one nonempty `pageNext` from the next URL, whose
path must address the original space Role collection. It accepts root-relative
or HTTP(S) absolute links; it never follows their authority. Every request uses
the configured client, API base path, original space and fixed page limit.
Userinfo, fragments, malformed URLs/queries, `skip`, and `pagePrev` in forward
links are rejected. Other link query parameters are not forwarded. Repeated
cursor values after URL query decoding, including longer cycles, are errors.
An empty intermediate page with a fresh next cursor is followed; continually
changing cursors remain bounded by the operation deadline.

Role response order and duplicate IDs are retained, with existing Space-link
validation. Items are projected as pages arrive using their global list indexes;
projection diagnostics are retained even when a later page fails. All pages and retries share one read
deadline, and a failed traversal publishes no partial state.

## Verification boundary

Raw fixture tests check literal methods, paths, headers, page progression,
projection, error handling, and publication. Mocked Terraform tests cover
apply-time unknown inputs, repeat plans, Entry composition, and cardinality
postconditions that stop dependent mutations. The in-process server and literal
fixtures establish provider behavior against those responses; they do not
establish live endpoint conformance or access policy.

The read-only live acceptance test uses the shared acceptance Space to exercise
Space, Environment, and Locale detail and collection reads, plus the Environment
Alias collection. It checks collection membership and Locale projection without
assuming exact inventory sizes. Alias detail and alias-routed reads require an
existing alias fixture and are covered by the mocked tests. The live test does
not establish multipage behavior or stability during concurrent changes.

[environment-detail]: https://www.contentful.com/developers/docs/references/content-management-api/environments/get-an-environment/
[aliases]: https://www.contentful.com/developers/docs/references/content-management-api/environment-aliases/#new-environment-properties-when-using-aliases

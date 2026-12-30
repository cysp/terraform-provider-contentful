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

## App Definition, Preview API Key and Team lookups

Check the App Definition against the requested organization and app ID.
Verify the space ID and Preview API key ID before setting the access token in data source state.
Every Team on every page must belong to the requested organization.

For Marketplace App Definitions, take the organization from the sole returned
item matching the requested `sys.id`. The [generated operation](../../internal/contentful-management-go/openapi/openapi.yml)
has no paging parameters. The [Marketplace endpoint contract](../research/app-framework/README.md#unresolved-behavior-and-source-disagreements)
remains unverified.

## Collection traversal

Teams, Spaces, Environments, Environment Aliases, Locales, Roles, and Content Types
support offset traversal. Each endpoint decodes its generated response into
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
a later error. Role and Content Type diagnostic paths therefore refer directly
to the returned list positions without an additional projection pass.

All pages share the data source's operation timeout and the existing
[read retry policy](contentful-http-retry-policy.md). No cursor or continuation
URLs are followed, and no N+1 detail reads fill list results. Offset support is
grounded in the [family endpoint evidence](../research/configuration-discovery.md).

Traversal does not establish a snapshot. Concurrent edits can cause
omissions or duplicates, and alias reads do not establish uninterrupted target
stability. A single-read Environment alias projection avoids a resolution race
but does not promise stability after that response.

### Space Role pagination

Start with `limit=100` alone. Keep the existing service order because list
positions are observable. The [Role migration and exporter](../research/configuration-discovery.md#space-role-pagination)
support omitting the initial offset without opting into a different sort.

A first response with `pages` selects cursor traversal. Follow `pages.next`
even on an empty page. Stop when the forward field is absent, including when
a continuation omits `pages`. Extract one nonempty `pageNext` from a link to
the requested Space's Roles or pass a bare token unchanged. Only that value
enters the next request. Mixed offset and cursor metadata, invalid links and
repeated cursors fail the read.

Without `pages` on the first response, retain offset traversal even when
`total` is missing. Stopping there could silently truncate legacy results.
A cursor service omitting all markers on a nonempty first page could therefore
receive an unsupported offset or repeat results until the operation times out.
Matching Role IDs alone cannot distinguish that case from valid duplicates.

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

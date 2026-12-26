# Entry publication and Content Type activation

Each resource writes a draft, then publishes the Entry or activates the Content Type. The provider sends the second request only after confirming that it wrote that draft version. Reading or importing a matching draft cannot establish who wrote it.

See the [Entry lifecycle observations](../research/entry-lifecycle.md) for the CMA requests and version transitions behind this contract.

## Draft versions and recovery

1. When the draft write returns a resource, clear any previous pending marker.
   Compare the response identity to the requested endpoint and save the
   representable draft state for that endpoint. After saving state and identity,
   store the returned `sys.version` in private state if the identity matches.
   Otherwise, clear the private `version`.
2. Require a matching identity and consistency with the plan. The draft’s
   `version` must be positive. If present, `publishedVersion` must be
   non-negative and less than `version`.
3. Record that exact draft version in private state and request activation or
   publication with it. This positive version is the pending marker.
4. Confirm that `publishedVersion` equals the submitted version and `version` is
   greater. The observed `V+1` increment is not a provider requirement. Save the
   complete confirmation response before reporting a mismatch. A mismatch
   clears the pending marker.

Confirmed activation or publication clears the marker. A terminal
HTTP 409 `VersionMismatch` on a draft update, activation or publication also clears the
marker, whether it occurs on the first attempt or after a 429 retry. A later
apply with unchanged configuration and no drift leaves the draft alone.

Other request failures during activation or publication retain the validated
draft and marker. If refresh still finds the same unpublished draft and the
configuration is unchanged, Update retries the recorded version without
writing another draft. During Create, the provider reports a
failed activation or publication request as a warning so Terraform can retain
the resource, even when a version conflict has cleared the marker. Failures
before the provider has saved and validated the draft remain errors and do
not schedule recovery.

Read keeps the marker only while `version` and `publishedVersion` match the
recorded draft, including whether `publishedVersion` was absent. If either
changes, including when another writer publishes the draft, Read clears the
marker without writing to Contentful. Even with refresh disabled, recovery
uses only the recorded version. It never fetches a newer draft to publish or
activate.

An unconfirmed draft write cannot start automatic recovery. A later GET with
matching fields cannot prove that Terraform wrote that version. Requests follow the
[HTTP retry policy](contentful-http-retry-policy.md), including explicit 429
retries with the same body and preconditions.

## Content Type activation and planned values

Updates use the exact Contentful version and the effective plan, including refreshed values retained by `ignore_changes`. When planning preserves omitted metadata taxonomy, that known value constrains both the draft and activation responses. When the plan leaves taxonomy unknown, use the taxonomy returned by Contentful.

`published_version` did not exist in state written by older provider versions.
A normal post-upgrade refresh projects `sys.publishedVersion`. With
`-refresh=false`, Terraform decodes the missing legacy Computed value as null,
but no pending activation marker exists, so publication remains observational
and the unchanged transition is a no-op.

## Entry specified-ID request selection

The Entry specified-ID endpoint serves both Create and Update, so the provider
selects the operation through its request headers. Create sends
`X-Contentful-Content-Type` and no `X-Contentful-Version`. A collision must fail
without mutating, publishing, or adopting the existing Entry. Update sends the
exact prior `sys.version` in `X-Contentful-Version` and omits
`X-Contentful-Content-Type`.

If an Entry disappears after refresh, or refresh is skipped and Terraform state
is stale, the Update request therefore fails instead of recreating the absent
Entry and proceeding toward publication. A preflight existence read cannot
provide this boundary because another writer can change target existence
between the read and the `PUT`. The Contentful contract and direct CMA evidence
are recorded in
[Entry and Content Type PUT header semantics](../research/entry-and-content-type-put-headers.md).

## Entry publication ownership and partial field ownership

Within an Entry `fields` map, Terraform null means request omission. A known
JSON null produced by `jsonencode(null)` remains a value and is sent as JSON
null. CMA omits that raw JSON-null field from mutation and read responses, so
the provider restores its exact planned or prior representation only when the
response omits it; a present response value wins. A localized object such as
`{"en-US":null}` remains ordinary response data and receives no fallback.
Change detection compares the effective plan and prior state after the same
request projection. Adding or removing an omitted Terraform-null key may
therefore require a state-only Update, but it does not write or publish an
Entry; the provider stores the effective plan representation in Terraform state
while retaining the prior `published_version`. The direct
evidence is recorded in
[Entry null and omission behavior](../research/entry-fields.md).

Entry Read is authoritative for `fields`, including additions and removals,
except for configured request omissions and Contentful's observed empty-field
canonicalization. When Contentful omits a key whose prior value is Terraform
null or raw JSON null, the provider retains that exact representation; a
returned value always takes precedence and exposes drift. When Contentful
omits the entire `fields` member for a known empty map, or omits a localized
field whose prior value contains only empty arrays, the provider retains that
known empty value. It does not extend fallback to localized null, other scalar
or object values, or nonempty arrays, so a remote removal of meaningful data
remains observable.

Terraform's effective plan, after lifecycle processing such as `ignore_changes`,
is the mutation request and consistency boundary. This lets ignored remote map
paths survive a later managed update while ensuring an ignored-only external
draft remains untouched. Mutation responses may restore a known empty map when
the entire `fields` member is omitted, but omission cannot stand in for a nonempty
effective plan. They may also restore planned Terraform-null, raw JSON-null, or
localized all-empty-array fields when the response omits those individual keys.
Other partial or changed maps remain response truth and a plan contradiction.

Entry metadata tags and taxonomy concepts retain their public List schema.
Configured values must be unique. Comparison ignores order but remains
multiplicity-sensitive for response/state data so irregular remote duplicates
are not hidden. A configuration-only reorder changes only Terraform's stored
list representation; it does not write or publish an Entry.

Contentful may apply Content Type default values to fields omitted during Entry
creation. A Create response may therefore add response-only field keys,
including a value for a Terraform-null key omitted from the request, but every
sent field must still be present and semantically equal after the recognized
empty-array and raw-JSON-null omission fallbacks above. Update uses full-body
replacement and Contentful does not apply defaults to Entry updates, so an
Update response must have exactly the sent field keys and values after those
same fallbacks. Create publication responses retain the same creation-default
projection used for the Create draft response; Update and recovery publication
responses require the exact effective-plan field keys. Field ownership does not
depend on publication-version arithmetic.

After those checks succeed, mutation state restores the exact effective-plan
`fields`, `metadata`, and `timeouts`. The response supplies lifecycle values
and any parts of the endpoint identity that the plan leaves unknown.
A later Read remains authoritative and can expose Contentful-added defaults,
which `ignore_changes` can preserve through a subsequent managed update. When
Contentful contradicts a planned field, metadata, content type, or endpoint
identity, the provider reports an error and checkpoints the representable
response `fields`, `metadata`, and `content_type_id`, while retaining the requested
endpoint identity. The content type is a related-resource reference, not part of
the Entry endpoint. A refresh-disabled retry can plan replacement for a
contradictory content type; cleanup still addresses the intended Entry. A
successful refresh can restore the actual content type without scheduling
publication. Extra fields returned by Contentful neither change the configuration
nor establish that the provider wrote the draft.

The computed `published_version` exposes Contentful's `sys.publishedVersion`. Save a private `version` only when the response confirms the endpoint under the [identity policy](terraform-value-semantics.md#mutation-endpoint-identity).

## Entry and Content Type destroy

Entry destroy consumes no private `version`, performs no recovery GET, and
sends neither `X-Contentful-Version` nor `If-Match`. It always requests
whole-Entry unpublish before delete. A 404 response is benign, as is an exact
HTTP 400 response with `sys.id` `BadRequest` and message `Not published`;
destroy continues to delete after either result. Any other unpublish error
stops destroy before delete. Because Contentful does not enforce preconditions
on these operations, an Entry changed outside Terraform can still be deleted.
Content Type destroy follows the same error rules when deactivating before
deletion. An HTTP 401 stops either operation even if the body says `Not published`.

See [Entry unpublish and delete evidence](../research/entry-lifecycle.md#unpublish-and-delete-preconditions).

## Terraform guarantees used by recovery

The Framework runs resource plan modification after attribute plan modifiers. Where `UseStateForUnknown` preserves a known `published_version`, planning must restore unknown before an operation whose result can change it. Otherwise Core requires the prior value after apply. [Framework planning process](https://developer.hashicorp.com/terraform/plugin/framework/resources/plan-modification#plan-modification-process) and [v1.19.0 modifier implementation](https://github.com/hashicorp/terraform-plugin-framework/blob/c7ac25e86333d194946fb5e3fd1114e7d101fc23/resource/schema/int64planmodifier/use_state_for_unknown.go#L12-L59)

Core substitutes prior state for ignored paths on update. A complete Entry write therefore includes the refreshed values of ignored fields when another field changes. [Core planning behavior](https://github.com/hashicorp/terraform/blob/8b54d8708cc34f875aa59c3163893f72bdbf498a/docs/planning-behaviors.md#configuration-driven-behaviors)

Private state carries the pending draft version between operations. Terraform can persist returned state alongside an error, allowing a provider to record completed calls in a multi-request operation. Recheck these guarantees on [dependency upgrades](terraform-value-semantics.md#upgrade-triggers). [Framework private state](https://developer.hashicorp.com/terraform/plugin/framework/resources/private-state) and [error diagnostics](https://developer.hashicorp.com/terraform/plugin/framework/diagnostics#how-errors-affect-state)

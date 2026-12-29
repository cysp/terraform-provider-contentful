# Terraform value semantics

This contract is for maintainers changing schemas, planning, request conversion,
response projection, or how the provider sets state. For resource-specific rules, use the
[design index](README.md#design-contracts).

`Config`, `Plan`, and `State` refer to Terraform configuration, the
effective plan after lifecycle processing, and prior state. After apply, the
provider must return a value equivalent to each known planned value. An
unknown planned value can be filled from the Contentful response.
See the [evidence boundaries](README.md#evidence-boundaries)
before treating a service observation as a permanent API guarantee.

## Value states

Check both the container and each element before reading primitive values. Preserve known empty strings and collections. Apply the resource's omission or clearing rule to null, defer unknowns during configuration validation, and report unresolved request values at their exact attribute paths.

## Request conversion

Configuration validators generally defer null or unknown values that Terraform
may resolve during planning. Lifecycle request conversion is the strict boundary
before remote mutation. It must:

- preserve framework values until their state is known;
- apply an explicit null policy: omit, clear, or send an intentional null;
- accept known empty values when the schema permits them;
- reject any unresolved value needed by the remote request;
- reject invalid null children with path-specific errors; and
- require exactly one known, non-null alternative for a closed request union.

Resource Create and Update configuration is known when the lifecycle method
runs. For Optional+Computed attributes, check Config to determine whether the
attribute was supplied. Use Plan for the request value. An argument omitted from
configuration can still have a planned value after `ignore_changes` or defaulting.

| Config | Plan | Request conversion |
| --- | --- | --- |
| Omitted | Unknown | Omit the member if Contentful can supply the value. |
| Configured | Unknown | Reject the request. Never substitute Config for Plan. |
| Either | Known, non-null | Use the planned value when building the request. |
| Either | Null | Follow the attribute’s null policy. |

[Write-only arguments](https://developer.hashicorp.com/terraform/plugin/framework/resources/write-only-arguments)
are a separate case. Their planned value is always null, and the provider reads
the input from Config at apply.

An Optional+Computed attribute can have a configured value and still be unknown in the plan. Terraform normally resolves required and optional-only inputs by apply. Converter tests that inject unknowns for those inputs exercise a defensive check. In either case, a conversion error must stop the write before the provider calls Contentful.

## Response projection

Response conversion projects remote data into the Terraform schema; it does not
reapply request validation. A representable but semantically irregular response
should preserve as much structure as the schema safely allows, including parent
collections, element positions, recognized alternatives, and sibling values.
Lossy projection emits a path-specific warning. The projected value may be
invalid for a later request, in which case strict request conversion rejects it.

Response conversion must never introduce unknown values into state. The
following remain errors because they cannot be safely represented:

- invalid JSON or failed JSON normalization;
- a framework model/schema mismatch;
- failure to encode state or identity; and
- a missing identity when Terraform requires the provider to return one.

The generated OpenAPI client remains a stricter, earlier boundary. A payload
that cannot be decoded through its closed enums or discriminated unions may fail
before provider response conversion runs. Provider lenience applies only after
the generated client has produced a typed value that the Terraform schema can
represent, wholly or partially.

For object alternatives in a `oneOf`, ogen can detect members of both
alternatives even when only one satisfies all required properties. For example,
an Editor Interface layout item with `fieldId` and a string `name` matches the
field schema alone because a group also requires `groupId`. The decoder rejects
the item as ambiguous. A Live Preview Variables CMA error with an extra numeric
`statusCode` can fail the same way. A failed decode of a 404 response does
not establish that the resource is absent.

### JSON normalization

Opaque JSON normalization uses Go's `encoding/json` behavior throughout the
provider. It validates one complete document, orders object keys, retains array
order, escapes HTML and control characters in keys and values, and preserves
number tokens with `UseNumber` so large integers, decimal precision, exponent
notation, and negative zero are not rounded through floating-point conversion.

Terraform normalizes strings to Unicode NFC. After successful normalization,
if the JSON text is outside NFC, the provider escapes all non-ASCII code points
in that document using JSON UTF-16 escapes. This preserves distinct decoded
keys and string values when Terraform passes the JSON string through unchanged,
including a refreshed value retained by `ignore_changes` during a sibling update.
Requests still use the effective Plan. This rule does not cover plain strings or
Terraform map keys. App Installation continues to reject non-NFC parameter IDs.

Invalid UTF-8 and unpaired UTF-16 surrogates become the Unicode replacement
character. A valid surrogate pair following an unpaired surrogate is preserved:
`"\ud800\ud800\udc00"` normalizes to `"�𐀀"`. Object keys that become equal after
decoding follow the same last-value rule as duplicate keys. A malformed key
and an explicit replacement-character key can collide; the last value in
document order wins. This standard-library policy can change both malformed
string values and collision winners compared with the former JX normalization
pass.

App Installation and Extension parameters, Role policy constraints,
and Editor Interface settings use the checked normalization operation and report failures
at their attribute paths. Missing response members remain Terraform null. An
explicit JSON `null` remains a known JSON string inside an App Installation map
or another JSON string attribute. For App Installation, an omitted or JSON
`null` parameters document becomes a Terraform null map. An empty object
becomes an empty map. The existing fallback normalizers
retain the original input on failure for callers that own their
validation or preserve opaque values. Neither fallback performs an additional
decode after successful normalization.

## Lifecycle ownership and plan consistency

After Create or Update, state must remain consistent with every known effective
Plan value. Post-mutation state construction starts with the complete response
projection, compares each constrained API-backed value against it, and restores
the exact Plan representation only after every comparison is semantically
equivalent. If Contentful meaningfully contradicts the Plan, the provider emits
a consistency error and retains complete, truthful response-derived recovery
state; it never hides the contradiction by copying Plan values over it. Unknown
values come from the response. Projection warnings are retained. A later Read
skips this reconciliation and projects the remote
representation so meaningful remote drift remains visible.

### Timeout-only updates

Resources that use `saveTimeoutOnlyUpdate` compare the effective plan with
prior state before validating a CMA payload. If only timeouts changed, the
provider sets them in a copy of prior state and returns that state and its
identity. An imported value retained by `ignore_changes` can therefore survive
a local timeout edit. A later Read observes external edits made after planning.
If refresh already placed a correction in the effective plan, apply performs the
remote update under its usual preconditions, including when timeouts also change.
A local update preserves private `version` data without decoding it. A remote write
requiring that version must still pass the optimistic-lock barrier below.

Resources with write-only inputs or pending publication or activation determine
whether remote work is due from their own lifecycle contracts.

### Mutation endpoint identity

Mutation recovery retains requested path components in state, structured identity,
and the legacy multipart ID. Contentful supplies generated IDs. A known
planned ID must match the response but does not select a POST target. An explicitly
supplied App Action creation ID or validated App Key `jwk.kid` fingerprint also
selects the recovery target, even though it travels in the request body. Singleton body IDs, Environment Alias targets, and
related-resource references do not select the addressed endpoint; their value
reconciliation follows the resource-specific contract. The requested environment
or alias remains the address; the provider does not infer alias resolution from
a contradictory response.

A POST that relies on a server-generated ID cannot establish a recovery target
when Contentful returns an empty `sys.id`. Report an error without saving
state, identity or a private version. For an Entry, stop before publication.
The POST may have succeeded, so check for the created object before retrying.

A version belongs to the response's identified object. An identity contradiction
therefore clears the existing private `version` after state/identity encoding
succeeds; neither the returned version nor the stale pre-mutation version may
authorize another write. A later successful refresh must confirm the
requested identity before the provider can use the refreshed version for a write.
A mismatch on another attribute leaves the confirmed endpoint's returned version
intact. An identity mismatch also stops pending Entry publication or Content Type
activation. No follow-up publish or activate request uses that response's version. No path
repairs a conflict by reading and retrying a newer version.

See [Diagnostics and response state](#diagnostics-and-response-state) for the
order of state, identity, and private-data writes.

App and Webhook Signing Secret mutation responses must identify the requested
singleton before the provider acknowledges the submitted value. A PUT can take
effect before its acknowledgement is lost, as the [complete-key verification
experiment](../research/app-framework/request-signing.md#complete-key-verification-after-rotation-and-an-uncertain-write)
demonstrates. The [signing-secret value contract](signing-secret-write-only.md#mutation-boundary)
covers the provider's returned state, including its verifier, and Core persistence
after a failed Update.

For Preview Environment, Config omission selects generated-ID creation without
discarding known Plan constraints. See the
[preview environment design](content-preview-environments.md#concurrency-and-recovery)
for its state-to-plan configuration delta, and the
[API research](../research/content-preview-environments.md#concurrency-and-errors)
for observed version-locking limits.

Check plan consistency for each attribute, including those nested inside
known objects. Known null and empty values both constrain the result. This
also applies to Optional+Computed and Computed-only attributes when a default,
plan modifier, prior state or `ignore_changes` supplies a known value. A value
preserved from prior state must still agree with the response.

Null, omission, and known empty values remain distinct throughout request and
response conversion.

Terraform 1.15.8 with `terraform-plugin-framework` v1.19.0 was exercised with
the provider-side comparison temporarily removed so contradictory mutation
state reached Terraform Core directly. Core rejected known Plan values produced
by static defaults and `UseStateForUnknown` for Webhook `active`, `headers`, and
`headers[*].secret`, and Editor Interface `sidebar[*].disabled`. A contradictory
Create also retained the returned value in tainted recovery state. These are
version-specific observations. Recheck them on [Core or Framework upgrades](#upgrade-triggers).
Sanitized direct CMA observations for the affected Webhook and Editor Interface
values are recorded in
[Webhook observations](../research/webhooks.md#direct-configuration-observations) and
[Editor Interface observations](../research/editor-interfaces.md).

### Provider-private optimistic-lock barrier

For resources whose Contentful mutations require a version stored only in
provider-private state, inability to read or decode that version is a terminal
apply diagnostic. The provider must return before issuing any Contentful
mutation; a missing or malformed lock token must never degrade to version zero
or an unlocked request. Successfully decoded integer values are forwarded
without provider-side range validation, leaving Contentful to determine their
validity. This preserves Go's established integer decoding of JSON `null` as
zero. Taxonomy Delete is the one absence-handling exception: when Terraform
omits private data for a tainted replacement, the provider obtains the current
version with a GET before deleting.

[Entry publication and Content Type activation](entry-and-content-type-lifecycle.md#draft-versions-and-recovery) require the exact positive version from a confirmed draft write. The [HTTP retry policy](contentful-http-retry-policy.md) defines which requests the client can repeat.

### Delivery API key environments

The `environments` attribute on `contentful_delivery_api_key` has a deliberate
forward-compatibility policy:

- Config null with a null or unknown Plan omits the request member and asks
  Contentful to choose its default;
- a known Plan is serialized even when Config is null, so a default or
  state-preserved value remains the request source;
- Config known with Plan unknown is rejected before Contentful I/O;
- known empty serializes an explicit `[]`; and
- response conversion reflects the environment links returned by Contentful
  without inventing a default identifier.

Contentful has previously canonicalized both omission and `[]` to a non-empty
default environment. When that happens, an explicitly configured empty list
cannot equal the post-mutation state, and Terraform may report an inconsistent
result. Rejecting empty lists would avoid that symptom only by making current
service behavior a permanent provider restriction. The provider instead keeps
empty input valid and treats the canonicalization conflict as a known
limitation. The supporting observations and their date are recorded in the
[Delivery API key environments note](../research/delivery-api-keys.md).

### Space enablements

All four Space Enablements attributes are independent Optional+Computed values.
Send each known, non-null planned value, including explicit `false` and values
preserved from prior state. When configuration omits an attribute, omit it from
the request if its planned value is null or unknown. Reject an unknown planned
value for a configured attribute before calling Contentful.

Contentful currently validates the presence and equality of
`cross_space_links` and `space_templates`, but the CMA request schema represents
all four members as optional. The provider does not make that current server
policy a Terraform configuration invariant: it sends the planned members
without inferring a sibling or requiring equality, and surfaces any CMA
validation response. The first-party contract and live CMA observations are
recorded in the [Space Enablements request values note](../research/space-enablements.md).

## Read identity

Managed Read compares response identity with the state attributes used to address
its GET before setting response state and ResourceIdentity or changing private
versions and pending publication or activation markers. A contradictory response produces an
attribute error and leaves prior state intact. App Action and App Event Subscription
perform this check before setting state from their endpoint-preserving projections.
Webhook Signing Secret retains its existing explicit check.

The comparison uses addressing attributes rather than requiring an existing
ResourceIdentity, so it also applies when reading legacy state and immediately
after import. An import with a contradictory Read fails without recording the
resource as managed. The requested environment or alias remains the address;
related-resource references and singleton body IDs are not endpoint identity.
Reads that check identity on encoded state finish projecting the response before
the check and return that same state with its identity. Matching responses
still expose ordinary remote drift and retain established redacted-value and
narrow canonicalization rules.

When a managed resource recognizes absence, Read returns null state and retains
the incoming resource identity. If the identity is fully null, Read copies the
declared identity attributes from prior state before removing the resource. An
identity encoding error leaves the state intact.
[Framework v1.19.0 validates identity even when Read returns null state](https://github.com/hashicorp/terraform-plugin-framework/blob/v1.19.0/internal/fwserver/server_readresource.go#L200-L211).

Read rejects a response from an unconfirmed target. This differs from mutation
recovery, which may need to retain the addressed target and returned values to
record a completed remote effect. Neither policy establishes that a successful
response is a transactionally stable snapshot of Contentful.

## Diagnostics and response state

Warnings from a representable response projection accompany the result. The
provider encodes state and identity in local variables, then sets both in the
Terraform response. An encoding error leaves both response values intact.

For ordinary versioned responses, the provider records or clears the private `version`
under the [endpoint identity policy](#mutation-endpoint-identity) only after
setting the matching state and identity. An encoding error leaves the prior
private version unchanged. A later private-data write error is reported without
rolling back the response state and identity. [Webhook credential verifier
changes](mutation-reconciliation.md#write-only-webhook-credentials) require
saving the verifiers before acknowledging the credential change in resource
state. Recording pending draft versions and handling missing versions remain
separate operations.

An error diagnostic does not universally prohibit returning state. Terraform
can persist state returned with an error so that a provider can record remote
effects completed before a later failure. Any such intermediate state must be
truthful and is a resource-local lifecycle decision because the resource owns
the meaning of its remote operations.

List results follow the same rule. When a resource representation is requested,
the provider returns identity and resource together once both encodings succeed.
Warnings accompany a complete result. An encoding error leaves both values unset.
An identity-only result remains valid when the request did not ask for the
resource representation.

## Upgrade triggers

Re-check these policies and their focused tests when any of the following
change:

- `terraform-plugin-framework`, Terraform Core, or the provider protocol;
- schema flags, defaults, plan modifiers, or resource identity schemas;
- generated OpenAPI enums, discriminators, or generator behavior;
- Contentful's null, empty, or defaulting behavior; or
- a resource gains a new multi-request lifecycle or private-state contract.

## Primary sources

- HashiCorp, [accessing values and lifecycle guarantees](https://developer.hashicorp.com/terraform/plugin/framework/handling-data/accessing-values#when-can-a-value-be-unknown-or-null).
- HashiCorp, [validation](https://developer.hashicorp.com/terraform/plugin/framework/validation), [diagnostics and error state](https://developer.hashicorp.com/terraform/plugin/framework/diagnostics#how-errors-affect-state), and [plan consistency](https://developer.hashicorp.com/terraform/plugin/framework/resources/plan-modification#terraform-data-consistency-rules).
- HashiCorp, [list resources](https://developer.hashicorp.com/terraform/plugin/framework/list-resources) and [resource identity](https://developer.hashicorp.com/terraform/plugin/framework/resources/identity).
- Framework v1.19.0 [`tfsdk.State`](https://github.com/hashicorp/terraform-plugin-framework/blob/v1.19.0/tfsdk/state.go), [`tfsdk.ResourceIdentity`](https://github.com/hashicorp/terraform-plugin-framework/blob/v1.19.0/tfsdk/resource_identity.go), and [Create handling](https://github.com/hashicorp/terraform-plugin-framework/blob/v1.19.0/internal/fwserver/server_createresource.go).
- The provider's local [editor-layout union](../../internal/contentful-management-go/openapi/schemas/editor-interface/layout-items.yml) and [taxonomy metadata enum](../../internal/contentful-management-go/openapi/schemas/content-type/metadata-taxonomy-item.yml), which illustrate closed generated-client alternatives.

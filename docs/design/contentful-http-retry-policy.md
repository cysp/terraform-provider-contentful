# Contentful HTTP retry policy

Read this contract when changing retries, deadlines, or mutation recovery.
It defines the provider HTTP layer's automatic retry and deadline boundaries
for Content Management API (CMA) and User Management API (UMA) requests. The implementation is in
[`contentful_http_client.go`](../../internal/provider/contentful_http_client.go).

| Request | Explicit 429 | Retryable transport failure or server response |
| --- | --- | --- |
| GET, HEAD, OPTIONS | Retry within the deadline | Retry within the deadline |
| POST, PUT, PATCH, DELETE | Retry within the deadline | Return the result without replay |

The response deadline and evidence limits below are part of this policy.

## Deadline budget

Every request through the management client has a finite context deadline. Resource and data-source
operations establish their configured Terraform timeout, normally defaulting
to two minutes, before calling the management client. Those operation deadlines remain
authoritative. If another call path, such as a list resource or internal management API
operation, reaches the provider HTTP layer without a deadline, that layer adds
the same two-minute provider default to the request.

The context deadline or cancellation is the effective retry budget. The HTTP
layer does not expose or enforce a practitioner-configurable retry count.
Backoff waits select on the request context, so a long Contentful reset value
cannot extend an operation past its deadline.

Before entering a retry wait for a retryable HTTP response, the provider
calculates the normal backoff. If the context is still active but that
response-retry wait cannot complete before its deadline, the provider declines
the retry immediately and returns the final HTTP response without draining it.
This differs from a context that has already expired or been cancelled, or that
expires or is cancelled during a retry wait: in those cases the context error
remains authoritative.

## Retry classification

The provider retries:

- explicit HTTP 429 responses for every method, following Contentful's
  documented rate-limit handling and first-party client practice; and
- eligible transport failures and server responses for safe GET, HEAD, and
  OPTIONS requests.

For safe methods, eligibility follows the pinned
[`retryablehttp.DefaultRetryPolicy`](https://github.com/hashicorp/go-retryablehttp/blob/v0.7.8/client.go#L472-L543).
It retries most transport errors and server errors other than 501. It excludes
recognized certificate-verification failures, invalid schemes or headers, and
exhausted redirects. Context cancellation and deadline expiry always stop
retrying. The [dependency pin](../../go.mod) determines this classification.

The provider does not transparently replay POST, PUT, PATCH, or DELETE after a
transport failure or an ordinary 5xx response. Those outcomes do not establish
whether Contentful committed the mutation, so replay could repeat an already
applied write.

### Rate-limit evidence

| Evidence | Establishes | Does not establish |
| --- | --- | --- |
| Contentful's [CMA rate-limit documentation](https://www.contentful.com/developers/docs/references/content-management-api/overview/#api-rate-limits) | 429 represents rate limiting and the reset interval tells clients when to retry | Whether a mutation returning 429 committed |
| Contentful's [first-party management SDK](https://github.com/contentful/contentful-management.js/blob/cc096a337f0e1db6114e8da645d69bb6eb90f11c/README.md#L387-L389) | The SDK retries 429 and 500 responses by default | A server commitment guarantee |

An explicit 429 response with no accompanying transport error retries the same
request body and version preconditions within the deadline. This includes
server-assigned creation, publication, activation, and deletion. The evidence
above supports this retry policy but does not establish an at-most-once server
commitment guarantee. Transport errors and ordinary 5xx responses remain
ambiguous and do not authorize automatic mutation replay.

All mutation requests reject redirects in both nested provider HTTP clients.
This covers method-preserving 307/308 and method-rewriting 301/302/303 responses.
The redirect policy examines the original request method so a proposed GET
redirect cannot hide an original POST, PUT, PATCH, or DELETE. Callers do not need
a separate context signal. Redirect rejection does not change explicit 429 retries.

GET, HEAD, and OPTIONS retain the existing redirect behavior: the inner client
uses a supplied CheckRedirect policy or the default ten-request limit. The outer
client has its own default policy and can follow a redirect returned by an inner
policy using http.ErrUseLastResponse. A caller-supplied policy cannot authorize
mutation redirects.

AppSigningSecret and WebhookSigningSecret mutations are unversioned singleton
overwrites/deletions. A read cannot establish complete-secret equality, so neither
resource can recover an ambiguous PUT by observing presence. See the
[signing-secret acknowledgement boundary](signing-secret-write-only.md#mutation-boundary)
and [webhook ownership contract](webhook-signing-secret.md).

AppEventSubscription PUT/DELETE similarly overwrite or delete an unversioned
singleton. Its configuration is readable, but reads cannot authorize a replay
across another actor's changes without a version precondition. Transport failures and ordinary 5xx responses
therefore stop these mutations without replay. See
[replacement and recovery](../resources/app_event_subscription.md#replacement-and-recovery).

AppAction POST creates a server-assigned identity unless a Function action has a
caller-supplied ID. Repeating a POST with the same supplied ID can overwrite the
existing Function action. PUT/DELETE mutate an unversioned definition. These calls retry explicit 429 responses within the deadline and reject redirects.
Transport failures and ordinary 5xx responses stop without replay.

## Backoff and final errors

For a valid `X-Contentful-RateLimit-Reset` response, the reset is the earliest
retry time. The provider waits for the reset plus 100ms and full jitter from a
contention window that starts at 500ms, doubles for each retryablehttp backoff
attempt, and caps at four seconds. The reset value itself is never multiplied.
Missing, invalid, or unrepresentable reset values retain retryablehttp's
`Retry-After` and linear-jitter fallback behavior.

When a 429 or 503 uses `Retry-After` and its delay in seconds exceeds the
range of a Go duration, the provider declines the retry and returns the
response. This prevents an overflow from shortening the wait.

The backoff implementation is
[`ContentfulRateLimitBackoff`](../../internal/provider/util/retry_backoff.go).

If retryablehttp reaches its terminal error-handler path, the final HTTP
response or underlying transport error is passed through rather than replaced
with a generic retry-exhaustion error. Cancellation or deadline expiry during a
backoff wait instead returns the context error and no prior 429 response.

## Safety boundary

For POST, PUT, PATCH, and DELETE generally, this policy prevents transparent
replay after transport failures and ordinary 5xx responses while retaining the
documented 429 behavior. Entry publication and Content Type activation use
only the exact version from a validated draft response. Retries never fetch
a newer version. A terminal HTTP 409 `VersionMismatch` stops
[automatic draft recovery](entry-and-content-type-lifecycle.md#draft-versions-and-recovery).

This does not provide at-most-once semantics across separate Terraform
operations or applies. In particular, repeating a create whose first result was
ambiguous can create another remote object when Contentful generates the
identifier. A failed or ambiguous draft write cannot establish which
version to publish or activate.

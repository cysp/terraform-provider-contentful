# Testing

## Suite layout

| Location | Purpose |
| --- | --- |
| `main_test.go` | CLI behavior |
| `internal/provider/*_test.go` | Provider model, schema, protocol, and lifecycle tests |
| `internal/provider/util/*_test.go` | Provider utility behavior |
| `internal/provider/testdata/` | Terraform configuration, query, upgrade, and fuzz fixtures |
| `internal/contentful-management-go/*_test.go` | Management client and value behavior |
| `internal/contentful-management-go/testing/*_test.go` | Mock API behavior and HTTP conformance |
| `internal/contentful-management-go/integration_tests/` | Generated client against the local mock API over HTTP |

Use `Test<Subject><Behavior>` for ordinary tests. Name comparable acceptance
scenarios `TestAcc<Subject>Resource<Scenario>`,
`TestAcc<Subject>DataSource<Scenario>`, or `TestAcc<Subject>ListResource<Scenario>`.
Keep combined resource contracts named for their shared concern. Spell acronyms
as `ID`, `API`, `HTTP`, `JSON`, and `JWK`, and use `RoundTrip` consistently. Name table cases
after inputs or expected behavior so `go test -run` can select them. Use named
table fields for behavior; do not branch on the case name or derive expected
results from the implementation being tested.

Use external test packages for exported behavior. When tests need unexported symbols, keep the symbols private and put the tests in the implementation package, conventionally in `*_internal_test.go`. Keep test-specific helpers beside their callers. Use `*_support_test.go` for shared setup and name larger fixtures, fault injectors, and recorders for their purpose.

## Go test structure

Run independent tests in parallel. Let the acceptance harness serialize live account access. Register server cleanup when the server starts. Use a separate bounded context for cleanup requests because Go cancels `t.Context()` before cleanup runs.

Record HTTP handler and worker errors and check them in the test goroutine after the workers finish. Synchronize on events or use controlled clocks for timing-sensitive tests. See the [Go testing package](https://pkg.go.dev/testing) and [test review guidance](https://go.dev/wiki/TestComments).

### Choosing generated inputs

Enumerate small finite domains when that is cheap, as in the
[Space Enablements request test](../internal/provider/space_enablements_model_request_test.go).
Use Rapid for combinations of nested values, optional members, ordering and
duplicates. Generate successful lists directly as well as mixed invalid lists.
Otherwise a single invalid child can prevent almost every long list from
reaching the assertions about successful conversion.

Use Go fuzzing for byte boundaries such as [JSON normalization](../internal/provider/jsontypes_test.go).
For complete CMA responses, byte mutations often fail before model conversion.
The [App Definition and Extension generators](../internal/provider/app_configuration_rapid_support_test.go)
exercise nested field types and parameter presence directly. Retain fixed
wire examples for the decoder and check identity and request fields
independently when a round trip could hide a matching mistake in both
directions. Give neighbouring fields distinct values so a swapped ID and
name or crossed validation lists are observable.

For mutation reconciliation, check the returned state, diagnostic paths and
whether the response confirmed the endpoint identity. Exercise both identity
and value mismatches under the [mutation endpoint identity rules](design/terraform-value-semantics.md#mutation-endpoint-identity).
Keep explicit examples for exact spellings, regressions and
lifecycle transitions. See [campaigns and failure replay](../DEVELOPMENT.md#property-and-fuzz-campaigns).

## Terraform acceptance tests

Acceptance tests run Terraform CLI through `resource.Test`. Use the shared
provider harness to configure a local API server or the live Contentful
account. In `provider_test`, `newTestCMAServer(t, options...)` creates an empty server
with the provider suite's rate limit. Seed the Space and Environment layout
each scenario needs. Use the [master alias fixture](design/cma-test-server-conformance.md#environment-aliases)
for an alias-enabled Space.
A provider factory creates a fresh provider instance per invocation.
Call `parallelWhenMocked(t)` for tests that support either mode; mock-only tests
can use `t.Parallel()` directly. This keeps the library's execution lifecycle
while preserving the repository's live account serialization requirement.

Choose checks for the behavior being proved:

- Use `ConfigStateChecks`, `statecheck.ExpectKnownValue`, `knownvalue`, and
  `tfjsonpath` for typed state assertions. Distinguish null, empty collections,
  strings, numbers, and booleans. Prefer exact nested values when the whole
  collection is part of the contract. Terraform already checks configured
  values against the plan; additional assertions are most useful for computed
  values, defaults, normalization, and regression boundaries.
- Use `statecheck.CompareValue(compare.ValuesSame())` across steps to prove a
  computed identity survives an update, or `CompareValuePairs` for related
  resources. Create each comparison inside its test so it cannot retain values
  from other tests.
- Use `ConfigPlanChecks` and `plancheck.ExpectResourceAction` for create,
  update, replacement, and no-op behavior. Keep checks at the phase where they
  matter: before apply for planned actions, after refresh for observed drift.
  Use `expectPriorValue` for the value in `Change.Before`. Choose
  `PostApplyPreRefresh` to inspect what Core persisted and
  `PostApplyPostRefresh` to check what the provider returned on Read.
  The library already rejects an unexpected non-empty final plan.
- Verify CLI import using `ImportStateVerify` against prior applied state when
  possible. For pre-existing remote fixtures, persist imported state and use a
  following configuration step to check its values and plan. CLI import steps
  run `ImportStateCheck`, not `Check` or `ConfigStateChecks`.
- For a missing object, [the import protocol test](../internal/provider/resource_identity_test.go)
  passes each resource's imported state and identity directly to Read. Check the
  requested endpoint, diagnostics and returned state there. The test supplies
  a decodable 404. Keep acceptance coverage when the endpoint's actual response,
  missing-parent behavior or Terraform import workflow adds evidence.
- Import-block steps selected through `ImportStateKind` only plan the import;
  they do not apply it or run `ImportStateCheck`, `ImportStateVerify`, `Check`,
  or `ConfigStateChecks`. Use `ImportPlanChecks.PreApply` to inspect the planned
  values. To verify persisted state after applying an import block, put the
  block in a normal configuration step and use `ConfigStateChecks`.
- Keep `ImportStateVerifyIgnore` narrow and explain why each value cannot be
  read during import, such as a write-only secret or a configured timeout.
  Cover the import mechanism the provider supports, including resource
  identity where applicable.
- Keep legacy `Check` callbacks when they inspect exact HTTP lifecycle
  observations or run during `RefreshState`, which does not execute
  `ConfigStateChecks`. `CheckDestroy` also uses the library's legacy callback
  type. Do not add generic adapters just to hide these supported interfaces.

A create/update scenario should prove the intended state transitions, retained
identity, and final cleanup. Test external deletion and drift where supported.
For invalid input, use `ExpectError` to identify the expected diagnostic.
`ExpectNonEmptyPlan` needs a specific reason; it must not hide accidental drift.
Check remote absence after destroy when deletion or retention is the behavior under test.

HTTP request and version oracles remain separate evidence from Terraform
state. Assert exact payload contents, version headers, and lifecycle ordering.
Use `newCMARequestRecorder` to inspect requests handled by the mock API. It
excludes HTTP 429 responses. For retry tests, record every attempt at the
point that injects the rate limit.

Construct valid JSON fixtures and expected payloads as Go objects and encode them
with the standard library. Author expected objects independently of production
conversion code and response fixtures. Preserve omitted members, explicit null,
empty collections, and zero values; mutate objects before encoding instead of
editing JSON substrings. Small package-local test helpers can handle encoding
and intentional response mutation without defining a fixture framework.

Retain raw strings when malformed JSON, duplicate keys, escaping, whitespace,
key order, or exact bytes are the behavior under test. In semantic-equality tests,
keep the planned and returned representations distinct so canonical encoding
does not erase the condition being tested. Keep HCL configuration expressions
separate from JSON fixture encoding.

A mocked acceptance pass proves behavior against the local API model; only a
live test or primary API evidence establishes Contentful compatibility.

See HashiCorp's [state checks](https://developer.hashicorp.com/terraform/plugin/testing/acceptance-tests/state-checks/resource),
[plan checks](https://developer.hashicorp.com/terraform/plugin/testing/acceptance-tests/plan-checks),
and [test step reference](https://pkg.go.dev/github.com/hashicorp/terraform-plugin-testing/helper/resource#TestStep).

## Reviewing test consolidation

Share a table when each case exercises the same contract and a failure names
the affected implementation. Keep distinct expectations visible in each case.
Separate scenarios when they need unrelated setup, a failure in one would
prevent the others from running, or the shared helper needs to select which
operation to call and which result to check.

When removing or combining tests, account for each affected behavior and lifecycle
transition in the pull request or review. Judge each check by the concrete faults
it detects and its maintenance cost, independently of how assertions are grouped.
Compare narrower ways to preserve useful protection before retiring it with
brittle setup or unrelated assertions. Identify replacement evidence for retained
guarantees and justify consequential coverage deliberately relinquished.

Check replacement evidence at the phase where the behavior occurs: importing a
value does not prove Create writes it, and checking state after refresh does not
prove import produced it. A focused check can establish a particular property
without proving the whole workflow.

Use a targeted negative control when replacement coverage is uncertain. To claim
regression detection, exercise the faulty behavior with unchanged expectations
and confirm the relevant failure and restored pass. Altering an expected value
shows that an assertion executes; report that narrower result. Keep this evidence
with the change rather than maintaining a separate coverage inventory.

## Terraform fixtures

Use `config.TestNameDirectory()` for a fixture owned by one test and
`config.TestStepDirectory()` when successive steps need separate files. Use
`config.StaticDirectory()` when several scenarios deliberately share a
fixture. Keep variables in `ConfigVariables` with `config.StringVariable`,
`config.BoolVariable`, and other typed constructors. For short HCL helpers,
use numbered format verbs and `%q` for quoted strings.

Rename test-name-based fixture directories with their tests. Format changed
fixtures with `terraform fmt`; query fixtures use the appropriate `.tfquery.hcl`
extension. See HashiCorp's [configuration reference](https://developer.hashicorp.com/terraform/plugin/testing/acceptance-tests/configuration).

Keep upgrade cases for distinct state formats and migration risks. If current
import produces the same relevant state, test the behavior after import. When
older state matters, save a synthetic fixture and record the release that
produced it. Start from separate copies when refresh could mask a migration
defect. Run a pinned earlier provider only when its execution is itself part
of the behavior being tested.

For commands, prerequisites, CLI selection, account isolation, and CI coverage,
see [Development: Tests](../DEVELOPMENT.md#tests).

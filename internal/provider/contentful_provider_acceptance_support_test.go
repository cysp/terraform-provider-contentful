package provider_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

func newTestCMAServer(t *testing.T, options ...cmt.ServerOption) *cmt.Server {
	t.Helper()

	options = append([]cmt.ServerOption{cmt.WithRateLimitPerSecond(1000)}, options...)
	server, err := cmt.NewContentfulManagementServer(options...)
	require.NoError(t, err)

	return server
}

func newTestCMAClient(t *testing.T, handler http.Handler) *cm.Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := cm.NewClient(server.URL, cm.NewAccessTokenSecuritySource(cmt.ValidAccessToken), cm.WithClient(cm.NewTransportClient(server.Client(), "acceptance-test")))
	require.NoError(t, err)

	return client
}

func makeTestAccProtoV6ProviderFactories(options ...Option) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"contentful": func() (tfprotov6.ProviderServer, error) {
			return providerserver.NewProtocol6WithError(New("test", options...))()
		},
	}
}

var testAccProtoV6ProviderFactories = makeTestAccProtoV6ProviderFactories()

type resourceTestHandlerResult interface {
	handlerError() error
}

var liveAcceptanceTestMutex sync.Mutex

func parallelWhenMocked(t *testing.T) {
	t.Helper()

	if os.Getenv("TF_ACC_MOCKED") != "" {
		t.Parallel()
	}
}

func skipWhenNotMocked(t *testing.T) {
	t.Helper()

	// With TF_ACC unset, ordinary Go tests still validate acceptance cases.
	if os.Getenv(resource.EnvTfAcc) != "" && os.Getenv("TF_ACC_MOCKED") == "" {
		t.Skip("mock-only acceptance test requires TF_ACC_MOCKED")
	}
}

// Each run starts from a fresh copy of the released state so a refresh
// cannot repair the input to the unrefreshed upgrade.
func testAccLegacyStateRefreshModes(t *testing.T, run func(*testing.T, bool)) {
	t.Helper()
	skipWhenNotMocked(t)

	for name, noRefresh := range map[string]bool{"without refresh": true, "with refresh": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			run(t, noRefresh)
		})
	}
}

// Both fixtures predate published_version. Only a refresh can observe the
// remote publication, and neither mode authorizes a write.
func legacyPublicationStep(directory, address string, noRefresh bool) resource.TestStep {
	publishedVersion := tfjsonpath.New("published_version")

	var expected knownvalue.Check = knownvalue.Int64Exact(1)

	if noRefresh {
		expected = knownvalue.Null()
	}

	return resource.TestStep{
		ConfigDirectory: config.StaticDirectory(directory),
		ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(address, plancheck.ResourceActionNoop),
			plancheck.ExpectKnownValue(address, publishedVersion, expected),
		}},
		ConfigStateChecks: []statecheck.StateCheck{
			statecheck.ExpectKnownValue(address, publishedVersion, expected),
		},
	}
}

func testAccMockedResource(t *testing.T, server http.Handler, testcase resource.TestCase) {
	t.Helper()
	skipWhenNotMocked(t)

	testAccResource(t, server, true, testcase)
}

func testAccMockableResource(t *testing.T, server http.Handler, testcase resource.TestCase) {
	t.Helper()

	testAccResource(t, server, false, testcase)
}

func testAccResource(t *testing.T, handler http.Handler, alwaysMock bool, testcase resource.TestCase) {
	t.Helper()

	testcase = validateAcceptanceTestCase(t, testcase)

	if result, ok := handler.(resourceTestHandlerResult); ok {
		t.Cleanup(func() {
			require.NoError(t, result.handlerError())
		})
	}

	switch {
	case alwaysMock || os.Getenv("TF_ACC_MOCKED") != "":
		if testcase.ProtoV6ProviderFactories != nil {
			t.Fatal("testcase.ProtoV6ProviderFactories must be nil for mocked acceptance tests")
		}

		var testserver *httptest.Server
		// resource.Test validates the case before skipping when TF_ACC is unset.
		if handler != nil && (os.Getenv(resource.EnvTfAcc) != "" || testcase.IsUnitTest) {
			testserver = httptest.NewServer(handler)
			t.Cleanup(testserver.Close)
		}

		testcase.ProtoV6ProviderFactories = makeTestAccProtoV6ProviderFactories(testProviderOptionsWithHTTPServer(testserver)...)
		resource.Test(t, testcase)

	default:
		// Live acceptance tests share one Contentful account and Space quota.
		// Serialize them to reduce contention. Mocked tests remain parallel and
		// independently exercise exact request counts.
		liveAcceptanceTestMutex.Lock()
		defer liveAcceptanceTestMutex.Unlock()

		if testcase.ProtoV6ProviderFactories == nil {
			testcase.ProtoV6ProviderFactories = testAccProtoV6ProviderFactories
		}

		resource.Test(t, testcase)
	}
}

func testProviderOptionsWithHTTPServer(testserver *httptest.Server) []Option {
	if testserver == nil {
		return nil
	}

	return []Option{
		WithContentfulURL(testserver.URL),
		WithHTTPClient(testserver.Client()),
		WithAccessToken(cmt.ValidAccessToken),
	}
}

var errIgnoredAcceptanceCheck = errors.New("acceptance assertion does not execute")

func validateAcceptanceTestCase(t *testing.T, testcase resource.TestCase) resource.TestCase {
	t.Helper()

	require.NoError(t, acceptanceTestCaseError(testcase))

	return testcase
}

func acceptanceTestCaseError(testcase resource.TestCase) error {
	for index, step := range testcase.Steps {
		if !step.ImportState {
			continue
		}

		switch {
		case step.Check != nil:
			return fmt.Errorf("%w: step %d: Check on an import step", errIgnoredAcceptanceCheck, index+1)
		case len(step.ConfigStateChecks) > 0:
			return fmt.Errorf("%w: step %d: ConfigStateChecks on an import step", errIgnoredAcceptanceCheck, index+1)
		case step.ImportStateCheck != nil && (step.ImportStateKind == resource.ImportBlockWithID || step.ImportStateKind == resource.ImportBlockWithResourceIdentity):
			return fmt.Errorf("%w: step %d: ImportStateCheck on an import-block planning step", errIgnoredAcceptanceCheck, index+1)
		}
	}

	return nil
}

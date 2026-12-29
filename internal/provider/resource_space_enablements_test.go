package provider_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"slices"
	"sync"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

var (
	errSpaceEnablementsRequestMismatch = errors.New("space enablements request mismatch")
	errSpaceEnablementsStoredMismatch  = errors.New("stored space enablements mismatch")
)

//nolint:paralleltest
func TestAccSpaceEnablementsResourceImport(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"space_id": config.StringVariable("0p38pssr0fi3"),
	}

	server.RegisterMasterEnvironmentAlias("0p38pssr0fi3")
	server.SetSpaceEnablements("0p38pssr0fi3", cm.SpaceEnablementData{
		CrossSpaceLinks: cm.NewOptSpaceEnablementField(cm.SpaceEnablementField{Enabled: true}),
		SpaceTemplates:  cm.NewOptSpaceEnablementField(cm.SpaceEnablementField{Enabled: true}),
	})

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory:  config.StaticDirectory("testdata/space_enablements_resource/minimal"),
				ConfigVariables:  configVariables,
				ResourceName:     "contentful_space_enablements.test",
				ImportState:      true,
				ImportStateId:    "0p38pssr0fi3",
				ImportStateCheck: testAccImportAttributes(map[string]string{"id": "0p38pssr0fi3", "space_id": "0p38pssr0fi3"}),
			},
		},
	})
}

func TestAccSpaceEnablementsResourceRejectsOneSidedCreate(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "master")

	recorder := &spaceEnablementsPutRecorder{next: server}
	testAccMockedResource(t, recorder, resource.TestCase{
		Steps: []resource.TestStep{{
			PreConfig: func() {
				recorder.expectNextRequestFields("1", map[string]bool{"crossSpaceLinks": true})
			},
			Config:      spaceEnablementsTestConfig("cross_space_links = true"),
			ExpectError: regexp.MustCompile(`Failed to configure space enablements(?s:.*)Error: ValidationFailed`),
		}},
	})
}

func TestAccSpaceEnablementsResourceRejectsOneSidedUpdateWithoutMutationAndConverges(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "master")

	recorder := &spaceEnablementsPutRecorder{next: server}
	testAccMockedResource(t, recorder, resource.TestCase{
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					recorder.expectNextRequestFields("1", map[string]bool{
						"crossSpaceLinks": false,
						"spaceTemplates":  false,
					})
				},
				Config: spaceEnablementsTestConfig("cross_space_links = false\n  space_templates = false"),
				Check:  requireStoredSpaceEnablements(t.Context(), server.Handler(), 2, false),
			},
			{
				PreConfig: func() {
					recorder.expectNextRequestFields("2", map[string]bool{
						"crossSpaceLinks": true,
						"spaceTemplates":  false,
					})
				},
				Config:      spaceEnablementsTestConfig("cross_space_links = true"),
				ExpectError: regexp.MustCompile(`Failed to update space enablements(?s:.*)Error: ValidationFailed`),
			},
			{
				PreConfig: func() {
					require.NoError(t, requireStoredSpaceEnablementsFields(t.Context(), server.Handler(), 2, false))
					recorder.expectNextRequestFields("2", map[string]bool{
						"crossSpaceLinks": true,
						"spaceTemplates":  true,
					})
				},
				Config: spaceEnablementsTestConfig("cross_space_links = true\n  space_templates = true"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: requireStoredSpaceEnablements(t.Context(), server.Handler(), 3, true),
			},
		},
	})
}

func TestAccSpaceEnablementsResourceRetransmitsImportedKnownValues(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterMasterEnvironmentAlias("space")
	server.SetSpaceEnablements("space", cm.SpaceEnablementData{
		CrossSpaceLinks: cm.NewOptSpaceEnablementField(cm.SpaceEnablementField{Enabled: true}),
		SpaceTemplates:  cm.NewOptSpaceEnablementField(cm.SpaceEnablementField{Enabled: true}),
		SuggestConcepts: cm.NewOptSpaceEnablementField(cm.SpaceEnablementField{Enabled: false}),
	})

	recorder := &spaceEnablementsPutRecorder{next: server}
	testAccMockedResource(t, recorder, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:             spaceEnablementsTestConfig(""),
				ResourceName:       "contentful_space_enablements.test",
				ImportState:        true,
				ImportStateId:      "space",
				ImportStatePersist: true,
			},
			{
				PreConfig: func() {
					recorder.expectNextRequestFields("1", map[string]bool{
						"crossSpaceLinks": true,
						"spaceTemplates":  true,
						"suggestConcepts": true,
					})
				},
				Config: spaceEnablementsTestConfig("suggest_concepts = true"),
			},
		},
	})
}

func spaceEnablementsTestConfig(values string) string {
	return fmt.Sprintf(`
resource "contentful_space_enablements" "test" {
  space_id = "space"
  %s
}
`, values)
}

type spaceEnablementsPutRecorder struct {
	next http.Handler
	mu   sync.Mutex

	expectedVersion string
	expectedFields  map[string]any
	validationError error
}

func (r *spaceEnablementsPutRecorder) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPut {
		r.next.ServeHTTP(responseWriter, request)

		return
	}

	body, err := io.ReadAll(request.Body)
	if err != nil {
		r.recordError(fmt.Errorf("read space enablements PUT: %w", err))
		responseWriter.WriteHeader(http.StatusBadRequest)

		return
	}

	request.Body = io.NopCloser(bytes.NewReader(body))
	response := httptest.NewRecorder()
	r.next.ServeHTTP(response, request)
	r.observePut(request, body, response.Code)

	maps.Copy(responseWriter.Header(), response.Header())
	responseWriter.WriteHeader(response.Code)

	_, err = responseWriter.Write(response.Body.Bytes())
	if err != nil {
		r.recordError(fmt.Errorf("write space enablements response: %w", err))
	}
}

func (r *spaceEnablementsPutRecorder) recordError(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.validationError = errors.Join(r.validationError, err)
}

func (r *spaceEnablementsPutRecorder) expectNextRequestFields(version string, expected map[string]bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.validateExpectedRequestLocked()

	r.expectedVersion = version

	r.expectedFields = make(map[string]any, len(expected))
	for key, enabled := range expected {
		r.expectedFields[key] = map[string]any{"enabled": enabled}
	}
}

func (r *spaceEnablementsPutRecorder) handlerError() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.validateExpectedRequestLocked()

	return r.validationError
}

func (r *spaceEnablementsPutRecorder) observePut(request *http.Request, body []byte, status int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.validationError != nil {
		return
	}

	var actual map[string]any

	err := json.Unmarshal(body, &actual)
	if err != nil {
		r.validationError = fmt.Errorf("decode space enablements PUT: %w", err)

		return
	}

	switch {
	case request.URL.RequestURI() != "/spaces/space/enablements":
		r.validationError = fmt.Errorf("%w: unexpected PUT to %s", errSpaceEnablementsRequestMismatch, request.URL.RequestURI())
	case r.expectedFields == nil:
		r.validationError = fmt.Errorf("%w: recorded more PUTs than expected", errSpaceEnablementsRequestMismatch)
	case !slices.Equal(request.Header.Values("X-Contentful-Version"), []string{r.expectedVersion}):
		r.validationError = fmt.Errorf("%w: PUT sent versions %q, want %s", errSpaceEnablementsRequestMismatch, request.Header.Values("X-Contentful-Version"), r.expectedVersion)
	case !reflect.DeepEqual(actual, r.expectedFields):
		r.validationError = fmt.Errorf("%w: PUT sent %v, want %v", errSpaceEnablementsRequestMismatch, actual, r.expectedFields)
	case status != http.StatusTooManyRequests:
		// A rate-limited attempt must match, but only a handled PUT consumes the expectation.
		r.expectedFields = nil
	}
}

func (r *spaceEnablementsPutRecorder) validateExpectedRequestLocked() {
	if r.expectedFields != nil && r.validationError == nil {
		r.validationError = fmt.Errorf("%w: expected PUT was not recorded", errSpaceEnablementsRequestMismatch)
	}
}

func TestSpaceEnablementsPutRecorderRequiresMatchingRetry(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		versions  []string
		wantError bool
	}{
		"matching":    {versions: []string{"1", "1"}},
		"wrong first": {versions: []string{"2", "1"}, wantError: true},
		"wrong retry": {versions: []string{"1", "2"}, wantError: true},
		"no retry":    {versions: []string{"1"}, wantError: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			status := http.StatusTooManyRequests
			recorder := &spaceEnablementsPutRecorder{next: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
			})}
			recorder.expectNextRequestFields("1", map[string]bool{"suggestConcepts": false})

			body := testJSON(map[string]any{"suggestConcepts": map[string]bool{"enabled": false}})
			for _, version := range test.versions {
				request := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/spaces/space/enablements", bytes.NewBufferString(body))
				request.Header.Set("X-Contentful-Version", version)

				response := httptest.NewRecorder()
				recorder.ServeHTTP(response, request)
				require.Equal(t, status, response.Code)
				status = http.StatusOK
			}

			if test.wantError {
				require.ErrorIs(t, recorder.handlerError(), errSpaceEnablementsRequestMismatch)
			} else {
				require.NoError(t, recorder.handlerError())
			}
		})
	}
}

func requireStoredSpaceEnablements(
	ctx context.Context,
	handler *cmt.Handler,
	expectedVersion int,
	expectedEnabled bool,
) resource.TestCheckFunc {
	return func(*terraform.State) error {
		return requireStoredSpaceEnablementsFields(ctx, handler, expectedVersion, expectedEnabled)
	}
}

func requireStoredSpaceEnablementsFields(
	ctx context.Context,
	handler *cmt.Handler,
	expectedVersion int,
	expectedEnabled bool,
) error {
	response, err := handler.GetSpaceEnablements(ctx, cm.GetSpaceEnablementsParams{SpaceID: "space"})
	if err != nil {
		return fmt.Errorf("get stored Space Enablements: %w", err)
	}

	enablements, ok := response.(*cm.SpaceEnablement)
	if !ok {
		return fmt.Errorf(
			"%w: response has type %T, want *contentfulmanagement.SpaceEnablement",
			errSpaceEnablementsStoredMismatch,
			response,
		)
	}

	if enablements.Sys.Version != expectedVersion {
		return fmt.Errorf(
			"%w: version is %d, want %d",
			errSpaceEnablementsStoredMismatch,
			enablements.Sys.Version,
			expectedVersion,
		)
	}

	expectedField := cm.NewOptSpaceEnablementField(cm.SpaceEnablementField{Enabled: expectedEnabled})
	if enablements.CrossSpaceLinks != expectedField || enablements.SpaceTemplates != expectedField {
		return fmt.Errorf(
			"%w: paired fields are %+v and %+v, want both %+v",
			errSpaceEnablementsStoredMismatch,
			enablements.CrossSpaceLinks,
			enablements.SpaceTemplates,
			expectedField,
		)
	}

	return nil
}

//nolint:paralleltest
func TestAccSpaceEnablementsResourceImportNotFound(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"space_id": config.StringVariable("0p38pssr0fi3"),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/space_enablements_resource/minimal"),
				ConfigVariables: configVariables,
				ResourceName:    "contentful_space_enablements.test",
				ImportState:     true,
				ImportStateId:   "nonexistent",
				ExpectError:     regexp.MustCompile(`Cannot import non-existent remote object`),
			},
		},
	})
}

func TestAccSpaceEnablementsResourceCreateUpdateDelete(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "master")

	configVariables := config.Variables{
		"space_id": config.StringVariable("0p38pssr0fi3"),
	}

	stepVariables1 := maps.Clone(configVariables)
	stepVariables1["cross_space_links"] = config.BoolVariable(false)
	stepVariables1["space_templates"] = config.BoolVariable(false)

	stepVariables2 := maps.Clone(configVariables)
	stepVariables2["cross_space_links"] = config.BoolVariable(true)
	stepVariables2["space_templates"] = config.BoolVariable(true)

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: stepVariables1,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_space_enablements.test", tfjsonpath.New("id"), knownvalue.StringExact("0p38pssr0fi3")),
					statecheck.ExpectKnownValue("contentful_space_enablements.test", tfjsonpath.New("cross_space_links"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("contentful_space_enablements.test", tfjsonpath.New("space_templates"), knownvalue.Bool(false)),
				},
			},
			{
				ConfigDirectory:  config.TestNameDirectory(),
				ConfigVariables:  stepVariables2,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("contentful_space_enablements.test", plancheck.ResourceActionUpdate)}},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_space_enablements.test", tfjsonpath.New("id"), knownvalue.StringExact("0p38pssr0fi3")),
					statecheck.ExpectKnownValue("contentful_space_enablements.test", tfjsonpath.New("cross_space_links"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("contentful_space_enablements.test", tfjsonpath.New("space_templates"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

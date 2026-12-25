package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/require"
)

func removeContentTypePublishedVersion(response map[string]any) {
	delete(mustContentTypeResponseObject(response["sys"]), "publishedVersion")
}

func putExternalContentTypeDraft(request *http.Request, server *cmt.Server, contentTypeID, name, description string) error {
	currentResponse, err := server.Handler().GetContentType(request.Context(), cm.GetContentTypeParams{
		SpaceID: "space", EnvironmentID: "environment", ContentTypeID: contentTypeID,
	})
	if err != nil {
		return fmt.Errorf("get Content Type before racing request: %w", err)
	}

	current, ok := currentResponse.(*cm.ContentType)
	if !ok {
		return fmt.Errorf("%w: got %T while reading draft before race", errUnexpectedContentTypeResponseType, currentResponse)
	}

	wireCurrent, err := json.Marshal(current)
	if err != nil {
		return fmt.Errorf("encode draft before racing request: %w", err)
	}

	var racingDraft cm.ContentTypeRequestData

	err = json.Unmarshal(wireCurrent, &racingDraft)
	if err != nil {
		return fmt.Errorf("decode draft before racing request: %w", err)
	}

	racingDraft.Name = name
	racingDraft.Description = cm.NewOptNilString(description)

	response, err := server.Handler().PutContentType(request.Context(), &racingDraft, cm.PutContentTypeParams{
		SpaceID: "space", EnvironmentID: "environment", ContentTypeID: contentTypeID, XContentfulVersion: cm.NewOptInt(current.Sys.Version),
	})
	if err != nil {
		return fmt.Errorf("create racing external draft: %w", err)
	}

	if _, ok := response.(*cm.ContentTypeStatusCode); !ok {
		return fmt.Errorf("%w: got %T while creating racing external draft", errUnexpectedContentTypeResponseType, response)
	}

	return nil
}

func putIdenticalExternalContentTypeDraft(t *testing.T, server *cmt.Server, contentTypeID string, version int) {
	t.Helper()

	currentResponse, err := server.Handler().GetContentType(t.Context(), cm.GetContentTypeParams{
		SpaceID: "space", EnvironmentID: "environment", ContentTypeID: contentTypeID,
	})
	require.NoError(t, err)

	current, ok := currentResponse.(*cm.ContentType)
	require.True(t, ok)
	require.Equal(t, version, current.Sys.Version)

	wireCurrent, err := json.Marshal(current)
	require.NoError(t, err)

	var identicalDraft cm.ContentTypeRequestData
	require.NoError(t, json.Unmarshal(wireCurrent, &identicalDraft))

	response, err := server.Handler().PutContentType(t.Context(), &identicalDraft, cm.PutContentTypeParams{
		SpaceID: "space", EnvironmentID: "environment", ContentTypeID: contentTypeID, XContentfulVersion: cm.NewOptInt(version),
	})
	require.NoError(t, err)
	require.IsType(t, &cm.ContentTypeStatusCode{}, response)
}

func mustContentTypeResponseObject(value any) map[string]any {
	converted, ok := value.(map[string]any)
	if !ok {
		panic(fmt.Sprintf("unexpected injected content type response object %T", value))
	}

	return converted
}

func contentTypeResponseMutator(t *testing.T, mutate func(map[string]any)) func(string) string {
	t.Helper()

	return func(body string) string {
		var response map[string]any

		decodeErr := json.Unmarshal([]byte(body), &response)
		if decodeErr != nil {
			t.Errorf("decode injected content type response: %v", decodeErr)

			return body
		}

		mutate(response)

		mutated, err := json.Marshal(response)
		if err != nil {
			t.Errorf("encode injected content type response: %v", err)

			return body
		}

		return string(mutated)
	}
}

type contentTypeActivationTestHandler struct {
	delegate                            *cmt.Server
	override                            atomic.Pointer[contentTypeVersionOverride]
	failActivation                      atomic.Bool
	activationVersionMismatchStatus     atomic.Int64
	rateLimitPut                        atomic.Bool
	rateLimitActivation                 atomic.Bool
	activationFailureAfterSuccessStatus atomic.Int64
	activationFailureReturned           atomic.Bool

	mu               sync.Mutex
	err              error
	rawRequests      []contentTypeRawRequest
	beforeActivation func(*http.Request)
	beforePut        func(*http.Request)
	// mutatePutResponse is deliberately an HTTP-test-only fault injector. It
	// models a CMA success response that contradicts the accepted request.
	mutatePutResponse        func(string) string
	mutateActivationResponse func(string) string
	mutateReadResponse       func(string) string
}

type contentTypeVersionOverride struct {
	path    string
	version int
}

func (h *contentTypeActivationTestHandler) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodGet && strings.Contains(request.URL.Path, "/content_types/") && h.activationFailureReturned.Load() {
		if !h.recordEvent(contentTypeOperationGet, responseWriter, request) {
			return
		}
	}

	if request.Method == http.MethodGet && strings.Contains(request.URL.Path, "/content_types/") &&
		!strings.HasSuffix(request.URL.Path, "/editor_interface") {
		if mutateReadResponse := takeContentTypeHook(&h.mu, &h.mutateReadResponse); mutateReadResponse != nil {
			recorder := httptest.NewRecorder()
			h.delegate.ServeHTTP(recorder, request)

			h.writeResponse(responseWriter, recorder, []byte(mutateReadResponse(recorder.Body.String())))

			return
		}
	}

	if request.Method == http.MethodPut && strings.HasSuffix(request.URL.Path, "/published") {
		h.serveActivation(responseWriter, request)

		return
	}

	if request.Method == http.MethodPut &&
		strings.Contains(request.URL.Path, "/content_types/") &&
		!strings.HasSuffix(request.URL.Path, "/editor_interface") {
		if !h.recordEvent(contentTypeOperationPut, responseWriter, request) {
			return
		}

		if h.rateLimitPut.Swap(false) {
			responseWriter.Header().Set("Retry-After", "0")

			message := "Injected content type draft rate limit"
			_ = cmt.WriteContentfulManagementErrorResponse(responseWriter, http.StatusTooManyRequests, "RateLimitExceeded", &message, nil)

			return
		}

		if beforePut := takeContentTypeHook(&h.mu, &h.beforePut); beforePut != nil {
			beforePut(request)
		}

		if mutatePutResponse := takeContentTypeHook(&h.mu, &h.mutatePutResponse); mutatePutResponse != nil {
			recorder := httptest.NewRecorder()
			h.delegate.ServeHTTP(recorder, request)

			h.writeResponse(responseWriter, recorder, []byte(mutatePutResponse(recorder.Body.String())))

			return
		}

		h.serveMutation(responseWriter, request)

		return
	}

	h.delegate.ServeHTTP(responseWriter, request)
}

func (h *contentTypeActivationTestHandler) serveActivation(responseWriter http.ResponseWriter, request *http.Request) {
	if !h.recordEvent(contentTypeOperationActivate, responseWriter, request) {
		return
	}

	if h.rateLimitActivation.Swap(false) {
		responseWriter.Header().Set("Retry-After", "0")

		message := "Injected content type activation rate limit"
		_ = cmt.WriteContentfulManagementErrorResponse(responseWriter, http.StatusTooManyRequests, "RateLimitExceeded", &message, nil)

		return
	}

	if beforeActivation := takeContentTypeHook(&h.mu, &h.beforeActivation); beforeActivation != nil {
		beforeActivation(request)
	}

	if status := h.activationVersionMismatchStatus.Swap(0); status != 0 {
		message := "Injected initial content type activation VersionMismatch"
		_ = cmt.WriteContentfulManagementErrorResponse(responseWriter, int(status), "VersionMismatch", &message, nil)

		return
	}

	if h.failActivation.Load() {
		h.activationFailureReturned.Store(true)

		message := "Injected content type activation failure"
		_ = cmt.WriteContentfulManagementErrorResponse(
			responseWriter,
			http.StatusUnprocessableEntity,
			"ValidationFailed",
			&message,
			nil,
		)

		return
	}

	mutateActivationResponse := takeContentTypeHook(&h.mu, &h.mutateActivationResponse)
	if h.activationFailureAfterSuccessStatus.Load() == 0 && mutateActivationResponse == nil {
		h.serveMutation(responseWriter, request)

		return
	}

	recorder := httptest.NewRecorder()
	h.delegate.ServeHTTP(recorder, request)

	if mutateActivationResponse != nil {
		h.writeResponse(responseWriter, recorder, []byte(mutateActivationResponse(recorder.Body.String())))

		return
	}

	if recorder.Code >= http.StatusOK && recorder.Code < http.StatusMultipleChoices {
		failureStatus := int(h.activationFailureAfterSuccessStatus.Swap(0))
		if failureStatus != 0 {
			h.activationFailureReturned.Store(true)

			message := "Injected content type activation response failure"
			_ = cmt.WriteContentfulManagementErrorResponse(
				responseWriter,
				failureStatus,
				"ServerError",
				&message,
				nil,
			)

			return
		}
	}

	h.writeResponse(responseWriter, recorder, recorder.Body.Bytes())
}

// Only use with concrete environments. SetContentTypeResponse stores by the
// returned identity, which would be the alias for requests through an alias.
func (h *contentTypeActivationTestHandler) overrideVersionOnce(path string, version int) {
	h.override.Store(&contentTypeVersionOverride{path: "/spaces/space/environments/environment/content_types/" + path, version: version})
}

func (h *contentTypeActivationTestHandler) serveMutation(w http.ResponseWriter, request *http.Request) {
	override := h.override.Load()
	if override == nil || request.URL.Path != override.path {
		h.delegate.ServeHTTP(w, request)

		return
	}

	// Let the fake enforce the original headers and apply publication and
	// Editor Interface side effects before changing just the returned version.
	recorder := httptest.NewRecorder()
	h.delegate.ServeHTTP(recorder, request)

	if recorder.Code < http.StatusOK || recorder.Code >= http.StatusMultipleChoices || !h.override.CompareAndSwap(override, nil) {
		h.writeResponse(w, recorder, recorder.Body.Bytes())

		return
	}

	var response cm.ContentType

	err := json.Unmarshal(recorder.Body.Bytes(), &response)
	if err != nil {
		h.recordError(fmt.Errorf("decode content type for version override: %w", err))
		h.writeResponse(w, recorder, recorder.Body.Bytes())

		return
	}

	response.Sys.Version = override.version

	body, err := json.Marshal(&response)
	if err != nil {
		h.recordError(fmt.Errorf("encode content type version override: %w", err))
		h.writeResponse(w, recorder, recorder.Body.Bytes())

		return
	}

	h.delegate.SetContentTypeResponse(response)
	h.writeResponse(w, recorder, body)
}

func (h *contentTypeActivationTestHandler) writeResponse(w http.ResponseWriter, recorder *httptest.ResponseRecorder, body []byte) {
	for name, values := range recorder.Header() {
		w.Header()[name] = append([]string(nil), values...)
	}

	if len(body) != recorder.Body.Len() {
		w.Header().Del("Content-Length")
	}

	w.WriteHeader(recorder.Code)

	_, err := w.Write(body)
	h.recordError(err)
}

//nolint:ireturn // Returns the concrete callback type supplied by the caller.
func takeContentTypeHook[T func(*http.Request) | func(string) string](mu *sync.Mutex, hook *T) T {
	mu.Lock()
	defer mu.Unlock()

	current := *hook
	*hook = nil

	return current
}

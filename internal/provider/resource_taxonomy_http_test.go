package provider_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/require"
)

func deleteTaxonomyConceptRemote(ctx context.Context, server *cmt.Server, conceptID string) error {
	const organizationID = "organization-id"

	response, err := server.Handler().GetTaxonomyConcept(ctx, cm.GetTaxonomyConceptParams{
		OrganizationID: organizationID, TaxonomyConceptID: conceptID,
	})
	if err != nil {
		return fmt.Errorf("get taxonomy concept: %w", err)
	}

	concept, ok := response.(*cm.TaxonomyConcept)
	if !ok {
		return fmt.Errorf("%w: taxonomy concept: %T", errUnexpectedTaxonomyResponse, response)
	}

	deleted, err := server.Handler().DeleteTaxonomyConcept(ctx, cm.DeleteTaxonomyConceptParams{
		OrganizationID: organizationID, TaxonomyConceptID: conceptID, XContentfulVersion: concept.Sys.Version,
	})
	if err != nil {
		return fmt.Errorf("delete taxonomy concept: %w", err)
	}

	if _, ok := deleted.(*cm.NoContent); !ok {
		return fmt.Errorf("%w: taxonomy concept deletion: %T", errUnexpectedTaxonomyResponse, deleted)
	}

	return nil
}

func deleteTaxonomyConceptSchemeRemote(ctx context.Context, server *cmt.Server, organizationID, schemeID string) error {
	response, err := server.Handler().GetTaxonomyConceptScheme(ctx, cm.GetTaxonomyConceptSchemeParams{
		OrganizationID: organizationID, TaxonomyConceptSchemeID: schemeID,
	})
	if err != nil {
		return fmt.Errorf("get taxonomy concept scheme: %w", err)
	}

	scheme, ok := response.(*cm.TaxonomyConceptScheme)
	if !ok {
		return fmt.Errorf("%w: taxonomy concept scheme: %T", errUnexpectedTaxonomyResponse, response)
	}

	deleted, err := server.Handler().DeleteTaxonomyConceptScheme(ctx, cm.DeleteTaxonomyConceptSchemeParams{
		OrganizationID: organizationID, TaxonomyConceptSchemeID: schemeID, XContentfulVersion: scheme.Sys.Version,
	})
	if err != nil {
		return fmt.Errorf("delete taxonomy concept scheme: %w", err)
	}

	if _, ok := deleted.(*cm.NoContent); !ok {
		return fmt.Errorf("%w: taxonomy concept scheme deletion: %T", errUnexpectedTaxonomyResponse, deleted)
	}

	return nil
}

type taxonomyRequestHook struct {
	next http.Handler

	mu     sync.Mutex
	method string
	path   string
	hook   func() error
	called bool
}

type taxonomyResponseFailure struct {
	next http.Handler

	mu     sync.Mutex
	method string
	path   string
	called bool
}

type taxonomyRequestBodyRecorder struct {
	next http.Handler

	mu       sync.Mutex
	requests []taxonomyRequestBody
}

type taxonomyRequestBody struct {
	method  string
	path    string
	version string
	body    []byte
}

type taxonomyResponseStatusWriter struct {
	http.ResponseWriter

	statusCode int
}

func (w *taxonomyResponseStatusWriter) WriteHeader(statusCode int) {
	if w.statusCode != 0 {
		return
	}

	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *taxonomyResponseStatusWriter) Write(body []byte) (int, error) {
	if w.statusCode == 0 {
		w.WriteHeader(http.StatusOK)
	}

	written, err := w.ResponseWriter.Write(body)
	if err != nil {
		return written, fmt.Errorf("write taxonomy response: %w", err)
	}

	return written, nil
}

func (r *taxonomyRequestBodyRecorder) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
	version := strings.Join(request.Header.Values("X-Contentful-Version"), ",")

	body, err := io.ReadAll(request.Body)
	if err == nil {
		request.Body = io.NopCloser(bytes.NewReader(body))
	}

	statusWriter := &taxonomyResponseStatusWriter{ResponseWriter: responseWriter}
	r.next.ServeHTTP(statusWriter, request)

	// A rate-limited attempt never reaches the CMA handler and is retried by
	// the client. Lifecycle assertions count handled requests, not transport
	// attempts rejected by the outer test-server limiter.
	if err == nil && statusWriter.statusCode != http.StatusTooManyRequests {
		r.mu.Lock()
		r.requests = append(r.requests, taxonomyRequestBody{method: request.Method, path: request.URL.Path, version: version, body: body})
		r.mu.Unlock()
	}
}

func (r *taxonomyRequestBodyRecorder) matchingRequests(method, path string) []taxonomyRequestBody {
	r.mu.Lock()
	defer r.mu.Unlock()

	var matches []taxonomyRequestBody

	for _, recorded := range r.requests {
		if recorded.method == method && strings.HasSuffix(recorded.path, path) {
			matches = append(matches, recorded)
		}
	}

	return matches
}

func (r *taxonomyRequestBodyRecorder) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.requests = nil
}

func (r *taxonomyRequestBodyRecorder) request(method, path string) (map[string]json.RawMessage, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, recorded := range r.requests {
		if recorded.method != method || !strings.HasSuffix(recorded.path, path) {
			continue
		}

		fields := map[string]json.RawMessage{}

		err := json.Unmarshal(recorded.body, &fields)
		if err != nil {
			return nil, false
		}

		return fields, true
	}

	return nil, false
}

func (f *taxonomyResponseFailure) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
	if f.consume(request.Method, request.URL.Path) {
		http.Error(responseWriter, "injected taxonomy failure", http.StatusBadRequest)

		return
	}

	f.next.ServeHTTP(responseWriter, request)
}

func (f *taxonomyResponseFailure) failOnce(method, path string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.method, f.path, f.called = method, path, false
}

func (f *taxonomyResponseFailure) consume(method, path string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	if method != f.method || !strings.HasSuffix(path, f.path) || f.called {
		return false
	}

	f.called = true

	return true
}

func (f *taxonomyResponseFailure) wasCalled() bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.called
}

func (h *taxonomyRequestHook) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
	hook := h.consume(request.Method, request.URL.Path)
	if hook != nil {
		err := hook()
		if err != nil {
			http.Error(responseWriter, err.Error(), http.StatusInternalServerError)

			return
		}
	}

	h.next.ServeHTTP(responseWriter, request)
}

func (h *taxonomyRequestHook) runOnce(method, path string, hook func() error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.method, h.path, h.hook, h.called = method, path, hook, false
}

func (h *taxonomyRequestHook) consume(method, path string) func() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if method != h.method || !strings.HasSuffix(path, h.path) {
		return nil
	}

	hook := h.hook
	h.method, h.path, h.hook, h.called = "", "", nil, true

	return hook
}

func (h *taxonomyRequestHook) wasCalled() bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.called
}

type taxonomyResponseMutator struct {
	next http.Handler

	mu     sync.Mutex
	method string
	path   string
	mutate func(map[string]any) error
	err    error
}

func newTaxonomyResponseMutator(t *testing.T, next http.Handler) *taxonomyResponseMutator {
	t.Helper()

	mutator := &taxonomyResponseMutator{next: next}

	t.Cleanup(func() {
		mutator.mu.Lock()
		defer mutator.mu.Unlock()

		require.NoError(t, mutator.err)
	})

	return mutator
}

func (m *taxonomyResponseMutator) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
	recorder := httptest.NewRecorder()
	m.next.ServeHTTP(recorder, request)

	body := recorder.Body.Bytes()

	if recorder.Code >= http.StatusOK && recorder.Code < http.StatusMultipleChoices {
		body = m.mutateResponse(request.Method, request.URL.Path, body)
	}

	for key, values := range recorder.Header() {
		responseWriter.Header()[key] = append([]string(nil), values...)
	}

	responseWriter.Header().Del("Content-Length")
	responseWriter.WriteHeader(recorder.Code)

	_, _ = io.Copy(responseWriter, bytes.NewReader(body))
}

func (m *taxonomyResponseMutator) mutateResponse(method, path string, body []byte) []byte {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.mutate == nil || method != m.method || path != m.path || m.err != nil {
		return body
	}

	mutate := m.mutate
	m.mutate = nil

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()

	var document map[string]any

	err := decoder.Decode(&document)
	if err != nil {
		m.err = fmt.Errorf("decode taxonomy response for %s %s: %w", method, path, err)

		return body
	}

	if !json.Valid(body) {
		m.err = fmt.Errorf("%w: trailing data for %s %s", errUnexpectedTaxonomyResponse, method, path)

		return body
	}

	err = mutate(document)
	if err != nil {
		m.err = fmt.Errorf("mutate taxonomy response for %s %s: %w", method, path, err)

		return body
	}

	return []byte(testJSON(document))
}

func (m *taxonomyResponseMutator) mutateOnce(method, path string, mutate func(map[string]any) error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.method, m.path, m.mutate = method, "/organizations/organization-id"+path, mutate
}

func (m *taxonomyResponseMutator) replaceIdentityOnce(method, path, organizationID, resourceID string) {
	m.mutateOnce(method, path, func(document map[string]any) error {
		sys, _ := document["sys"].(map[string]any)
		organization, _ := sys["organization"].(map[string]any)

		organizationSys, ok := organization["sys"].(map[string]any)
		if !ok {
			return fmt.Errorf("%w: missing sys.organization.sys", errUnexpectedTaxonomyResponse)
		}

		organizationSys["id"] = organizationID
		sys["id"] = resourceID

		return nil
	})
}

func (m *taxonomyResponseMutator) removeIdentityOnce(method, path string) {
	m.mutateOnce(method, path, func(document map[string]any) error {
		sys, ok := document["sys"].(map[string]any)
		if !ok {
			return fmt.Errorf("%w: missing sys", errUnexpectedTaxonomyResponse)
		}

		delete(sys, "id")
		delete(sys, "organization")

		return nil
	})
}

func (m *taxonomyResponseMutator) dropPreferredLabelOnce(method, path, locale string) {
	m.mutateOnce(method, path, func(document map[string]any) error {
		labels, ok := document["prefLabel"].(map[string]any)
		if !ok {
			return fmt.Errorf("%w: missing prefLabel", errUnexpectedTaxonomyResponse)
		}

		delete(labels, locale)

		return nil
	})
}

func TestTaxonomyResponseMutatorReplacesPendingIdentityFault(t *testing.T) {
	t.Parallel()

	const (
		path     = "/taxonomy/concepts/furniture"
		endpoint = "/organizations/organization-id" + path
	)

	identity := map[string]any{
		"id":           "furniture",
		"organization": map[string]any{"sys": map[string]any{"id": "organization-id"}},
	}
	body := testJSON(map[string]any{"sys": identity, "prefLabel": map[string]string{"en-US": "Furniture"}})
	want := testJSON(map[string]any{"sys": identity, "prefLabel": map[string]string{}})

	mutator := &taxonomyResponseMutator{}
	mutator.replaceIdentityOnce(http.MethodGet, path, "other-organization", "other-resource")
	mutator.dropPreferredLabelOnce(http.MethodGet, path, "en-US")

	got := mutator.mutateResponse(http.MethodGet, endpoint, []byte(body))
	require.JSONEq(t, want, string(got))
	require.Equal(t, []byte(body), mutator.mutateResponse(http.MethodGet, endpoint, []byte(body)))
}

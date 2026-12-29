package provider_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

type cmaRequestRecorder struct {
	next http.Handler

	mu       sync.Mutex
	requests []recordedCMARequest
	readErr  error
}

func newCMARequestRecorder(t *testing.T, next http.Handler) *cmaRequestRecorder {
	t.Helper()

	recorder := &cmaRequestRecorder{next: next}

	t.Cleanup(func() {
		recorder.mu.Lock()
		defer recorder.mu.Unlock()

		assert.NoError(t, recorder.readErr)
	})

	return recorder
}

type recordedCMARequest struct {
	method  string
	path    string
	version string
	body    []byte
}

type cmaResponseStatusWriter struct {
	http.ResponseWriter

	statusCode int
}

func (w *cmaResponseStatusWriter) WriteHeader(statusCode int) {
	if w.statusCode != 0 {
		return
	}

	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *cmaResponseStatusWriter) Write(body []byte) (int, error) {
	if w.statusCode == 0 {
		w.WriteHeader(http.StatusOK)
	}

	written, err := w.ResponseWriter.Write(body)
	if err != nil {
		return written, fmt.Errorf("write CMA response: %w", err)
	}

	return written, nil
}

func (r *cmaRequestRecorder) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
	version := strings.Join(request.Header.Values("X-Contentful-Version"), ",")

	body, err := io.ReadAll(request.Body)
	if err != nil {
		r.mu.Lock()
		r.readErr = err
		r.mu.Unlock()
		http.Error(responseWriter, "failed to record request", http.StatusBadRequest)

		return
	}

	request.Body = io.NopCloser(bytes.NewReader(body))

	statusWriter := &cmaResponseStatusWriter{ResponseWriter: responseWriter}
	r.next.ServeHTTP(statusWriter, request)

	// A rate-limited attempt never reaches the CMA handler and is retried by
	// the client. Lifecycle assertions count handled requests, not transport
	// attempts rejected by the outer test-server limiter.
	if statusWriter.statusCode != http.StatusTooManyRequests {
		r.mu.Lock()
		r.requests = append(r.requests, recordedCMARequest{method: request.Method, path: request.URL.Path, version: version, body: body})
		r.mu.Unlock()
	}
}

func (r *cmaRequestRecorder) allRequests() []recordedCMARequest {
	r.mu.Lock()
	defer r.mu.Unlock()

	return slices.Clone(r.requests)
}

func (r *cmaRequestRecorder) matchingRequests(method, pathSuffix string) []recordedCMARequest {
	return slices.DeleteFunc(r.allRequests(), func(request recordedCMARequest) bool {
		return request.method != method || !strings.HasSuffix(request.path, pathSuffix)
	})
}

func (r *cmaRequestRecorder) mutations() []recordedCMARequest {
	return slices.DeleteFunc(r.allRequests(), func(request recordedCMARequest) bool {
		return request.method == http.MethodGet
	})
}

func (r *cmaRequestRecorder) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.requests = nil
}

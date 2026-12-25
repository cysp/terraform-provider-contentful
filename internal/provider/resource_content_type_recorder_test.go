package provider_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

type contentTypeOperation uint8

const (
	contentTypeOperationGet contentTypeOperation = iota
	contentTypeOperationPut
	contentTypeOperationActivate
)

type contentTypeEvent struct {
	Operation      contentTypeOperation
	Method         string
	Path           string
	Version        int64
	VersionPresent bool
}

type contentTypeRawRequest struct {
	contentTypeEvent

	VersionValues []string
	Body          []byte
	ContentLength int64
}

func (h *contentTypeActivationTestHandler) recordError(err error) {
	if err == nil {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if h.err == nil {
		h.err = err
	}
}

func (h *contentTypeActivationTestHandler) handlerError() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.err
}

func (h *contentTypeActivationTestHandler) recordEvent(operation contentTypeOperation, w http.ResponseWriter, request *http.Request) bool {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		h.recordError(fmt.Errorf("read content type event body: %w", err))
		w.WriteHeader(http.StatusBadRequest)

		return false
	}

	request.Body = io.NopCloser(bytes.NewReader(body))

	version := int64(0)

	versionValues := append([]string(nil), request.Header.Values("X-Contentful-Version")...)
	versionPresent := len(versionValues) > 0

	if operation != contentTypeOperationGet {
		version = -1

		if versionPresent {
			parsedVersion, err := strconv.ParseInt(request.Header.Get("X-Contentful-Version"), 10, 64)
			if err == nil {
				version = parsedVersion
			}
		}
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	event := contentTypeEvent{
		Operation: operation, Method: request.Method, Path: request.URL.Path, Version: version, VersionPresent: versionPresent,
	}
	h.rawRequests = append(h.rawRequests, contentTypeRawRequest{
		contentTypeEvent: event,
		VersionValues:    versionValues,
		Body:             append([]byte(nil), body...),
		ContentLength:    request.ContentLength,
	})

	return true
}

func (h *contentTypeActivationTestHandler) activationVersionHistory() []int64 {
	events := h.eventHistory()
	versions := make([]int64, 0, len(events))

	for _, event := range events {
		if event.Operation == contentTypeOperationActivate {
			versions = append(versions, event.Version)
		}
	}

	return versions
}

func (h *contentTypeActivationTestHandler) resetRequestHistory() {
	h.mu.Lock()
	h.rawRequests = nil
	h.mu.Unlock()
	h.activationFailureReturned.Store(false)
}

func (h *contentTypeActivationTestHandler) lastPutBody() []byte {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, request := range slices.Backward(h.rawRequests) {
		if request.Operation == contentTypeOperationPut {
			return slices.Clone(request.Body)
		}
	}

	return nil
}

func (h *contentTypeActivationTestHandler) eventHistory() []contentTypeEvent {
	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.rawRequests) == 0 {
		return nil
	}

	events := make([]contentTypeEvent, len(h.rawRequests))
	for i, request := range h.rawRequests {
		events[i] = request.contentTypeEvent
	}

	return events
}

func (h *contentTypeActivationTestHandler) rawRequestHistory() []contentTypeRawRequest {
	h.mu.Lock()
	defer h.mu.Unlock()

	requests := slices.Clone(h.rawRequests)
	for i := range requests {
		requests[i].VersionValues = slices.Clone(requests[i].VersionValues)
		requests[i].Body = slices.Clone(requests[i].Body)
	}

	return requests
}

func TestContentTypeRawRequestHistoryIsDetached(t *testing.T) {
	t.Parallel()

	handler := new(contentTypeActivationTestHandler)
	handler.rawRequests = []contentTypeRawRequest{{VersionValues: []string{"3"}, Body: []byte("original")}}

	first := handler.rawRequestHistory()
	require.Len(t, first, 1)
	first[0].VersionValues[0] = "4"
	first[0].Body[0] = 'X'

	second := handler.rawRequestHistory()
	require.Len(t, second, 1)
	require.Equal(t, []string{"3"}, second[0].VersionValues)
	require.Equal(t, []byte("original"), second[0].Body)
}

func (h *contentTypeActivationTestHandler) eventCount(operation contentTypeOperation) int {
	count := 0

	for _, event := range h.eventHistory() {
		if event.Operation == operation {
			count++
		}
	}

	return count
}

func (h *contentTypeActivationTestHandler) lastVersion(operation contentTypeOperation) int64 {
	events := h.eventHistory()

	for _, event := range slices.Backward(events) {
		if event.Operation == operation {
			return event.Version
		}
	}

	return -1
}

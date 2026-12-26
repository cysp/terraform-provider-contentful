package provider_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreviewEnvironmentDeletionWaitsForNotFound(t *testing.T) {
	t.Parallel()

	var reads atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/spaces/space/preview_environments/preview", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")

		body := testJSON(map[string]any{
			"sys": map[string]any{
				"type":    "PreviewEnvironment",
				"id":      "preview",
				"version": 0,
				"space":   map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": "space"}},
			},
			"name":           "Preview",
			"description":    "",
			"configurations": []any{},
		})

		if reads.Add(1) >= 3 {
			w.WriteHeader(http.StatusNotFound)

			body = testJSON(map[string]any{
				"sys":     map[string]any{"type": "Error", "id": "NotFound"},
				"message": "Preview environment not found",
			})
		}

		_, err := io.WriteString(w, body)
		if err != nil {
			t.Errorf("write preview response: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	client, err := cm.NewClient(server.URL, cm.NewAccessTokenSecuritySource("test-token"), cm.WithClient(server.Client()))
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	require.NoError(t, waitForPreviewEnvironmentDeletion(ctx, client, "space", "preview"))
	assert.Equal(t, int32(3), reads.Load())
}

type previewCleanupTransport func(*http.Request) *http.Response

func (f previewCleanupTransport) Do(req *http.Request) (*http.Response, error) {
	return f(req), nil
}

func TestPreviewEnvironmentCleanupContinuesAfterTimeout(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		const prefix = "/spaces/0p38pssr0fi3/preview_environments/"

		var deletes, confirmed []string

		transport := previewCleanupTransport(func(req *http.Request) *http.Response {
			response := httptest.NewRecorder()

			if req.Method == http.MethodDelete {
				deletes = append(deletes, req.URL.Path)
				if req.URL.Path == prefix+"first" {
					response.WriteHeader(http.StatusNoContent)

					return response.Result()
				}
			} else {
				require.Equal(t, http.MethodGet, req.Method)

				if req.URL.Path == prefix+"second" {
					confirmed = append(confirmed, req.URL.Path)
				}
			}

			response.Header().Set("Content-Type", "application/json")

			status, code := http.StatusTooManyRequests, "RateLimitExceeded"
			if req.URL.Path == prefix+"second" {
				status, code = http.StatusNotFound, "NotFound"
			}

			response.WriteHeader(status)
			_, err := response.WriteString(testJSON(map[string]any{
				"sys":     map[string]string{"type": "Error", "id": code},
				"message": "remote error sentinel",
			}))
			require.NoError(t, err)

			return response.Result()
		})
		client, err := cm.NewClient("https://preview.invalid", cm.NewAccessTokenSecuritySource("test-token"), cm.WithClient(transport))
		require.NoError(t, err)

		err = cleanupPreviewEnvironments(t.Context(), client, []string{"first", "first", "second"})
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.ErrorContains(t, err, "first")
		require.ErrorContains(t, err, "HTTP 429")
		assert.NotContains(t, err.Error(), "remote error sentinel")
		assert.NotContains(t, err.Error(), "second")
		assert.Equal(t, []string{prefix + "first", prefix + "second"}, deletes)
		assert.Equal(t, []string{prefix + "second"}, confirmed)
	})
}

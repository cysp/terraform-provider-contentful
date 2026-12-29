package provider_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type previewCleanupTransport func(*http.Request) *http.Response

func (f previewCleanupTransport) Do(req *http.Request) (*http.Response, error) {
	return f(req), nil
}

func TestPreviewEnvironmentCleanupContinuesAfterTimeout(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		const prefix = "/spaces/0p38pssr0fi3/preview_environments/"

		var deletes []string

		reads := map[string]int{}

		transport := previewCleanupTransport(func(req *http.Request) *http.Response {
			response := httptest.NewRecorder()
			response.Header().Set("Content-Type", "application/json")

			if req.Method == http.MethodDelete {
				deletes = append(deletes, req.URL.Path)
				if req.URL.Path != prefix+"second" {
					response.WriteHeader(http.StatusNoContent)

					return response.Result()
				}
			} else {
				require.Equal(t, http.MethodGet, req.Method)

				if req.URL.Path != prefix+"first" {
					reads[req.URL.Path]++
				}
			}

			status, code := http.StatusNotFound, "NotFound"
			if req.URL.Path == prefix+"first" {
				status, code = http.StatusTooManyRequests, "RateLimitExceeded"
			}

			// The third platform is still visible on the first read after DELETE.
			if req.URL.Path == prefix+"third" && reads[req.URL.Path] == 1 {
				_, err := response.WriteString(testJSON(map[string]any{
					"sys": map[string]any{
						"type": "PreviewEnvironment", "id": "third", "version": 1,
						"space": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": "0p38pssr0fi3"}},
					},
					"name": "Preview", "description": "", "configurations": []any{},
				}))
				require.NoError(t, err)

				return response.Result()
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

		err = cleanupPreviewEnvironments(t.Context(), client, []string{"first", "first", "second", "third"})
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.ErrorContains(t, err, "first")
		require.ErrorContains(t, err, "HTTP 429")
		assert.NotContains(t, err.Error(), "remote error sentinel")
		assert.NotContains(t, err.Error(), "second")
		assert.NotContains(t, err.Error(), "third")
		assert.Equal(t, []string{prefix + "first", prefix + "second", prefix + "third"}, deletes)
		assert.Equal(t, map[string]int{prefix + "second": 1, prefix + "third": 2}, reads)
	})
}

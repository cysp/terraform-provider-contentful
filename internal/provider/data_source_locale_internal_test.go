package provider

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLocaleDataSourceFallbackValues(t *testing.T) {
	t.Parallel()

	body := discoveryFixture(t, "locale")
	for _, testcase := range []struct {
		name     string
		change   func(map[string]any)
		expected string
	}{
		{"absent", func(document map[string]any) { delete(document, "fallbackCode") }, testJSON(nil)},
		{"null", func(document map[string]any) { document["fallbackCode"] = nil }, testJSON(nil)},
		{"empty", func(document map[string]any) { document["fallbackCode"] = "" }, testJSON("")},
		{"code", func(document map[string]any) { document["fallbackCode"] = "fr-FR" }, testJSON("fr-FR")},
	} {
		t.Run(testcase.name, func(t *testing.T) {
			t.Parallel()
			response := discoveryReadTest(t.Context(), t, NewLocaleDataSource, map[string]any{"space_id": "space", "environment_id": "master", "locale_id": "item-b"}, roundTripFunc(func(request *http.Request) (*http.Response, error) {
				return discoveryHTTPResponse(request, 200, mutateTestJSON(body, testcase.change)), nil
			}))
			require.False(t, response.Diagnostics.HasError(), response.Diagnostics)
			discoveryStateAttribute(t, response, "fallback_code", testcase.expected)
		})
	}
}

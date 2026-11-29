package fieldvalidation_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/cysp/terraform-provider-contentful/schemas/fieldvalidation"
	"github.com/stretchr/testify/require"
)

func TestStructuralFixtures(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("testdata/structural.json")
	require.NoError(t, err)

	var cases []struct {
		Description string `json:"description"`
		Data        any    `json:"data"`
		Valid       bool   `json:"valid"`
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&cases))

	for _, fixture := range cases {
		t.Run(fixture.Description, func(t *testing.T) {
			t.Parallel()

			problems, err := fieldvalidation.Validate(fixture.Data)
			require.NoError(t, err)
			require.Equal(t, fixture.Valid, len(problems) == 0, "%+v", problems)
		})
	}
}

func TestStructuralProblemPaths(t *testing.T) {
	t.Parallel()

	value := map[string]any{"nodes": map[string]any{
		"entry-hyperlink": []any{map[string]any{"size": map[string]any{"min": "banana", "a/b~c": nil}}},
	}}
	problems, err := fieldvalidation.Validate(value)
	require.NoError(t, err)
	require.Equal(t, []fieldvalidation.Problem{
		{Path: []string{"nodes", "entry-hyperlink", "0", "size", "a/b~c"}, Detail: "is an unsupported member of this validation schema."},
		{Path: []string{"nodes", "entry-hyperlink", "0", "size", "min"}, Detail: "requires number or null, got string."},
	}, problems)
}

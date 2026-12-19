package provider_test

import (
	"encoding/json"
	"testing"
	"unicode/utf8"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/unicode/norm"
)

func TestNormalizeJSON(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    string
		expected string
	}{
		"keys and values escape HTML and control characters": {
			input:    `{"a<b&c>d\"\\\n":"e<f&g>h\"\\\t"}`,
			expected: `{"a\u003cb\u0026c\u003ed\"\\\n":"e\u003cf\u0026g\u003eh\"\\\t"}`,
		},
		"nested objects and arrays": {
			input:    `{"z":[{"z":"<last>","a&b":"first&"},"<second>"],"a":{"<key>":">value"}}`,
			expected: `{"a":{"\u003ckey\u003e":"\u003evalue"},"z":[{"a\u0026b":"first\u0026","z":"\u003clast\u003e"},"\u003csecond\u003e"]}`,
		},
		"duplicate object keys retain last value": {
			input:    `{"key":"first","key":"last"}`,
			expected: `{"key":"last"}`,
		},
		"invalid UTF-8 string uses replacement character": {
			input:    "\"\xff\"",
			expected: `"�"`,
		},
		"invalid UTF-8 key collision retains last value": {
			input:    "{\"\xff\":\"invalid\",\"�\":\"replacement\"}",
			expected: `{"�":"replacement"}`,
		},
		"unpaired surrogate uses replacement character": {
			input:    `{"value":"\ud800"}`,
			expected: `{"value":"�"}`,
		},
		"unpaired surrogate key collision retains last value": {
			input:    `{"\ud800":"surrogate","�":"replacement"}`,
			expected: `{"�":"replacement"}`,
		},
		"paired surrogate": {
			input:    `"\ud83d\ude00"`,
			expected: `"😀"`,
		},
		"distinct Unicode keys and decomposed text": {
			input:    `{"é":9007199254740993,"e\u0301":["e\u0301🌸",-0]}`,
			expected: `{"e\u0301":["e\u0301\ud83c\udf38",-0],"\u00e9":9007199254740993}`,
		},
		"invalid JSON with decomposed text": {
			input:    "\"e\u0301\" {",
			expected: "\"e\u0301\" {",
		},
		"line and paragraph separators": {
			input:    "\"\u2028\u2029\"",
			expected: `"\u2028\u2029"`,
		},
	}

	for name, testCase := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual := NormalizeJSON([]byte(testCase.input))

			require.Equal(t, testCase.expected, actual)
			require.Equal(t, jsontypes.NewNormalizedValue(testCase.expected), NewNormalizedJSONValue([]byte(testCase.input)))
		})
	}
}

// Exercise the JSON boundary directly, including inputs that could never
// survive decoding as a complete CMA response.
func FuzzNormalizeJSON(f *testing.F) {
	for _, input := range []string{
		`{"key":"value"}`, `{  "key"  :  "value"  }`, `{"b":"2","a":"1"}`, `{"outer":{"inner":"value"}}`,
		`[1,2,3]`, `[ ]`, `{ }`, ` "value" `, ` true `, ` null `,
		`{"value":9007199254740993}`, `{"value":0.12345678901234567890123456789}`,
		`{"value":1.234567890123456789e+100}`, `{"value":-0}`,
		`{invalid}`, `{"value":1} {"value":2}`, `true {`, `{"a":{"b":invalid}}`,
		`{"a":[true,invalid]}`, `{"a":[{"b":true}`, "", " \n\t ",
		`{"e\u0301":"🌸","é":"\ud800\ud800\udc00"}`, "{\"\xff\":1,\"�\":2}",
	} {
		f.Add(input)
	}

	f.Fuzz(func(t *testing.T, input string) {
		raw := []byte(input)
		actual := NormalizeJSON(raw)
		require.Equal(t, jsontypes.NewNormalizedValue(actual), NewNormalizedJSONValue(raw))

		if !json.Valid(raw) {
			require.Equal(t, input, actual)

			return
		}

		// Compare decoded values with exact numeric tokens even when the
		// original spelling would be changed by Terraform's NFC conversion.
		want := canonicalModelJSON(t, raw)
		if norm.NFC.IsNormal(want) {
			require.Equal(t, string(want), actual)
		} else {
			require.Equal(t, len(actual), utf8.RuneCountInString(actual))
			require.Equal(t, want, canonicalModelJSON(t, []byte(actual)))
		}

		require.Equal(t, actual, NormalizeJSON([]byte(actual)))
	})
}

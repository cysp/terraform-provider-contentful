package provider

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"golang.org/x/text/unicode/norm"
)

var errTrailingJSON = errors.New("unexpected data after JSON value")

func parseNormalizedJSONValue(rawJSON []byte) (jsontypes.Normalized, error) {
	var v any

	decoder := json.NewDecoder(bytes.NewReader(rawJSON))
	decoder.UseNumber()

	err := decoder.Decode(&v)
	if err != nil {
		return jsontypes.NewNormalizedNull(), fmt.Errorf("decode JSON: %w", err)
	}

	err = decoder.Decode(new(any))
	if !errors.Is(err, io.EOF) {
		return jsontypes.NewNormalizedNull(), errTrailingJSON
	}

	normalized, err := json.Marshal(v)
	if err != nil {
		return jsontypes.NewNormalizedNull(), fmt.Errorf("encode JSON: %w", err)
	}

	return jsontypes.NewNormalizedValue(escapeNonNFCJSON(string(normalized))), nil
}

// Terraform normalizes strings to NFC. Keep literal non-NFC content inside
// JSON lossless by representing its non-ASCII runes with JSON escapes.
func escapeNonNFCJSON(text string) string {
	if norm.NFC.IsNormalString(text) {
		return text
	}

	var out strings.Builder

	for _, r := range text {
		if r < utf8.RuneSelf {
			out.WriteRune(r)

			continue
		}

		for _, unit := range utf16.AppendRune(nil, r) {
			fmt.Fprintf(&out, "\\u%04x", unit)
		}
	}

	return out.String()
}

func NormalizeJSON(rawJSON []byte) string {
	value, err := parseNormalizedJSONValue(rawJSON)
	if err != nil {
		return string(rawJSON)
	}

	return value.ValueString()
}

func NewNormalizedJSONValue(rawJSON []byte) jsontypes.Normalized {
	return jsontypes.NewNormalizedValue(NormalizeJSON(rawJSON))
}

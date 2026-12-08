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

	return jsontypes.NewNormalizedValue(string(normalized)), nil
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

// Terraform normalizes strings to NFC. Escape non-ASCII runes when necessary
// to preserve the original JSON keys and string values through Terraform.
func parseTerraformJSONValue(rawJSON []byte) (jsontypes.Normalized, error) {
	value, err := parseNormalizedJSONValue(rawJSON)
	if err != nil || norm.NFC.IsNormalString(value.ValueString()) {
		return value, err
	}

	var out strings.Builder

	for _, r := range value.ValueString() {
		if r < utf8.RuneSelf {
			out.WriteRune(r)

			continue
		}

		for _, unit := range utf16.AppendRune(nil, r) {
			fmt.Fprintf(&out, "\\u%04x", unit)
		}
	}

	return jsontypes.NewNormalizedValue(out.String()), nil
}

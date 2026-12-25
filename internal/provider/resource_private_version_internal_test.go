package provider

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrivateVersionDecoding(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		value                               []byte
		want                                int
		found, requiredError, optionalError bool
	}{
		"positive":  {value: []byte("3"), want: 3, found: true},
		"zero":      {value: []byte("0"), found: true},
		"negative":  {value: []byte("-1"), want: -1, found: true},
		"null":      {value: []byte("null"), found: true},
		"missing":   {requiredError: true},
		"malformed": {value: []byte(testJSON("invalid")), found: true, requiredError: true, optionalError: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			private := &testPrivateData{data: map[string][]byte{"version": test.value}}
			required, diags := requiredPrivateVersion(t.Context(), private)
			assert.Equal(t, test.want, required)
			assert.Equal(t, test.requiredError, diags.HasError())

			optional, found, diags := optionalPrivateVersion(t.Context(), private)
			assert.Equal(t, test.want, optional)
			assert.Equal(t, test.found, found)
			assert.Equal(t, test.optionalError, diags.HasError())
		})
	}
}

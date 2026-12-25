package provider_test

import (
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContentTypeFieldValuesToTerraformValueRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	items := DiagsNoErrorsMust(NewTypedObjectFromAttributes[ContentTypeFieldItemsValue](ctx, map[string]attr.Value{
		"type":        types.StringValue("Link"),
		"link_type":   types.StringValue("Entry"),
		"validations": NewTypedList([]jsontypes.Normalized{}),
	}))
	field := DiagsNoErrorsMust(NewTypedObjectFromAttributes[ContentTypeFieldValue](ctx, map[string]attr.Value{
		"type":              types.StringValue("Link"),
		"link_type":         types.StringValue("Entry"),
		"validations":       NewTypedList([]jsontypes.Normalized{}),
		"id":                types.StringValue("id"),
		"name":              types.StringValue("name"),
		"items":             items,
		"default_value":     jsontypes.NewNormalizedNull(),
		"localized":         types.BoolValue(true),
		"disabled":          types.BoolValue(false),
		"omitted":           types.BoolValue(false),
		"required":          types.BoolValue(true),
		"allowed_resources": NewTypedListNull[TypedObject[ContentTypeFieldAllowedResourceItemValue]](),
	}))

	testcases := map[string]struct {
		input attr.Value
		known bool
		null  bool
	}{
		"field unknown": {input: NewTypedObjectUnknown[ContentTypeFieldValue](), known: false, null: false},
		"field null":    {input: NewTypedObjectNull[ContentTypeFieldValue](), known: true, null: true},
		"field known":   {input: field, known: true, null: false},
		"items unknown": {input: NewTypedObjectUnknown[ContentTypeFieldItemsValue](), known: false, null: false},
		"items null":    {input: NewTypedObjectNull[ContentTypeFieldItemsValue](), known: true, null: true},
		"items known":   {input: items, known: true, null: false},
	}

	for name, testcase := range testcases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual, err := testcase.input.ToTerraformValue(ctx)
			require.NoError(t, err)

			assert.Equal(t, testcase.known, actual.IsKnown())
			assert.Equal(t, testcase.null, actual.IsNull())

			roundtrip, err := testcase.input.Type(ctx).ValueFromTerraform(ctx, actual)
			require.NoError(t, err)

			assert.True(t, testcase.input.Equal(roundtrip))
		})
	}
}

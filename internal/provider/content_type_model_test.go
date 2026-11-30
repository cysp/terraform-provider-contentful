package provider_test

import (
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContentTypeFieldValueToTerraformValueRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	testcases := map[string]struct {
		input TypedObject[ContentTypeFieldValue]
		check func(t *testing.T, v tftypes.Value)
	}{
		"unknown": {
			input: NewTypedObjectUnknown[ContentTypeFieldValue](),
			check: func(t *testing.T, v tftypes.Value) {
				t.Helper()

				assert.False(t, v.IsKnown())
				assert.False(t, v.IsNull())
			},
		},
		"null": {
			input: NewTypedObjectNull[ContentTypeFieldValue](),
			check: func(t *testing.T, v tftypes.Value) {
				t.Helper()

				assert.True(t, v.IsKnown())
				assert.True(t, v.IsNull())
			},
		},
		"known": {
			input: DiagsNoErrorsMust(NewTypedObjectFromAttributes[ContentTypeFieldValue](ctx, map[string]attr.Value{
				"type":        types.StringValue("Link"),
				"link_type":   types.StringValue("Entry"),
				"validations": NewTypedList([]ContentTypeValidation{}),
				"id":          types.StringValue("id"),
				"name":        types.StringValue("name"),
				"items": DiagsNoErrorsMust(NewTypedObjectFromAttributes[ContentTypeFieldItemsValue](ctx, map[string]attr.Value{
					"type":        types.StringValue("Link"),
					"link_type":   types.StringValue("Entry"),
					"validations": NewTypedList([]ContentTypeValidation{}),
				})),
				"default_value":     jsontypes.NewNormalizedNull(),
				"localized":         types.BoolValue(true),
				"disabled":          types.BoolValue(false),
				"omitted":           types.BoolValue(false),
				"required":          types.BoolValue(true),
				"allowed_resources": NewTypedListNull[TypedObject[ContentTypeFieldAllowedResourceItemValue]](),
			})),
			check: func(t *testing.T, v tftypes.Value) {
				t.Helper()

				assert.True(t, v.IsKnown())
				assert.False(t, v.IsNull())
			},
		},
	}

	for name, testcase := range testcases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual, err := testcase.input.ToTerraformValue(ctx)
			require.NoError(t, err)

			testcase.check(t, actual)

			roundtrip, err := testcase.input.Type(ctx).ValueFromTerraform(ctx, actual)
			require.NoError(t, err)

			assert.True(t, testcase.input.Equal(roundtrip))
		})
	}
}

func TestContentTypeFieldItemsValueToTerraformValueRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	testcases := map[string]struct {
		input TypedObject[ContentTypeFieldItemsValue]
		check func(t *testing.T, v tftypes.Value)
	}{
		"unknown": {
			input: NewTypedObjectUnknown[ContentTypeFieldItemsValue](),
			check: func(t *testing.T, v tftypes.Value) {
				t.Helper()

				assert.False(t, v.IsKnown())
				assert.False(t, v.IsNull())
			},
		},
		"null": {
			input: NewTypedObjectNull[ContentTypeFieldItemsValue](),
			check: func(t *testing.T, v tftypes.Value) {
				t.Helper()

				assert.True(t, v.IsKnown())
				assert.True(t, v.IsNull())
			},
		},
		"known": {
			input: DiagsNoErrorsMust(NewTypedObjectFromAttributes[ContentTypeFieldItemsValue](ctx, map[string]attr.Value{
				"type":        types.StringValue("Link"),
				"link_type":   types.StringValue("Entry"),
				"validations": NewTypedList([]ContentTypeValidation{}),
			})),
			check: func(t *testing.T, v tftypes.Value) {
				t.Helper()

				assert.True(t, v.IsKnown())
				assert.False(t, v.IsNull())
			},
		},
	}

	for name, testcase := range testcases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual, err := testcase.input.ToTerraformValue(ctx)
			require.NoError(t, err)

			testcase.check(t, actual)

			roundtrip, err := testcase.input.Type(ctx).ValueFromTerraform(ctx, actual)
			require.NoError(t, err)

			assert.True(t, testcase.input.Equal(roundtrip))
		})
	}
}

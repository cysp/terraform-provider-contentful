package provider_test

import (
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTypedObjectFromAttributes(t *testing.T) {
	t.Parallel()

	type testTypedObjectNestedStruct struct {
		string types.String `tfsdk:"unexported_string"`
		String types.String `tfsdk:"string"`
	}

	type testTypedObjectStruct struct {
		string       types.String                             `tfsdk:"unexported_string"`
		String       types.String                             `tfsdk:"string"`
		nestedObject TypedObject[testTypedObjectNestedStruct] `tfsdk:"unexported_nested_object"`
		NestedObject TypedObject[testTypedObjectNestedStruct] `tfsdk:"nested_object"`
	}

	t.Run("missing attributes", func(t *testing.T) {
		t.Parallel()

		expected := diag.Diagnostics{}
		expected.AddAttributeError(path.Root("string"), "invalid data", "attribute missing: string")

		object, objectDiags := NewTypedObjectFromAttributes[testTypedObjectNestedStruct](t.Context(), map[string]attr.Value{})
		assert.Equal(t, expected, objectDiags)
		assert.Empty(t, object.Value().string)
		assert.True(t, object.Value().String.IsNull())
	})

	t.Run("non-attribute field", func(t *testing.T) {
		t.Parallel()

		type model struct {
			Name string `tfsdk:"name"`
		}

		_, diags := NewTypedObjectFromAttributes[model](t.Context(), map[string]attr.Value{"name": types.StringValue("test")})
		expected := diag.Diagnostics{}
		expected.AddAttributeError(path.Root("name"), "invalid data", "expected field of type attr.Value, got string")
		assert.Equal(t, expected, diags)
	})

	t.Run("excess attributes", func(t *testing.T) {
		t.Parallel()

		expected := diag.Diagnostics{}
		expected.AddAttributeError(path.Root("unexported_string"), "invalid data", "unknown attribute: unexported_string")

		object, objectDiags := NewTypedObjectFromAttributes[testTypedObjectNestedStruct](t.Context(), map[string]attr.Value{
			"unexported_string": types.StringValue("test"),
			"string":            types.StringValue("test"),
		})
		assert.Equal(t, expected, objectDiags)
		assert.Empty(t, object.Value().string)
		assert.Equal(t, "test", object.Value().String.ValueString())
	})

	t.Run("valid", func(t *testing.T) {
		t.Parallel()

		nestedObject, nestedObjectDiags := NewTypedObjectFromAttributes[testTypedObjectNestedStruct](t.Context(), map[string]attr.Value{
			"string": types.StringValue("nested test"),
		})
		require.False(t, nestedObjectDiags.HasError(), nestedObjectDiags)

		object, objectDiags := NewTypedObjectFromAttributes[testTypedObjectStruct](t.Context(), map[string]attr.Value{
			"string":        types.StringValue("test"),
			"nested_object": nestedObject,
		})

		require.False(t, objectDiags.HasError(), objectDiags)

		assert.Empty(t, object.Value().string)
		assert.Equal(t, "test", object.Value().String.ValueString())
		assert.True(t, object.Value().nestedObject.IsNull())

		assert.False(t, object.Value().NestedObject.IsNull())
		assert.False(t, object.Value().NestedObject.IsUnknown())
		assert.Equal(t, "nested test", object.Value().NestedObject.Value().String.ValueString())
	})
}

func TestNewTypedObjectFromAttributesRejectsUnassignableValues(t *testing.T) {
	t.Parallel()

	type (
		embeddedString = types.String
		targetString   struct{ embeddedString }
		otherString    struct{ embeddedString }
		model          struct {
			Name  targetString `tfsdk:"name"`
			Other types.String `tfsdk:"other"`
		}
	)

	for name, test := range map[string]struct {
		input  attr.Value
		detail string
	}{
		"convertible but not assignable": {
			input:  otherString{types.StringValue("unexpected")},
			detail: "expected object of type provider_test.targetString, got provider_test.otherString",
		},
		"nil pointer": {
			input:  (*targetString)(nil),
			detail: "attribute missing: name",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			other := types.StringValue("retained")
			object, diags := NewTypedObjectFromAttributes[model](t.Context(), map[string]attr.Value{
				"name":  test.input,
				"other": &other,
			})

			expected := diag.Diagnostics{}
			expected.AddAttributeError(path.Root("name"), "invalid data", test.detail)
			assert.Equal(t, expected, diags)
			assert.True(t, object.Value().Name.IsNull())
			assert.Equal(t, other, object.Value().Other)
		})
	}
}

func TestTypedObjectEqual(t *testing.T) {
	t.Parallel()

	type typedObjectEqualModel struct {
		Name    types.String `tfsdk:"name"`
		Enabled types.Bool   `tfsdk:"enabled"`
	}

	object := NewTypedObject(typedObjectEqualModel{
		Name:    types.StringValue("example"),
		Enabled: types.BoolValue(true),
	})

	testcases := map[string]struct {
		left     TypedObject[typedObjectEqualModel]
		right    attr.Value
		expected bool
	}{
		"equal known objects": {
			left: object,
			right: NewTypedObject(typedObjectEqualModel{
				Name:    types.StringValue("example"),
				Enabled: types.BoolValue(true),
			}),
			expected: true,
		},
		"different known objects": {
			left: object,
			right: NewTypedObject(typedObjectEqualModel{
				Name:    types.StringValue("different"),
				Enabled: types.BoolValue(true),
			}),
		},
		"null equals null": {
			left:     NewTypedObjectNull[typedObjectEqualModel](),
			right:    NewTypedObjectNull[typedObjectEqualModel](),
			expected: true,
		},
		"unknown equals unknown": {
			left:     NewTypedObjectUnknown[typedObjectEqualModel](),
			right:    NewTypedObjectUnknown[typedObjectEqualModel](),
			expected: true,
		},
		"null differs from known": {
			left:  NewTypedObjectNull[typedObjectEqualModel](),
			right: object,
		},
		"unknown differs from known": {
			left:  NewTypedObjectUnknown[typedObjectEqualModel](),
			right: object,
		},
		"different value type": {
			left:  object,
			right: types.StringValue("example"),
		},
	}

	for name, testcase := range testcases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, testcase.expected, testcase.left.Equal(testcase.right))

			otherObject, ok := testcase.right.(TypedObject[typedObjectEqualModel])
			if ok {
				assert.Equal(t, testcase.expected, otherObject.Equal(testcase.left))
			}
		})
	}
}

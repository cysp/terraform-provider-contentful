package provider_test

import (
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookFilterValueToObjectValue(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	values := []basetypes.ObjectValuable{
		NewTypedObject(WebhookFilterValue{}),
		NewTypedObject(WebhookFilterNotValue{}),
		NewTypedObject(WebhookFilterEqualsValue{}),
		NewTypedObject(WebhookFilterInValue{}),
		NewTypedObject(WebhookFilterRegexpValue{}),
	}

	for _, value := range values {
		t.Run(value.Type(ctx).String(), func(t *testing.T) {
			t.Parallel()

			objectValue, objectValueDiags := value.ToObjectValue(ctx)
			require.Empty(t, objectValueDiags)

			assert.False(t, objectValue.IsNull())
			assert.False(t, objectValue.IsUnknown())
		})
	}
}

func TestWebhookFilterValueToTerraformValueNull(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	values := []attr.Value{
		NewTypedObjectNull[WebhookFilterValue](),
		NewTypedObjectNull[WebhookFilterNotValue](),
		NewTypedObjectNull[WebhookFilterEqualsValue](),
		NewTypedObjectNull[WebhookFilterInValue](),
		NewTypedObjectNull[WebhookFilterRegexpValue](),
	}

	for _, value := range values {
		t.Run(value.Type(ctx).String(), func(t *testing.T) {
			t.Parallel()

			objectValue, err := value.ToTerraformValue(ctx)
			require.NoError(t, err)

			assert.True(t, objectValue.IsKnown())
			assert.True(t, objectValue.IsNull())
		})
	}
}

func TestWebhookFilterValueToTerraformValueUnknown(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	values := []attr.Value{
		NewTypedObjectUnknown[WebhookFilterValue](),
		NewTypedObjectUnknown[WebhookFilterNotValue](),
		NewTypedObjectUnknown[WebhookFilterEqualsValue](),
		NewTypedObjectUnknown[WebhookFilterInValue](),
		NewTypedObjectUnknown[WebhookFilterRegexpValue](),
	}

	for _, value := range values {
		t.Run(value.Type(ctx).String(), func(t *testing.T) {
			t.Parallel()

			objectValue, err := value.ToTerraformValue(ctx)
			require.NoError(t, err)

			assert.False(t, objectValue.IsKnown())
		})
	}
}

func checkWebhookFilterRoundTrip[T any](t *testing.T, attributes map[string]attr.Value, want TypedObject[T]) {
	t.Helper()

	ctx := t.Context()
	value, diags := NewTypedObjectFromAttributes[T](ctx, attributes)
	require.Empty(t, diags)
	assert.Equal(t, want, value)

	object, diags := value.ToObjectValue(ctx)
	require.Empty(t, diags)
	assert.Equal(t, attributes, object.Attributes())

	decoded, diags := value.CustomType(ctx).ValueFromObject(ctx, object)
	require.Empty(t, diags)
	assert.True(t, value.Equal(decoded))
}

func TestWebhookFilterObjectRoundTrip(t *testing.T) {
	t.Parallel()

	doc := types.StringValue("doc")
	equals := webhookEqualsValue(doc, types.StringValue("value"))
	inclusion := webhookInValue(doc, NewTypedList([]types.String{types.StringValue("value")}))
	regexp := webhookRegexpValue(doc, types.StringValue("pattern"))

	checkWebhookFilterRoundTrip(t, map[string]attr.Value{
		"doc": doc, "value": types.StringValue("value"),
	}, equals)
	checkWebhookFilterRoundTrip(t, map[string]attr.Value{
		"doc": doc, "values": NewTypedList([]types.String{types.StringValue("value")}),
	}, inclusion)
	checkWebhookFilterRoundTrip(t, map[string]attr.Value{
		"doc": doc, "pattern": types.StringValue("pattern"),
	}, regexp)

	for operator, test := range map[string]struct {
		operand attr.Value
		direct  WebhookFilterValue
		negated WebhookFilterNotValue
	}{
		"equals": {operand: equals, direct: WebhookFilterValue{Equals: equals}, negated: WebhookFilterNotValue{Equals: equals}},
		"in":     {operand: inclusion, direct: WebhookFilterValue{In: inclusion}, negated: WebhookFilterNotValue{In: inclusion}},
		"regexp": {operand: regexp, direct: WebhookFilterValue{Regexp: regexp}, negated: WebhookFilterNotValue{Regexp: regexp}},
	} {
		t.Run(operator, func(t *testing.T) {
			t.Parallel()

			attributes := nullWebhookFilterOperators()
			attributes[operator] = test.operand
			not := NewTypedObject(test.negated)
			checkWebhookFilterRoundTrip(t, attributes, not)

			attributes["not"] = NewTypedObjectNull[WebhookFilterNotValue]()
			checkWebhookFilterRoundTrip(t, attributes, NewTypedObject(test.direct))

			negated := nullWebhookFilterOperators()
			negated["not"] = not
			checkWebhookFilterRoundTrip(t, negated, NewTypedObject(WebhookFilterValue{Not: not}))
		})
	}
}

func nullWebhookFilterOperators() map[string]attr.Value {
	return map[string]attr.Value{
		"equals": NewTypedObjectNull[WebhookFilterEqualsValue](),
		"in":     NewTypedObjectNull[WebhookFilterInValue](),
		"regexp": NewTypedObjectNull[WebhookFilterRegexpValue](),
	}
}

func TestWebhookFilterValueKnownFromAttributesInvalid(t *testing.T) {
	t.Parallel()

	attributes := nullWebhookFilterOperators()
	attributes["not"] = NewTypedObjectNull[WebhookFilterNotValue]()
	checkInvalidWebhookAttributes[WebhookFilterValue](t, "filter", attributes)
	checkInvalidWebhookAttributes[WebhookFilterNotValue](t, "not", nullWebhookFilterOperators())
	checkInvalidWebhookAttributes[WebhookFilterEqualsValue](t, "equals", map[string]attr.Value{
		"doc": types.StringNull(), "value": types.StringNull(),
	})
	checkInvalidWebhookAttributes[WebhookFilterInValue](t, "in", map[string]attr.Value{
		"doc": types.StringNull(), "values": NewTypedListNull[types.String](),
	})
	checkInvalidWebhookAttributes[WebhookFilterRegexpValue](t, "regexp", map[string]attr.Value{
		"doc": types.StringNull(), "pattern": types.StringNull(),
	})
}

func checkInvalidWebhookAttributes[T any](t *testing.T, operator string, attributes map[string]attr.Value) {
	t.Helper()

	for name, testcase := range GenerateInvalidValueFromAttributesTestcases(t, attributes) {
		t.Run(operator+"/"+name, func(t *testing.T) {
			t.Parallel()

			_, diags := NewTypedObjectFromAttributes[T](t.Context(), testcase)
			assert.True(t, diags.HasError())
		})
	}
}

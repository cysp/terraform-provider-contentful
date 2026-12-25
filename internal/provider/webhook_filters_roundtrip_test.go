package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func TestWebhookFiltersRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	filters := webhookFiltersListForTesting()

	webhookDefinitionFilterArray, webhookDefinitionFilterArrayDiags := ToOptNilWebhookDefinitionFilterArray(ctx, path.Root("filters"), filters)
	assert.Empty(t, webhookDefinitionFilterArrayDiags)

	assert.Equal(t, expectedWebhookFilters(), webhookDefinitionFilterArray)

	filterValuesList, filterValuesListDiags := ReadWebhookFiltersListValueFromResponse(ctx, path.Root("filters"), webhookDefinitionFilterArray)
	assert.Empty(t, filterValuesListDiags)

	assert.True(t, filters.Equal(filterValuesList))
}

func webhookFiltersListForTesting() TypedList[TypedObject[WebhookFilterValue]] {
	doc := types.StringValue("sys.type")
	equals := webhookEqualsValue(doc, types.StringValue("abc"))
	inclusion := webhookInValue(doc, NewTypedList([]types.String{types.StringValue("abc"), types.StringValue("def")}))
	regexp := webhookRegexpValue(doc, types.StringValue("abc.*"))

	return NewTypedList([]TypedObject[WebhookFilterValue]{
		NewTypedObject(WebhookFilterValue{Equals: equals}),
		NewTypedObject(WebhookFilterValue{In: inclusion}),
		NewTypedObject(WebhookFilterValue{Regexp: regexp}),
		NewTypedObject(WebhookFilterValue{Not: NewTypedObject(WebhookFilterNotValue{Equals: equals})}),
		NewTypedObject(WebhookFilterValue{Not: NewTypedObject(WebhookFilterNotValue{In: inclusion})}),
		NewTypedObject(WebhookFilterValue{Not: NewTypedObject(WebhookFilterNotValue{Regexp: regexp})}),
	})
}

func expectedWebhookFilters() cm.OptNilWebhookDefinitionFilterArray {
	return cm.NewOptNilWebhookDefinitionFilterArray([]cm.WebhookDefinitionFilter{
		{
			Equals: cm.WebhookDefinitionFilterEquals{[]byte(testJSON(map[string]any{"doc": "sys.type"})), []byte(testJSON("abc"))},
		},
		{
			In: cm.WebhookDefinitionFilterIn{[]byte(testJSON(map[string]any{"doc": "sys.type"})), []byte(testJSON([]any{"abc", "def"}))},
		},
		{
			Regexp: cm.WebhookDefinitionFilterRegexp{[]byte(testJSON(map[string]any{"doc": "sys.type"})), []byte(testJSON(map[string]any{"pattern": "abc.*"}))},
		},
		{
			Not: cm.NewOptWebhookDefinitionFilterNot(cm.WebhookDefinitionFilterNot{
				Equals: cm.WebhookDefinitionFilterEquals{[]byte(testJSON(map[string]any{"doc": "sys.type"})), []byte(testJSON("abc"))},
			}),
		},
		{
			Not: cm.NewOptWebhookDefinitionFilterNot(cm.WebhookDefinitionFilterNot{
				In: cm.WebhookDefinitionFilterIn{[]byte(testJSON(map[string]any{"doc": "sys.type"})), []byte(testJSON([]any{"abc", "def"}))},
			}),
		},
		{
			Not: cm.NewOptWebhookDefinitionFilterNot(cm.WebhookDefinitionFilterNot{
				Regexp: cm.WebhookDefinitionFilterRegexp{[]byte(testJSON(map[string]any{"doc": "sys.type"})), []byte(testJSON(map[string]any{"pattern": "abc.*"}))},
			}),
		},
	})
}

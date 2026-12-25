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
	equals := webhookEqualsValue(types.StringValue("sys.type"), types.StringValue("Entry"))
	inclusion := webhookInValue(types.StringValue("sys.contentType.sys.id"), NewTypedList([]types.String{types.StringValue("article"), types.StringValue("author")}))
	regexp := webhookRegexpValue(types.StringValue("sys.id"), types.StringValue("^post-"))
	notEquals := webhookEqualsValue(types.StringValue("sys.environment.sys.id"), types.StringValue("sandbox"))
	notIn := webhookInValue(types.StringValue("sys.space.sys.id"), NewTypedList([]types.String{types.StringValue("archive"), types.StringValue("preview")}))
	notRegexp := webhookRegexpValue(types.StringValue("sys.createdBy.sys.id"), types.StringValue("^bot-"))

	return NewTypedList([]TypedObject[WebhookFilterValue]{
		NewTypedObject(WebhookFilterValue{Equals: equals}),
		NewTypedObject(WebhookFilterValue{In: inclusion}),
		NewTypedObject(WebhookFilterValue{Regexp: regexp}),
		NewTypedObject(WebhookFilterValue{Not: NewTypedObject(WebhookFilterNotValue{Equals: notEquals})}),
		NewTypedObject(WebhookFilterValue{Not: NewTypedObject(WebhookFilterNotValue{In: notIn})}),
		NewTypedObject(WebhookFilterValue{Not: NewTypedObject(WebhookFilterNotValue{Regexp: notRegexp})}),
	})
}

func expectedWebhookFilters() cm.OptNilWebhookDefinitionFilterArray {
	return cm.NewOptNilWebhookDefinitionFilterArray([]cm.WebhookDefinitionFilter{
		{
			Equals: cm.WebhookDefinitionFilterEquals{[]byte(testJSON(map[string]any{"doc": "sys.type"})), []byte(testJSON("Entry"))},
		},
		{
			In: cm.WebhookDefinitionFilterIn{[]byte(testJSON(map[string]any{"doc": "sys.contentType.sys.id"})), []byte(testJSON([]any{"article", "author"}))},
		},
		{
			Regexp: cm.WebhookDefinitionFilterRegexp{[]byte(testJSON(map[string]any{"doc": "sys.id"})), []byte(testJSON(map[string]any{"pattern": "^post-"}))},
		},
		{
			Not: cm.NewOptWebhookDefinitionFilterNot(cm.WebhookDefinitionFilterNot{
				Equals: cm.WebhookDefinitionFilterEquals{[]byte(testJSON(map[string]any{"doc": "sys.environment.sys.id"})), []byte(testJSON("sandbox"))},
			}),
		},
		{
			Not: cm.NewOptWebhookDefinitionFilterNot(cm.WebhookDefinitionFilterNot{
				In: cm.WebhookDefinitionFilterIn{[]byte(testJSON(map[string]any{"doc": "sys.space.sys.id"})), []byte(testJSON([]any{"archive", "preview"}))},
			}),
		},
		{
			Not: cm.NewOptWebhookDefinitionFilterNot(cm.WebhookDefinitionFilterNot{
				Regexp: cm.WebhookDefinitionFilterRegexp{[]byte(testJSON(map[string]any{"doc": "sys.createdBy.sys.id"})), []byte(testJSON(map[string]any{"pattern": "^bot-"}))},
			}),
		},
	})
}

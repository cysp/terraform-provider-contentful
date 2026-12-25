package provider

import (
	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func webhookResponseHeaders(headers cm.WebhookDefinitionHeaders, fallbackHeaders TypedMap[TypedObject[WebhookHeaderValue]]) (TypedMap[TypedObject[WebhookHeaderValue]], diag.Diagnostics) {
	if len(headers) == 0 && fallbackHeaders.IsNull() {
		return fallbackHeaders, nil
	}

	values := make(map[string]TypedObject[WebhookHeaderValue], len(headers))

	for _, header := range headers {
		secret := header.Secret.Or(false)
		value := types.StringNull()

		if returned, present := header.Value.Get(); present {
			value = types.StringValue(returned)
		} else if secret {
			fallback := fallbackHeaders.Elements()[header.Key].Value()
			if fallback.Secret.ValueBool() && !fallback.Value.IsUnknown() {
				value = fallback.Value
			}
		}

		values[header.Key] = NewTypedObject(WebhookHeaderValue{Secret: types.BoolValue(secret), Value: value})
	}

	var diags diag.Diagnostics
	if len(values) != len(headers) {
		diags.AddAttributeWarning(
			path.Root("headers"),
			"Duplicate webhook header in response",
			"Contentful returned the same header name more than once. The provider uses the last occurrence after protecting credentials. Check the headers in Contentful before applying again.",
		)
	}

	return NewTypedMap(values), diags
}

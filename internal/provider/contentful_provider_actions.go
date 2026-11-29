package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/action"
)

func (p *ContentfulProvider) Actions(_ context.Context) []func() action.Action {
	return []func() action.Action{
		NewContentTypeActivateAction, NewContentTypeDeactivateAction,
		NewEntryPublishAction, NewEntryUnpublishAction,
	}
}

type configuredAction struct {
	providerData ContentfulProviderData
}

func (a *configuredAction) Configure(_ context.Context, req action.ConfigureRequest, resp *action.ConfigureResponse) {
	resp.Diagnostics.Append(setProviderData(req.ProviderData, &a.providerData)...)
}

package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ list.ListResource              = (*localeResource)(nil)
	_ list.ListResourceWithConfigure = (*localeResource)(nil)
)

//nolint:ireturn
func NewLocaleListResource() list.ListResource {
	return &localeResource{}
}

func (r *localeResource) ListResourceConfigSchema(ctx context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = LocaleListResourceConfigSchema(ctx)
}

func (r *localeResource) List(ctx context.Context, req list.ListRequest, stream *list.ListResultsStream) {
	var config localeListResourceConfig

	configDiags := req.Config.Get(ctx, &config)
	if configDiags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(configDiags)

		return
	}

	spaceID, spaceIDDiags := requestRequiredString(config.SpaceID, path.Root("space_id"))
	environmentID, environmentIDDiags := requestRequiredString(config.EnvironmentID, path.Root("environment_id"))
	paramsDiags := diag.Diagnostics{}
	paramsDiags.Append(spaceIDDiags...)
	paramsDiags.Append(environmentIDDiags...)

	if paramsDiags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(paramsDiags)

		return
	}

	stream.Results = paginateContentfulCollectionItemsAsListResults(ctx, req,
		func(ctx context.Context, skip int64, limit int64) (contentfulCollection[cm.Locale], diag.Diagnostics) {
			const errorTitle = "Failed to list locales"

			pageParams := cm.GetLocalesParams{
				SpaceID:       spaceID,
				EnvironmentID: environmentID,
				Skip:          cm.NewOptInt64(skip),
				Limit:         cm.NewOptInt64(limit),
			}

			response, err := r.providerData.client.GetLocales(ctx, pageParams)

			tflog.Info(ctx, "locale.list", map[string]any{
				"params":   pageParams,
				"response": response,
				"err":      err,
			})

			if err != nil {
				return nil, diag.Diagnostics{diag.NewErrorDiagnostic(errorTitle, util.ErrorDetailFromContentfulManagementResponse(response, err))}
			}

			switch response := response.(type) {
			case *cm.LocaleCollection:
				return response, nil
			default:
				return nil, diag.Diagnostics{diag.NewErrorDiagnostic(errorTitle, contentfulListNonCollectionResponseDetail(response))}
			}
		},
		func(item cm.Locale) list.ListResult {
			return newListResultFromResponse(
				ctx,
				req,
				item.Name,
				LocaleIdentityModel{
					SpaceID:       types.StringValue(item.Sys.Space.Sys.ID),
					EnvironmentID: types.StringValue(item.Sys.Environment.Sys.ID),
					LocaleID:      types.StringValue(item.Sys.ID),
				},
				func() (LocaleModel, diag.Diagnostics) {
					return NewLocaleResourceModelFromResponse(item), nil
				},
			)
		},
	)
}

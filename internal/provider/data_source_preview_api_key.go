package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = (*previewAPIKeyDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*previewAPIKeyDataSource)(nil)
)

//nolint:ireturn
func NewPreviewAPIKeyDataSource() datasource.DataSource {
	return &previewAPIKeyDataSource{}
}

type previewAPIKeyDataSource struct {
	providerData ContentfulProviderData
}

func (d *previewAPIKeyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_preview_api_key"
}

func (d *previewAPIKeyDataSource) Schema(ctx context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = PreviewAPIKeyDataSourceSchema(ctx)
}

func (d *previewAPIKeyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	resp.Diagnostics.Append(setProviderData(req.ProviderData, &d.providerData)...)
}

func (d *previewAPIKeyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data PreviewAPIKeyModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	timeout, timeoutDiagnostics := data.Timeouts.Read(ctx, defaultResourceOperationTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	params := cm.GetPreviewAPIKeyParams{
		SpaceID:         data.SpaceID.ValueString(),
		PreviewAPIKeyID: data.PreviewAPIKeyID.ValueString(),
	}

	response, err := d.providerData.client.GetPreviewAPIKey(ctx, params)

	tflog.Info(ctx, "preview_api_key.read", map[string]any{
		"params": params,
		// "response": response, omitted to avoid logging sensitive values
		"err": err,
	})

	switch response := response.(type) {
	case *cm.PreviewApiKey:
		if response.Sys.ID != params.PreviewAPIKeyID || response.Sys.Space.Sys.ID != params.SpaceID {
			resp.Diagnostics.AddError("Unexpected response identity", "The returned Preview API Key does not match the requested key and Space.")

			return
		}

		responseModel := NewPreviewAPIKeyDataSourceModelFromResponse(*response)
		responseModel.Timeouts = data.Timeouts
		data = responseModel

	default:
		resp.Diagnostics.AddError("Failed to read preview API key", util.ErrorDetailFromContentfulManagementResponse(response, err))
	}

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

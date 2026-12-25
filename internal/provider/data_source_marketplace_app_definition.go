package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = (*marketplaceAppDefinitionDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*marketplaceAppDefinitionDataSource)(nil)
)

//nolint:ireturn
func NewMarketplaceAppDefinitionDataSource() datasource.DataSource {
	return &marketplaceAppDefinitionDataSource{}
}

type marketplaceAppDefinitionDataSource struct {
	providerData ContentfulProviderData
}

func (d *marketplaceAppDefinitionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_marketplace_app_definition"
}

func (d *marketplaceAppDefinitionDataSource) Schema(ctx context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = MarketplaceAppDefinitionDataSourceSchema(ctx)
}

func (d *marketplaceAppDefinitionDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	resp.Diagnostics.Append(setProviderData(req.ProviderData, &d.providerData)...)
}

func (d *marketplaceAppDefinitionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data AppDefinitionDataSourceModel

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

	appDefinitionID := data.AppDefinitionID.ValueString()
	params := cm.GetMarketplaceAppDefinitionsParams{
		SysIDIn: []string{appDefinitionID},
	}

	response, err := d.providerData.client.GetMarketplaceAppDefinitions(ctx, params)

	tflog.Info(ctx, "marketplace_app_definition.read", map[string]any{
		"params": params,
		"err":    err,
	})

	result, ok := response.(*cm.GetMarketplaceAppDefinitionsOK)
	if !ok {
		resp.Diagnostics.AddError("Failed to read app definition", util.ErrorDetailFromContentfulManagementResponse(response, err))

		return
	}

	if len(result.Items) == 0 {
		resp.Diagnostics.AddError("No app definitions found", "No app definitions were found for the given ID")

		return
	}

	var match *cm.AppDefinition

	for i := range result.Items {
		if result.Items[i].Sys.ID != appDefinitionID {
			continue
		}

		if match != nil {
			resp.Diagnostics.AddError("Unexpected response identity", "The Marketplace response contains multiple App Definitions with the requested ID.")

			return
		}

		match = &result.Items[i]
	}

	if match == nil {
		resp.Diagnostics.AddError("Unexpected response identity", "None of the returned Marketplace App Definitions has the requested ID.")

		return
	}

	model := NewAppDefinitionDataSourceModelFromResponse(*match)
	model.Timeouts = data.Timeouts

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

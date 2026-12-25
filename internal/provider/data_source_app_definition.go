package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = (*appDefinitionDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*appDefinitionDataSource)(nil)
)

//nolint:ireturn
func NewAppDefinitionDataSource() datasource.DataSource {
	return &appDefinitionDataSource{}
}

type appDefinitionDataSource struct {
	providerData ContentfulProviderData
}

func (d *appDefinitionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_app_definition"
}

func (d *appDefinitionDataSource) Schema(ctx context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = AppDefinitionDataSourceSchema(ctx)
}

func (d *appDefinitionDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	resp.Diagnostics.Append(setProviderData(req.ProviderData, &d.providerData)...)
}

func (d *appDefinitionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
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

	params := cm.GetAppDefinitionParams{
		OrganizationID:  data.OrganizationID.ValueString(),
		AppDefinitionID: data.AppDefinitionID.ValueString(),
	}

	response, err := d.providerData.client.GetAppDefinition(ctx, params)

	tflog.Info(ctx, "app_definition.read", map[string]any{
		"params": params,
		"err":    err,
	})

	result, ok := response.(*cm.AppDefinition)
	if !ok {
		resp.Diagnostics.AddError("Failed to read app definition", util.ErrorDetailFromContentfulManagementResponse(response, err))

		return
	}

	if result.Sys.ID != params.AppDefinitionID || result.Sys.Organization.Sys.ID != params.OrganizationID {
		resp.Diagnostics.AddError("Unexpected response identity", "The returned App Definition does not match the requested app and organization.")

		return
	}

	model := NewAppDefinitionDataSourceModelFromResponse(*result)
	model.Timeouts = data.Timeouts

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

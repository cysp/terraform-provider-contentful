package provider

import (
	"context"
	"net/http"
	"net/url"
	"os"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func Factory(version string, options ...Option) func() provider.Provider {
	return func() provider.Provider {
		return New(version, options...)
	}
}

type ContentfulProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and run locally, and "test" when running acceptance
	// testing.
	version string

	contentfulURLOverride string
	httpClient            *http.Client
	accessTokenOverride   string
}

func New(version string, options ...Option) *ContentfulProvider {
	provider := ContentfulProvider{
		version: version,
	}

	for _, option := range options {
		option(&provider)
	}

	return &provider
}

type ContentfulProviderModel struct {
	URL         types.String `tfsdk:"url"`
	AccessToken types.String `tfsdk:"access_token"`
}

var _ provider.Provider = (*ContentfulProvider)(nil)

type Option func(*ContentfulProvider)

func WithContentfulURL(url string) Option {
	return func(p *ContentfulProvider) {
		p.contentfulURLOverride = url
	}
}

func WithHTTPClient(httpClient *http.Client) Option {
	return func(p *ContentfulProvider) {
		p.httpClient = httpClient
	}
}

func WithAccessToken(accessToken string) Option {
	return func(p *ContentfulProvider) {
		p.accessTokenOverride = accessToken
	}
}

func resolveProviderString(override string, configured types.String, environmentVariable string) types.String {
	if override != "" {
		return types.StringValue(override)
	}

	if !configured.IsNull() {
		return configured
	}

	if environmentValue, found := os.LookupEnv(environmentVariable); found {
		return types.StringValue(environmentValue)
	}

	return types.StringNull()
}

func (p *ContentfulProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage content models, Entries, and settings in existing Contentful spaces. You can also manage organization resources such as teams and App Definitions, and credentials for your account.",
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				Description: "Content Management API base URL. Defaults to `CONTENTFUL_URL` when omitted or null. An empty resolved URL selects the public Contentful Management API at `https://api.contentful.com`. The provider keeps the base path and ignores query parameters in this URL. Use the final endpoint directly because the provider rejects redirects on writes.",
				Optional:    true,
			},
			"access_token": schema.StringAttribute{
				Description: "Content Management API access token. Defaults to `CONTENTFUL_MANAGEMENT_ACCESS_TOKEN` when omitted or null. A supplied token must be known and nonempty. If neither is set, the provider reports a missing token on the first request that requires one.",
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func (p *ContentfulProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data ContentfulProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	contentfulURLValue := resolveProviderString(p.contentfulURLOverride, data.URL, "CONTENTFUL_URL")
	accessTokenValue := resolveProviderString(
		p.accessTokenOverride,
		data.AccessToken,
		"CONTENTFUL_MANAGEMENT_ACCESS_TOKEN",
	)

	if contentfulURLValue.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("url"),
			"Unknown Contentful API URL",
			"The provider cannot create the Contentful client because the configured API URL is unknown. "+
				"Apply the source of the value first or use a known URL.",
		)
	}

	if accessTokenValue.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("access_token"),
			"Unknown Contentful management access token",
			"The provider cannot create the Contentful client because the configured management access token is unknown. "+
				"Apply the source of the value first or use a known access token.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	contentfulURL := contentfulURLValue.ValueString()

	if contentfulURL == "" {
		contentfulURL = cm.DefaultServerURL
	}

	resp.Diagnostics.Append(validateContentfulURL(contentfulURL)...)

	accessToken := accessTokenValue.ValueString()

	if !accessTokenValue.IsNull() && accessToken == "" {
		resp.Diagnostics.AddAttributeError(path.Root("access_token"), "Missing Contentful management access token", "Set the access_token provider attribute or the CONTENTFUL_MANAGEMENT_ACCESS_TOKEN environment variable.")
	}

	if resp.Diagnostics.HasError() {
		return
	}

	contentfulManagementClient, err := cm.NewClient(
		contentfulURL,
		cm.NewAccessTokenSecuritySource(accessToken),
		cm.WithClient(cm.NewTransportClient(newContentfulHTTPClient(p.httpClient), "terraform-provider-contentful/"+p.version)),
	)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create Contentful client", err.Error())

		return
	}

	providerData := ContentfulProviderData{
		client:                       contentfulManagementClient,
		editorInterfaceVersionOffset: &ContentfulContentTypeCounter{},
	}

	resp.ActionData = providerData
	resp.DataSourceData = providerData
	resp.EphemeralResourceData = providerData
	resp.ListResourceData = providerData
	resp.ResourceData = providerData
}

func validateContentfulURL(rawURL string) diag.Diagnostics {
	diags := diag.Diagnostics{}

	parsedURL, err := url.Parse(rawURL)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Hostname() == "" {
		diags.AddAttributeError(path.Root("url"), "Invalid Contentful API URL", "The url provider attribute must be an absolute HTTP or HTTPS URL, such as https://api.contentful.com. It can also be set with the CONTENTFUL_URL environment variable.")

		return diags
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		diags.AddAttributeError(path.Root("url"), "Invalid Contentful API URL", "The url provider attribute must use the http or https scheme.")
	}

	return diags
}

func (p *ContentfulProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "contentful"
	resp.Version = p.version
}

func (p *ContentfulProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewAppActionDataSource,
		NewAppActionsDataSource,
		NewAppDefinitionDataSource,
		NewContentTypeDataSource,
		NewContentTypesDataSource,
		NewEnvironmentAliasDataSource,
		NewEnvironmentAliasesDataSource,
		NewEnvironmentDataSource,
		NewEnvironmentStatusReadyDataSource,
		NewEnvironmentsDataSource,
		NewLocaleDataSource,
		NewLocalesDataSource,
		NewMarketplaceAppDefinitionDataSource,
		NewPreviewAPIKeyDataSource,
		NewRoleDataSource,
		NewRolesDataSource,
		NewSpaceDataSource,
		NewSpacesDataSource,
		NewTeamsDataSource,
	}
}

func (p *ContentfulProvider) EphemeralResources(_ context.Context) []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{
		NewAppAccessTokenEphemeralResource,
		NewAppJWTEphemeralResource,
	}
}

func (p *ContentfulProvider) ListResources(_ context.Context) []func() list.ListResource {
	return []func() list.ListResource{
		NewContentTypeListResource,
		NewEntryListResource,
		NewLocaleListResource,
	}
}

func (p *ContentfulProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAppActionResource,
		NewAppDefinitionResource,
		NewAppKeyResource,
		NewAppSigningSecretResource,
		NewAppEventSubscriptionResource,
		NewAppInstallationResource,
		NewContentTypeResource,
		NewDeliveryAPIKeyResource,
		NewEditorInterfaceResource,
		NewEnvironmentAliasResource,
		NewEnvironmentResource,
		NewEntryResource,
		NewExtensionResource,
		NewLocaleResource,
		NewPersonalAccessTokenResource,
		NewPreviewEnvironmentResource,
		NewLivePreviewVariablesResource,
		NewResourceProviderResource,
		NewResourceTypeResource,
		NewRoleResource,
		NewSpaceEnablementsResource,
		NewTagResource,
		NewTaxonomyConceptResource,
		NewTaxonomyConceptSchemeResource,
		NewTeamResource,
		NewTeamSpaceMembershipResource,
		NewWebhookResource,
		NewWebhookSigningSecretResource,
	}
}

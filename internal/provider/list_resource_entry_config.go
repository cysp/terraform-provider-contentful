package provider

import (
	"context"
	"slices"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type entryListResourceConfig struct {
	SpaceID       types.String            `tfsdk:"space_id"`
	EnvironmentID types.String            `tfsdk:"environment_id"`
	ContentType   types.String            `tfsdk:"content_type"`
	Order         TypedList[types.String] `tfsdk:"order"`
	Query         TypedMap[types.String]  `tfsdk:"query"`
}

type entryListResourceRequest struct {
	params cm.GetEntriesParams
	query  map[string]string
}

func (c entryListResourceConfig) request() (entryListResourceRequest, diag.Diagnostics) {
	spaceID, spaceIDDiags := requestRequiredString(c.SpaceID, path.Root("space_id"))
	environmentID, environmentIDDiags := requestRequiredString(c.EnvironmentID, path.Root("environment_id"))
	order, orderDiags := knownOptionalListResourceStringList(path.Root("order"), c.Order)
	query, queryDiags := knownOptionalListResourceStringMap(path.Root("query"), c.Query)

	diags := diag.Diagnostics{}
	diags.Append(spaceIDDiags...)
	diags.Append(environmentIDDiags...)

	if c.ContentType.IsUnknown() {
		diags.AddAttributeError(
			path.Root("content_type"),
			"Unexpected unknown list configuration value",
			"The string value must be known before Contentful resources can be listed.",
		)
	}

	diags.Append(orderDiags...)
	diags.Append(queryDiags...)

	if diags.HasError() {
		return entryListResourceRequest{}, diags
	}

	request := entryListResourceRequest{
		params: cm.GetEntriesParams{
			SpaceID:       spaceID,
			EnvironmentID: environmentID,
			Order:         slices.DeleteFunc(order, func(value string) bool { return value == "" }),
		},
		query: query,
	}

	if !c.ContentType.IsNull() && c.ContentType.ValueString() != "" {
		request.params.ContentType.SetTo(c.ContentType.ValueString())
	}

	return request, diags
}

func EntryListResourceConfigSchema(ctx context.Context) listschema.Schema {
	return listschema.Schema{
		Description: "Lists Contentful Entries in an existing space and environment.",
		Attributes: map[string]listschema.Attribute{
			"space_id": listschema.StringAttribute{
				Description: "ID of the space from which to list Entries.",
				Required:    true,
			},
			"environment_id": listschema.StringAttribute{
				Description: "ID of the environment from which to list Entries.",
				Required:    true,
			},
			"content_type": listschema.StringAttribute{
				Description: "Content Type ID to use when filtering Entries. Omitted or empty values add no Content Type filter. Specify a Content Type when filtering or ordering by its fields.",
				Optional:    true,
			},
			"order": listschema.ListAttribute{
				Description: "Contentful Entry collection order expressions, for example `sys.createdAt` or `-sys.updatedAt`. Prefix an attribute with `-` for descending order; expressions are applied in list order. Omitted or empty lists use Contentful's default ordering, and empty expressions are ignored.",
				ElementType: types.StringNull().Type(ctx),
				CustomType:  NewTypedListNull[types.String]().CustomType(ctx),
				Optional:    true,
			},
			"query": listschema.MapAttribute{
				Description: "Additional Contentful Entry collection query parameters, keyed by parameter name. `skip` and `limit` are ignored because pagination is controlled by the list operation. For example, `\"fields.slug\" = \"welcome\"` filters a field when `content_type` is set. Values are query-parameter strings, not JSON. Prefer the dedicated `content_type` and `order` attributes; if also present in this map, the map values override those attributes.",
				ElementType: types.StringNull().Type(ctx),
				CustomType:  NewTypedMapNull[types.String]().CustomType(ctx),
				Optional:    true,
			},
		},
	}
}

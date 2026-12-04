package provider

import (
	"context"
	"errors"

	"github.com/commitwisedev/terraform-provider-credvane/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ---- credvane_issuer (singular) ----

var (
	_ datasource.DataSource              = (*issuerDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*issuerDataSource)(nil)
)

// NewIssuerDataSource looks up one issuer by name — including the built-in, read-only GitHub/GitLab issuers.
func NewIssuerDataSource() datasource.DataSource {
	return &issuerDataSource{}
}

type issuerDataSource struct {
	client *client.Client
}

type issuerDataModel struct {
	Name    types.String `tfsdk:"name"`
	ID      types.String `tfsdk:"id"`
	Family  types.String `tfsdk:"family"`
	Address types.String `tfsdk:"address"`
	URL     types.String `tfsdk:"url"`
	BuiltIn types.Bool   `tfsdk:"built_in"`
}

func (d *issuerDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_issuer"
}

func (d *issuerDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Look up a configured or built-in OIDC issuer by name. Use it to reference a read-only " +
			"built-in issuer (e.g. `GitHub Actions`) from a `credvane_workload_trust` without hardcoding its URL.",
		Attributes: map[string]schema.Attribute{
			"name":     schema.StringAttribute{Required: true, MarkdownDescription: "The issuer's name."},
			"id":       schema.StringAttribute{Computed: true},
			"family":   schema.StringAttribute{Computed: true},
			"address":  schema.StringAttribute{Computed: true},
			"url":      schema.StringAttribute{Computed: true, MarkdownDescription: "The derived issuer URL."},
			"built_in": schema.BoolAttribute{Computed: true},
		},
	}
}

func (d *issuerDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req, &resp.Diagnostics)
}

func (d *issuerDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model issuerDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	issuer, err := d.client.GetIssuer(ctx, model.Name.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Issuer not found", "No issuer named "+model.Name.ValueString()+".")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading issuer", err.Error())
		return
	}
	model.ID = types.StringValue(issuer.ID)
	model.Family = types.StringValue(issuer.Family)
	model.Address = strVal(issuer.Address)
	model.URL = types.StringValue(issuer.URL)
	model.BuiltIn = types.BoolValue(issuer.BuiltIn)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// ---- credvane_issuers (plural, map by name) ----

var (
	_ datasource.DataSource              = (*issuersDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*issuersDataSource)(nil)
)

// NewIssuersDataSource lists all issuers as a map keyed by name, so you can reference e.g.
// data.credvane_issuers.all.issuers["GitHub Actions"].url.
func NewIssuersDataSource() datasource.DataSource {
	return &issuersDataSource{}
}

type issuersDataSource struct {
	client *client.Client
}

type issuersDataModel struct {
	Issuers map[string]issuerObject `tfsdk:"issuers"`
}

type issuerObject struct {
	ID      types.String `tfsdk:"id"`
	Family  types.String `tfsdk:"family"`
	Address types.String `tfsdk:"address"`
	URL     types.String `tfsdk:"url"`
	BuiltIn types.Bool   `tfsdk:"built_in"`
}

func (d *issuersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_issuers"
}

func (d *issuersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "All OIDC issuers (built-in and configured), as a map keyed by name.",
		Attributes: map[string]schema.Attribute{
			"issuers": schema.MapNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Issuers by name.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":       schema.StringAttribute{Computed: true},
						"family":   schema.StringAttribute{Computed: true},
						"address":  schema.StringAttribute{Computed: true},
						"url":      schema.StringAttribute{Computed: true},
						"built_in": schema.BoolAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *issuersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req, &resp.Diagnostics)
}

func (d *issuersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	issuers, err := d.client.ListIssuers(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Listing issuers", err.Error())
		return
	}
	model := issuersDataModel{Issuers: make(map[string]issuerObject, len(issuers))}
	for _, issuer := range issuers {
		model.Issuers[issuer.Name] = issuerObject{
			ID:      types.StringValue(issuer.ID),
			Family:  types.StringValue(issuer.Family),
			Address: strVal(issuer.Address),
			URL:     types.StringValue(issuer.URL),
			BuiltIn: types.BoolValue(issuer.BuiltIn),
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

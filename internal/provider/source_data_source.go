package provider

import (
	"context"
	"errors"

	"github.com/commitwisedev/terraform-provider-credvane/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dataSourceClient pulls the configured *client.Client off the provider data; shared by the data sources.
func dataSourceClient(req datasource.ConfigureRequest, diags *diag.Diagnostics) *client.Client {
	if req.ProviderData == nil {
		return nil
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		diags.AddError("Unexpected provider data", "Expected *client.Client.")
		return nil
	}
	return c
}

// ---- credvane_source (singular) ----

var (
	_ datasource.DataSource              = (*sourceDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*sourceDataSource)(nil)
)

// NewSourceDataSource looks up one source by id (built-in like `github`, or `apikey:<key>`).
func NewSourceDataSource() datasource.DataSource {
	return &sourceDataSource{}
}

type sourceDataSource struct {
	client *client.Client
}

type sourceDataModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Type     types.String `tfsdk:"type"`
	BaseURL  types.String `tfsdk:"base_url"`
	Settings types.Map    `tfsdk:"settings"`
}

func (d *sourceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_source"
}

func (d *sourceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Look up a source by id — a built-in such as `github`, or a named `apikey:<key>` source.",
		Attributes: map[string]schema.Attribute{
			"id":       schema.StringAttribute{Required: true, MarkdownDescription: "The source id."},
			"name":     schema.StringAttribute{Computed: true},
			"type":     schema.StringAttribute{Computed: true, MarkdownDescription: "`builtin` or `apikey`."},
			"base_url": schema.StringAttribute{Computed: true},
			"settings": schema.MapAttribute{Computed: true, ElementType: types.StringType},
		},
	}
}

func (d *sourceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req, &resp.Diagnostics)
}

func (d *sourceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model sourceDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	source, err := d.client.GetSource(ctx, model.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Source not found", "No source with id "+model.ID.ValueString()+".")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading source", err.Error())
		return
	}
	model.Name = types.StringValue(source.Name)
	model.Type = types.StringValue(source.Type)
	model.BaseURL = strVal(source.BaseURL)
	settings, diags := types.MapValueFrom(ctx, types.StringType, source.Settings)
	resp.Diagnostics.Append(diags...)
	model.Settings = settings
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// ---- credvane_sources (plural, map by id) ----

var (
	_ datasource.DataSource              = (*sourcesDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*sourcesDataSource)(nil)
)

// NewSourcesDataSource lists all sources as a map keyed by id, so you can reference e.g.
// data.credvane_sources.all.sources["github"].
func NewSourcesDataSource() datasource.DataSource {
	return &sourcesDataSource{}
}

type sourcesDataSource struct {
	client *client.Client
}

type sourcesDataModel struct {
	Sources map[string]sourceObject `tfsdk:"sources"`
}

type sourceObject struct {
	Name     types.String `tfsdk:"name"`
	Type     types.String `tfsdk:"type"`
	BaseURL  types.String `tfsdk:"base_url"`
	Settings types.Map    `tfsdk:"settings"`
}

func (d *sourcesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_sources"
}

func (d *sourcesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "All sources (built-in and apikey), as a map keyed by id.",
		Attributes: map[string]schema.Attribute{
			"sources": schema.MapNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Sources by id.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":     schema.StringAttribute{Computed: true},
						"type":     schema.StringAttribute{Computed: true},
						"base_url": schema.StringAttribute{Computed: true},
						"settings": schema.MapAttribute{Computed: true, ElementType: types.StringType},
					},
				},
			},
		},
	}
}

func (d *sourcesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req, &resp.Diagnostics)
}

func (d *sourcesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	sources, err := d.client.ListSources(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Listing sources", err.Error())
		return
	}
	model := sourcesDataModel{Sources: make(map[string]sourceObject, len(sources))}
	for _, source := range sources {
		settings, diags := types.MapValueFrom(ctx, types.StringType, source.Settings)
		resp.Diagnostics.Append(diags...)
		model.Sources[source.ID] = sourceObject{
			Name:     types.StringValue(source.Name),
			Type:     types.StringValue(source.Type),
			BaseURL:  strVal(source.BaseURL),
			Settings: settings,
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

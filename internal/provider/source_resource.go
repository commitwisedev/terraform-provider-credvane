package provider

import (
	"context"
	"errors"

	"github.com/commitwisedev/terraform-provider-credvane/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*sourceResource)(nil)
	_ resource.ResourceWithConfigure   = (*sourceResource)(nil)
	_ resource.ResourceWithImportState = (*sourceResource)(nil)
)

// NewSourceResource is the credvane_source resource constructor — for configuring a built-in (pre-packaged) source.
func NewSourceResource() resource.Resource {
	return &sourceResource{}
}

type sourceResource struct {
	client *client.Client
}

type sourceModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Type     types.String `tfsdk:"type"`
	BaseURL  types.String `tfsdk:"base_url"`
	Settings types.Map    `tfsdk:"settings"`
}

func (r *sourceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_source"
}

func (r *sourceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Configures a **built-in (pre-packaged) source** — `github`, `github-enterprise`, " +
			"`gitlab`, `gitea`, `forgejo` — by its id. The source always exists; this resource manages its " +
			"configuration (base URL and settings). **Destroying it resets that configuration**, it does not remove " +
			"the source. For named API-key sources use `credvane_apikey_source` instead.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The built-in source id, e.g. `github`. Imported by it; changing it replaces.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The source's display name.",
			},
			"type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "`builtin`.",
			},
			"base_url": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Base URL for the source (e.g. a GitHub Enterprise URL).",
			},
			"settings": schema.MapAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Non-secret source settings.",
			},
		},
	}
}

func (r *sourceResource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", "Expected *client.Client.")
		return
	}
	r.client = c
}

func (r *sourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan sourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, &resp.Diagnostics, &resp.State)
}

func (r *sourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state sourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	source, err := r.client.GetSource(ctx, state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading source", err.Error())
		return
	}
	resp.Diagnostics.Append(toSourceState(ctx, source, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *sourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan sourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, &resp.Diagnostics, &resp.State)
}

// Delete resets the built-in source's configuration (empty base URL and settings); the source itself remains.
func (r *sourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state sourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.client.PutSource(ctx, state.ID.ValueString(), client.SourceUpsert{}); err != nil &&
		!errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Resetting source configuration", err.Error())
	}
}

func (r *sourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *sourceResource) save(ctx context.Context, plan *sourceModel, diags *diag.Diagnostics, state *tfsdk.State) {
	settings, d := settingsFromPlan(ctx, plan.Settings)
	diags.Append(d...)
	if diags.HasError() {
		return
	}
	source, err := r.client.PutSource(ctx, plan.ID.ValueString(), client.SourceUpsert{
		BaseURL:  strPtr(plan.BaseURL),
		Settings: settings,
	})
	if err != nil {
		diags.AddError("Saving source configuration", err.Error())
		return
	}
	diags.Append(toSourceState(ctx, source, plan)...)
	diags.Append(state.Set(ctx, plan)...)
}

func toSourceState(ctx context.Context, source *client.Source, model *sourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	model.ID = types.StringValue(source.ID)
	model.Name = types.StringValue(source.Name)
	model.Type = types.StringValue(source.Type)
	model.BaseURL = strVal(source.BaseURL)
	settings, d := types.MapValueFrom(ctx, types.StringType, source.Settings)
	diags.Append(d...)
	model.Settings = settings
	return diags
}

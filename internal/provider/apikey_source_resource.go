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
	_ resource.Resource                = (*apiKeySourceResource)(nil)
	_ resource.ResourceWithConfigure   = (*apiKeySourceResource)(nil)
	_ resource.ResourceWithImportState = (*apiKeySourceResource)(nil)
)

// NewAPIKeySourceResource is the credvane_apikey_source resource constructor.
func NewAPIKeySourceResource() resource.Resource {
	return &apiKeySourceResource{}
}

type apiKeySourceResource struct {
	client *client.Client
}

type apiKeySourceModel struct {
	ID       types.String `tfsdk:"id"`
	Key      types.String `tfsdk:"key"`
	Name     types.String `tfsdk:"name"`
	Settings types.Map    `tfsdk:"settings"`
}

func (r *apiKeySourceResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_apikey_source"
}

func (r *apiKeySourceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A named API-key source (`apikey:<key>`): a source whose credentials are API keys people " +
			"attest. This manages the source's non-secret configuration (e.g. a probe URL); the key values themselves " +
			"are never managed here.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The full source id, `apikey:<key>`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"key": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "The key part of the id (lowercase letters, digits, dashes), e.g. `openai`. The " +
					"source id is `apikey:<key>`. Imported by this key; changing it replaces the source.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Display name. Set at creation; changing it replaces the source.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"settings": schema.MapAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Non-secret source settings (e.g. `probeUrl`, `authScheme`).",
			},
		},
	}
}

func (r *apiKeySourceResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *apiKeySourceResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse) {
	var plan apiKeySourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, &resp.Diagnostics, &resp.State)
}

func (r *apiKeySourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state apiKeySourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	source, err := r.client.GetSource(ctx, apiKeySourceID(state.Key.ValueString()))
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading API key source", err.Error())
		return
	}
	resp.Diagnostics.Append(toAPIKeySourceState(ctx, source, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *apiKeySourceResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse) {
	var plan apiKeySourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, &resp.Diagnostics, &resp.State)
}

func (r *apiKeySourceResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse) {
	var state apiKeySourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteSource(ctx, apiKeySourceID(state.Key.ValueString())); err != nil &&
		!errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Deleting API key source", err.Error())
	}
}

func (r *apiKeySourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("key"), req, resp)
}

func (r *apiKeySourceResource) save(ctx context.Context, plan *apiKeySourceModel, diags *diag.Diagnostics,
	state *tfsdk.State) {
	settings, d := settingsFromPlan(ctx, plan.Settings)
	diags.Append(d...)
	if diags.HasError() {
		return
	}
	source, err := r.client.PutSource(ctx, apiKeySourceID(plan.Key.ValueString()), client.SourceUpsert{
		Name:     strPtr(plan.Name),
		Settings: settings,
	})
	if err != nil {
		diags.AddError("Saving API key source", err.Error())
		return
	}
	diags.Append(toAPIKeySourceState(ctx, source, plan)...)
	diags.Append(state.Set(ctx, plan)...)
}

func toAPIKeySourceState(ctx context.Context, source *client.Source, model *apiKeySourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	model.ID = types.StringValue(source.ID)
	model.Name = strVal(sourceName(source))
	settings, d := types.MapValueFrom(ctx, types.StringType, source.Settings)
	diags.Append(d...)
	model.Settings = settings
	// key is the part after "apikey:"; left as-is from plan/import.
	return diags
}

func apiKeySourceID(key string) string {
	return "apikey:" + key
}

// sourceName returns the source's name as a pointer, or nil when empty, so it maps to a null string attribute.
func sourceName(source *client.Source) *string {
	if source.Name == "" {
		return nil
	}
	n := source.Name
	return &n
}

func settingsFromPlan(ctx context.Context, m types.Map) (map[string]string, diag.Diagnostics) {
	var diags diag.Diagnostics
	if m.IsNull() || m.IsUnknown() {
		return nil, diags
	}
	settings := map[string]string{}
	diags.Append(m.ElementsAs(ctx, &settings, false)...)
	return settings, diags
}

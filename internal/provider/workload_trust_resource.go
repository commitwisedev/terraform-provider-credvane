package provider

import (
	"context"
	"errors"

	"github.com/commitwisedev/terraform-provider-credvane/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*workloadTrustResource)(nil)
	_ resource.ResourceWithConfigure   = (*workloadTrustResource)(nil)
	_ resource.ResourceWithImportState = (*workloadTrustResource)(nil)
)

// NewWorkloadTrustResource is the credvane_workload_trust resource constructor.
func NewWorkloadTrustResource() resource.Resource {
	return &workloadTrustResource{}
}

type workloadTrustResource struct {
	client *client.Client
}

type workloadTrustModel struct {
	ID                 types.String `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Issuer             types.String `tfsdk:"issuer"`
	Audience           types.String `tfsdk:"audience"`
	Claims             types.Map    `tfsdk:"claims"`
	Identity           types.String `tfsdk:"identity"`
	Specs              types.List   `tfsdk:"specs"`
	MaxTokenAgeMinutes types.Int64  `tfsdk:"max_token_age_minutes"`
	Enabled            types.Bool   `tfsdk:"enabled"`
}

func (r *workloadTrustResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workload_trust"
}

func (r *workloadTrustResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A workload-trust policy, addressed by its natural `name`. It grants a workload whose token " +
			"matches `issuer`/`audience`/`claims` the right to act as `identity` and read `specs`. The identity is " +
			"referenced by name and the specs by key; the issuer is a URL (e.g. a `credvane_issuer`'s `url`).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Server-assigned id.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Policy name; unique within the organization and the key it is imported by.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"issuer": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The OIDC issuer URL the token must come from (e.g. `credvane_issuer.x.url`).",
			},
			"audience": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The audience the token must carry in its `aud` claim.",
			},
			"claims": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				MarkdownDescription: "Required claims the token must match (e.g. `repository = \"example-org/app\"`). At least " +
					"one specific claim is required.",
			},
			"identity": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Name of the identity the workload acts as (a `credvane_identity`).",
			},
			"specs": schema.ListAttribute{
				Required:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Keys of the specs this policy may read (`credvane_spec` keys).",
			},
			"max_token_age_minutes": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Reject tokens issued more than this many minutes ago. Omit for no limit.",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the policy is active.",
			},
		},
	}
}

func (r *workloadTrustResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *workloadTrustResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse) {
	var plan workloadTrustModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, &resp.Diagnostics, &resp.State)
}

func (r *workloadTrustResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state workloadTrustModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	policy, err := r.client.GetTrustPolicy(ctx, state.Name.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading trust policy", err.Error())
		return
	}
	resp.Diagnostics.Append(r.toState(ctx, policy, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *workloadTrustResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse) {
	var plan workloadTrustModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, &resp.Diagnostics, &resp.State)
}

func (r *workloadTrustResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse) {
	var state workloadTrustModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteTrustPolicy(ctx, state.Name.ValueString()); err != nil &&
		!errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Deleting trust policy", err.Error())
	}
}

func (r *workloadTrustResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

// save sends the plan as a PUT (create or replace) and writes the response back to state.
func (r *workloadTrustResource) save(ctx context.Context, plan *workloadTrustModel, diags *diag.Diagnostics,
	state *tfsdk.State) {
	var claims map[string]string
	if !plan.Claims.IsNull() && !plan.Claims.IsUnknown() {
		diags.Append(plan.Claims.ElementsAs(ctx, &claims, false)...)
	}
	var specs []string
	if !plan.Specs.IsNull() && !plan.Specs.IsUnknown() {
		diags.Append(plan.Specs.ElementsAs(ctx, &specs, false)...)
	}
	if diags.HasError() {
		return
	}
	var maxAge *int64
	if !plan.MaxTokenAgeMinutes.IsNull() && !plan.MaxTokenAgeMinutes.IsUnknown() {
		v := plan.MaxTokenAgeMinutes.ValueInt64()
		maxAge = &v
	}
	policy, err := r.client.PutTrustPolicy(ctx, plan.Name.ValueString(), client.TrustPolicyUpsert{
		Issuer:             plan.Issuer.ValueString(),
		Audience:           plan.Audience.ValueString(),
		Claims:             claims,
		Identity:           plan.Identity.ValueString(),
		Specs:              specs,
		MaxTokenAgeMinutes: maxAge,
		Enabled:            plan.Enabled.ValueBool(),
	})
	if err != nil {
		diags.AddError("Saving trust policy", err.Error())
		return
	}
	diags.Append(r.toState(ctx, policy, plan)...)
	diags.Append(state.Set(ctx, plan)...)
}

func (r *workloadTrustResource) toState(ctx context.Context, policy *client.TrustPolicy,
	model *workloadTrustModel) diag.Diagnostics {
	var diags diag.Diagnostics
	model.ID = types.StringValue(policy.ID)
	model.Name = types.StringValue(policy.Name)
	model.Issuer = types.StringValue(policy.Issuer)
	model.Audience = types.StringValue(policy.Audience)
	claims, d := types.MapValueFrom(ctx, types.StringType, policy.Claims)
	diags.Append(d...)
	model.Claims = claims
	model.Identity = types.StringValue(policy.Identity)
	specs, d := types.ListValueFrom(ctx, types.StringType, policy.Specs)
	diags.Append(d...)
	model.Specs = specs
	if policy.MaxTokenAgeMinutes == nil {
		model.MaxTokenAgeMinutes = types.Int64Null()
	} else {
		model.MaxTokenAgeMinutes = types.Int64Value(*policy.MaxTokenAgeMinutes)
	}
	model.Enabled = types.BoolValue(policy.Enabled)
	return diags
}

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
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*specResource)(nil)
	_ resource.ResourceWithConfigure   = (*specResource)(nil)
	_ resource.ResourceWithImportState = (*specResource)(nil)
)

// NewSpecResource is the credvane_spec resource constructor.
func NewSpecResource() resource.Resource {
	return &specResource{}
}

type specResource struct {
	client *client.Client
}

type specModel struct {
	ID              types.String `tfsdk:"id"`
	Key             types.String `tfsdk:"key"`
	Name            types.String `tfsdk:"name"`
	Source          types.String `tfsdk:"source"`
	Description     types.String `tfsdk:"description"`
	Instructions    types.String `tfsdk:"instructions"`
	Scopes          types.List   `tfsdk:"scopes"`
	AllowUnverified types.Bool   `tfsdk:"allow_unverified"`
	RevokeReplaced  types.Bool   `tfsdk:"revoke_replaced"`
	Archived        types.Bool   `tfsdk:"archived"`
}

func (r *specResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_spec"
}

func (r *specResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A credential spec, addressed by its natural `key`. Create/update is a PUT that creates " +
			"or replaces; the source is fixed once set.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Server-assigned id.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"key": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "Stable natural key (lowercase letters, digits, dashes, underscores). The resource " +
					"is addressed and imported by it; changing it replaces the spec.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Human-readable name; unique within the organization.",
			},
			"source": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "The source id this spec draws credentials from (e.g. `github`, `apikey:openai`). " +
					"Immutable once set; changing it replaces the spec.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Optional description.",
			},
			"instructions": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Optional instructions shown to people creating a compliant credential.",
			},
			"scopes": schema.ListAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Scopes required of the credential, where the source checks them.",
			},
			"allow_unverified": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				MarkdownDescription: "Accept credentials the source cannot verify. Forced on for sources that cannot " +
					"introspect.",
			},
			"revoke_replaced": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Revoke a replaced credential's old value at the source.",
			},
			"archived": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the spec is archived.",
			},
		},
	}
}

func (r *specResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *specResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan specModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	spec, diags, err := r.upsert(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if err != nil {
		resp.Diagnostics.AddError("Creating spec", err.Error())
		return
	}
	resp.Diagnostics.Append(r.toState(ctx, spec, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *specResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state specModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	spec, err := r.client.GetSpec(ctx, state.Key.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading spec", err.Error())
		return
	}
	resp.Diagnostics.Append(r.toState(ctx, spec, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *specResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan specModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	spec, diags, err := r.upsert(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if err != nil {
		resp.Diagnostics.AddError("Updating spec", err.Error())
		return
	}
	resp.Diagnostics.Append(r.toState(ctx, spec, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *specResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state specModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteSpec(ctx, state.Key.ValueString()); err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Deleting spec", err.Error())
	}
}

func (r *specResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("key"), req, resp)
}

// upsert builds the PUT body from the plan and sends it.
func (r *specResource) upsert(ctx context.Context, plan specModel) (*client.Spec, diag.Diagnostics, error) {
	var diags diag.Diagnostics
	var scopes []string
	if !plan.Scopes.IsNull() && !plan.Scopes.IsUnknown() {
		diags.Append(plan.Scopes.ElementsAs(ctx, &scopes, false)...)
	}
	revoke := plan.RevokeReplaced.ValueBool()
	spec, err := r.client.PutSpec(ctx, plan.Key.ValueString(), client.SpecUpsert{
		Name:            plan.Name.ValueString(),
		Source:          plan.Source.ValueString(),
		Description:     strPtr(plan.Description),
		Instructions:    strPtr(plan.Instructions),
		Scopes:          scopes,
		AllowUnverified: plan.AllowUnverified.ValueBool(),
		RevokeReplaced:  &revoke,
	})
	return spec, diags, err
}

// toState maps an API spec onto the Terraform model.
func (r *specResource) toState(ctx context.Context, spec *client.Spec, model *specModel) diag.Diagnostics {
	var diags diag.Diagnostics
	model.ID = types.StringValue(spec.ID)
	model.Key = types.StringValue(spec.Key)
	model.Name = types.StringValue(spec.Name)
	model.Source = types.StringValue(spec.Source)
	model.Description = strVal(spec.Description)
	model.Instructions = strVal(spec.Instructions)
	scopes, d := types.ListValueFrom(ctx, types.StringType, spec.Scopes)
	diags.Append(d...)
	model.Scopes = scopes
	model.AllowUnverified = types.BoolValue(spec.AllowUnverified)
	model.RevokeReplaced = types.BoolValue(spec.RevokeReplaced)
	model.Archived = types.BoolValue(spec.Archived)
	return diags
}

func strPtr(s types.String) *string {
	if s.IsNull() || s.IsUnknown() {
		return nil
	}
	v := s.ValueString()
	return &v
}

func strVal(p *string) types.String {
	if p == nil {
		return types.StringNull()
	}
	return types.StringValue(*p)
}

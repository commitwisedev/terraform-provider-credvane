package provider

import (
	"context"
	"errors"

	"github.com/commitwisedev/terraform-provider-credvane/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*identityResource)(nil)
	_ resource.ResourceWithConfigure   = (*identityResource)(nil)
	_ resource.ResourceWithImportState = (*identityResource)(nil)
)

// NewIdentityResource is the credvane_identity resource constructor.
func NewIdentityResource() resource.Resource {
	return &identityResource{}
}

type identityResource struct {
	client *client.Client
}

type identityModel struct {
	ID     types.String `tfsdk:"id"`
	Name   types.String `tfsdk:"name"`
	Active types.Bool   `tfsdk:"active"`
}

func (r *identityResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity"
}

func (r *identityResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A service identity that workloads act as, addressed by its natural `name`. Identities are " +
			"never hard-deleted: `terraform destroy` deactivates, and re-creating the same name reactivates it.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Server-assigned id.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "The identity's name; unique within the organization and the key it is imported by. " +
					"Changing it replaces the identity.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"active": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the identity is active. Managed through create/destroy, not set directly.",
			},
		},
	}
}

func (r *identityResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *identityResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan identityModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	identity, err := r.client.PutIdentity(ctx, plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Creating identity", err.Error())
		return
	}
	toIdentityState(identity, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *identityResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state identityModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	identity, err := r.client.GetIdentity(ctx, state.Name.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading identity", err.Error())
		return
	}
	toIdentityState(identity, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update: the only writable attribute (name) forces replacement, so there is nothing to change in place; re-assert the
// identity (idempotent) and refresh computed values.
func (r *identityResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan identityModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	identity, err := r.client.PutIdentity(ctx, plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Updating identity", err.Error())
		return
	}
	toIdentityState(identity, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *identityResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state identityModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteIdentity(ctx, state.Name.ValueString()); err != nil &&
		!errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Deleting identity", err.Error())
	}
}

func (r *identityResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

func toIdentityState(identity *client.Identity, model *identityModel) {
	model.ID = types.StringValue(identity.ID)
	model.Name = types.StringValue(identity.Name)
	model.Active = types.BoolValue(identity.Active)
}

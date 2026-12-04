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
	_ resource.Resource                = (*issuerResource)(nil)
	_ resource.ResourceWithConfigure   = (*issuerResource)(nil)
	_ resource.ResourceWithImportState = (*issuerResource)(nil)
)

// NewIssuerResource is the credvane_issuer resource constructor.
func NewIssuerResource() resource.Resource {
	return &issuerResource{}
}

type issuerResource struct {
	client *client.Client
}

type issuerModel struct {
	ID      types.String `tfsdk:"id"`
	Name    types.String `tfsdk:"name"`
	Family  types.String `tfsdk:"family"`
	Address types.String `tfsdk:"address"`
	URL     types.String `tfsdk:"url"`
	BuiltIn types.Bool   `tfsdk:"built_in"`
}

func (r *issuerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_issuer"
}

func (r *issuerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	immutable := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		MarkdownDescription: "A configured OIDC issuer for workload trust, addressed by its natural `name`. Its " +
			"`family` and `address` are immutable; changing them replaces the issuer. Built-in issuers (GitHub, " +
			"GitLab) are read-only and should be referenced, not managed.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Server-assigned id.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The issuer's name; unique within the organization and the key it is imported by.",
				PlanModifiers:       immutable,
			},
			"family": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "Platform family: `github`, `github-enterprise`, `gitlab`, `gitea`, `forgejo`, " +
					"`kubernetes` or `generic`. Immutable.",
				PlanModifiers: immutable,
			},
			"address": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "Instance address (an https URL), required for every family except `github`. " +
					"Immutable.",
				PlanModifiers: immutable,
			},
			"url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The issuer URL derived from family and address; reference it from a trust policy.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"built_in": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether this is a built-in, read-only issuer.",
			},
		},
	}
}

func (r *issuerResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *issuerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan issuerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	issuer, err := r.client.PutIssuer(ctx, plan.Name.ValueString(), client.IssuerUpsert{
		Family:  plan.Family.ValueString(),
		Address: strPtr(plan.Address),
	})
	if err != nil {
		resp.Diagnostics.AddError("Creating issuer", err.Error())
		return
	}
	toIssuerState(issuer, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *issuerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state issuerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	issuer, err := r.client.GetIssuer(ctx, state.Name.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading issuer", err.Error())
		return
	}
	toIssuerState(issuer, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update: family/address/name all force replacement, so there is nothing to change in place.
func (r *issuerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan issuerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	issuer, err := r.client.PutIssuer(ctx, plan.Name.ValueString(), client.IssuerUpsert{
		Family:  plan.Family.ValueString(),
		Address: strPtr(plan.Address),
	})
	if err != nil {
		resp.Diagnostics.AddError("Updating issuer", err.Error())
		return
	}
	toIssuerState(issuer, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *issuerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state issuerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteIssuer(ctx, state.Name.ValueString()); err != nil &&
		!errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Deleting issuer", err.Error())
	}
}

func (r *issuerResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

func toIssuerState(issuer *client.Issuer, model *issuerModel) {
	model.ID = types.StringValue(issuer.ID)
	model.Name = types.StringValue(issuer.Name)
	model.Family = types.StringValue(issuer.Family)
	model.Address = strVal(issuer.Address)
	model.URL = types.StringValue(issuer.URL)
	model.BuiltIn = types.BoolValue(issuer.BuiltIn)
}

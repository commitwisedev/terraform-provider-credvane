package provider

import (
	"context"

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
	_ resource.Resource                   = (*auditSettingsResource)(nil)
	_ resource.ResourceWithConfigure      = (*auditSettingsResource)(nil)
	_ resource.ResourceWithImportState    = (*auditSettingsResource)(nil)
	_ resource.ResourceWithValidateConfig = (*auditSettingsResource)(nil)
)

const auditSettingsID = "audit-settings"

// NewAuditSettingsResource is the credvane_audit_settings resource constructor.
func NewAuditSettingsResource() resource.Resource {
	return &auditSettingsResource{}
}

type auditSettingsResource struct {
	client *client.Client
}

type auditSettingsModel struct {
	ID            types.String `tfsdk:"id"`
	RetentionDays types.Int64  `tfsdk:"retention_days"`
}

func (r *auditSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_audit_settings"
}

func (r *auditSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "How long Credvane keeps the organization's **audit log**. One per organization. Older " +
			"entries are deleted daily, starting a day after a change, and never before an enabled " +
			"`credvane_audit_stream` has delivered them. **Destroying it keeps entries forever** again. Import with " +
			"the id `" + auditSettingsID + "`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Always `" + auditSettingsID + "`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"retention_days": schema.Int64Attribute{
				Optional: true,
				MarkdownDescription: "Days to keep audit entries, at least 90 (Credvane reads the last 30 days " +
					"itself). Leave it out to keep them forever.",
			},
		},
	}
}

func (r *auditSettingsResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest,
	resp *resource.ValidateConfigResponse) {
	var config auditSettingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if !config.RetentionDays.IsNull() && !config.RetentionDays.IsUnknown() &&
		(config.RetentionDays.ValueInt64() < 90 || config.RetentionDays.ValueInt64() > 3650) {
		resp.Diagnostics.AddAttributeError(path.Root("retention_days"), "Retention out of range",
			"Keep audit entries for 90 to 3650 days, or leave retention_days out to keep them forever.")
	}
}

func (r *auditSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *auditSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan auditSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, &resp.Diagnostics, &resp.State)
}

func (r *auditSettingsResource) save(ctx context.Context, plan *auditSettingsModel, diags *diag.Diagnostics,
	state *tfsdk.State) {
	var days *int64
	if !plan.RetentionDays.IsNull() && !plan.RetentionDays.IsUnknown() {
		d := plan.RetentionDays.ValueInt64()
		days = &d
	}
	out, err := r.client.PutAuditSettings(ctx, client.AuditSettings{RetentionDays: days})
	if err != nil {
		diags.AddError("Saving audit settings", err.Error())
		return
	}
	toAuditSettingsState(out, plan)
	diags.Append(state.Set(ctx, plan)...)
}

func (r *auditSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state auditSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	out, err := r.client.GetAuditSettings(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Reading audit settings", err.Error())
		return
	}
	toAuditSettingsState(out, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *auditSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan auditSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, &resp.Diagnostics, &resp.State)
}

// Delete keeps audit entries forever again.
func (r *auditSettingsResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.ResetAuditSettings(ctx); err != nil {
		resp.Diagnostics.AddError("Resetting audit settings", err.Error())
	}
}

func (r *auditSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse) {
	if req.ID != auditSettingsID {
		resp.Diagnostics.AddError("Unexpected import id",
			"Audit settings are one per organization: import them with the id \""+auditSettingsID+"\".")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func toAuditSettingsState(s *client.AuditSettings, model *auditSettingsModel) {
	model.ID = types.StringValue(auditSettingsID)
	if s.RetentionDays == nil {
		model.RetentionDays = types.Int64Null()
	} else {
		model.RetentionDays = types.Int64Value(*s.RetentionDays)
	}
}

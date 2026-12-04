package provider

import (
	"context"
	"strings"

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
	_ resource.Resource                   = (*notificationSettingsResource)(nil)
	_ resource.ResourceWithConfigure      = (*notificationSettingsResource)(nil)
	_ resource.ResourceWithImportState    = (*notificationSettingsResource)(nil)
	_ resource.ResourceWithValidateConfig = (*notificationSettingsResource)(nil)
)

// notificationSettingsID is the fixed id of the one settings object an organization has.
const notificationSettingsID = "notification-settings"

// NewNotificationSettingsResource is the credvane_notification_settings resource constructor.
func NewNotificationSettingsResource() resource.Resource {
	return &notificationSettingsResource{}
}

type notificationSettingsResource struct {
	client *client.Client
}

type notificationSettingsModel struct {
	ID                    types.String `tfsdk:"id"`
	OwnerEmails           types.Bool   `tfsdk:"owner_emails"`
	SMTPHost              types.String `tfsdk:"smtp_host"`
	SMTPPort              types.Int64  `tfsdk:"smtp_port"`
	SMTPSecurity          types.String `tfsdk:"smtp_security"`
	SMTPUsername          types.String `tfsdk:"smtp_username"`
	SMTPPasswordWO        types.String `tfsdk:"smtp_password_wo"`
	SMTPPasswordWOVersion types.Int64  `tfsdk:"smtp_password_wo_version"`
	SMTPPasswordSet       types.Bool   `tfsdk:"smtp_password_set"`
	FromAddress           types.String `tfsdk:"from_address"`
	FromName              types.String `tfsdk:"from_name"`
	EmailConfigured       types.Bool   `tfsdk:"email_configured"`
}

func (r *notificationSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_settings"
}

func (r *notificationSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The organization's **email settings** for notifications: the SMTP server Credvane " +
			"sends through, and whether people are emailed about their own credentials. There is one per " +
			"organization, so declare it once. **Destroying it turns email off** (and owner emails back on). " +
			"Import with the id `" + notificationSettingsID + "`.\n\n" +
			"The SMTP password is **write-only** (Terraform 1.11 or later): it is sent to Credvane, kept in its " +
			"secret store, and never stored in Terraform state. Bump `smtp_password_wo_version` to send a new one.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Always `" + notificationSettingsID + "`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"owner_emails": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Email people about their own credentials and exchange tokens. Defaults to true.",
			},
			"smtp_host": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "The SMTP server. Leave it out to turn email off; the other `smtp_*` and " +
					"`from_*` attributes must then be left out too.",
			},
			"smtp_port": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "The SMTP port, usually 587 (STARTTLS) or 465 (TLS). Required with `smtp_host`.",
			},
			"smtp_security": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "`STARTTLS`, `TLS` or `NONE`. `NONE` is accepted only by a server that allows " +
					"private hosts. Required with `smtp_host`.",
			},
			"smtp_username": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Leave it out if the server needs no sign-in (the stored password is then deleted).",
			},
			"smtp_password_wo": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				WriteOnly: true,
				MarkdownDescription: "The SMTP password, write-only: never stored in state. Sent when the resource is " +
					"created and whenever `smtp_password_wo_version` changes.",
			},
			"smtp_password_wo_version": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Change this number to send `smtp_password_wo` again (to rotate the password).",
			},
			"smtp_password_set": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether Credvane holds a password for the SMTP server.",
			},
			"from_address": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The sender address. Required with `smtp_host`.",
			},
			"from_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The sender name people see.",
			},
			"email_configured": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether email can be sent.",
			},
		},
	}
}

// ValidateConfig catches what would otherwise come back from the server as a confusing difference after apply.
func (r *notificationSettingsResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest,
	resp *resource.ValidateConfigResponse) {
	var config notificationSettingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !config.SMTPSecurity.IsNull() && !config.SMTPSecurity.IsUnknown() {
		switch config.SMTPSecurity.ValueString() {
		case "STARTTLS", "TLS", "NONE":
		default:
			resp.Diagnostics.AddAttributeError(path.Root("smtp_security"), "Invalid SMTP security",
				"Use STARTTLS, TLS or NONE (in capitals).")
		}
	}
	if config.SMTPHost.IsNull() {
		for name, value := range map[string]bool{
			"smtp_port":        !config.SMTPPort.IsNull(),
			"smtp_security":    !config.SMTPSecurity.IsNull(),
			"smtp_username":    !config.SMTPUsername.IsNull(),
			"smtp_password_wo": !config.SMTPPasswordWO.IsNull(),
			"from_address":     !config.FromAddress.IsNull(),
			"from_name":        !config.FromName.IsNull(),
		} {
			if value {
				resp.Diagnostics.AddAttributeError(path.Root(name), "Email is off",
					"Without smtp_host email is off, so "+name+" would be ignored. Set smtp_host or leave it out.")
			}
		}
	}
	if !config.SMTPPasswordWO.IsNull() && config.SMTPUsername.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("smtp_password_wo"), "Password without a username",
			"A password is only used with smtp_username.")
	}
}

func (r *notificationSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *notificationSettingsResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse) {
	var plan notificationSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	password := writeOnlyString(ctx, req.Config, "smtp_password_wo", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, password, &resp.Diagnostics, &resp.State)
}

func (r *notificationSettingsResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse) {
	var state notificationSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	settings, err := r.client.GetNotificationSettings(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Reading notification settings", err.Error())
		return
	}
	toNotificationSettingsState(settings, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *notificationSettingsResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse) {
	var plan, prior notificationSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// The password is sent only when its version changes; otherwise the stored one is kept.
	var password *string
	if !plan.SMTPPasswordWOVersion.Equal(prior.SMTPPasswordWOVersion) {
		password = writeOnlyString(ctx, req.Config, "smtp_password_wo", &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	r.save(ctx, &plan, password, &resp.Diagnostics, &resp.State)
}

// Delete resets the settings: email off, owner emails on, the stored password deleted.
func (r *notificationSettingsResource) Delete(ctx context.Context, _ resource.DeleteRequest,
	resp *resource.DeleteResponse) {
	if err := r.client.ResetNotificationSettings(ctx); err != nil {
		resp.Diagnostics.AddError("Resetting notification settings", err.Error())
	}
}

func (r *notificationSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse) {
	if req.ID != notificationSettingsID {
		resp.Diagnostics.AddError("Unexpected import id",
			"Notification settings are one per organization: import them with the id \""+notificationSettingsID+"\".")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *notificationSettingsResource) save(ctx context.Context, plan *notificationSettingsModel, password *string,
	diags *diag.Diagnostics, state *tfsdk.State) {
	var port *int64
	if !plan.SMTPPort.IsNull() && !plan.SMTPPort.IsUnknown() {
		p := plan.SMTPPort.ValueInt64()
		port = &p
	}
	settings, err := r.client.PutNotificationSettings(ctx, client.NotificationSettingsUpsert{
		OwnerEmails:  plan.OwnerEmails.ValueBool(),
		SMTPHost:     strPtr(plan.SMTPHost),
		SMTPPort:     port,
		SMTPSecurity: strPtr(plan.SMTPSecurity),
		SMTPUsername: strPtr(plan.SMTPUsername),
		SMTPPassword: password,
		FromAddress:  strPtr(plan.FromAddress),
		FromName:     strPtr(plan.FromName),
	})
	if err != nil {
		diags.AddError("Saving notification settings", err.Error())
		return
	}
	toNotificationSettingsState(settings, plan)
	diags.Append(state.Set(ctx, plan)...)
}

func toNotificationSettingsState(s *client.NotificationSettings, model *notificationSettingsModel) {
	model.ID = types.StringValue(notificationSettingsID)
	model.OwnerEmails = types.BoolValue(s.OwnerEmails)
	model.SMTPHost = strVal(s.SMTPHost)
	if s.SMTPPort == nil {
		model.SMTPPort = types.Int64Null()
	} else {
		model.SMTPPort = types.Int64Value(*s.SMTPPort)
	}
	model.SMTPSecurity = strVal(s.SMTPSecurity)
	model.SMTPUsername = strVal(s.SMTPUsername)
	model.SMTPPasswordWO = types.StringNull()
	model.SMTPPasswordSet = types.BoolValue(s.SMTPPasswordSet)
	// The server stores the address in lower case; keep the configured spelling when it is the same address.
	if s.FromAddress == nil || !strings.EqualFold(model.FromAddress.ValueString(), *s.FromAddress) {
		model.FromAddress = strVal(s.FromAddress)
	}
	model.FromName = strVal(s.FromName)
	model.EmailConfigured = types.BoolValue(s.EmailConfigured)
}

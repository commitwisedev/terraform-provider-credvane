package provider

import (
	"context"
	"errors"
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
	_ resource.Resource                = (*notificationChannelResource)(nil)
	_ resource.ResourceWithConfigure   = (*notificationChannelResource)(nil)
	_ resource.ResourceWithImportState = (*notificationChannelResource)(nil)
)

// NewNotificationChannelResource is the credvane_notification_channel resource constructor.
func NewNotificationChannelResource() resource.Resource {
	return &notificationChannelResource{}
}

type notificationChannelResource struct {
	client *client.Client
}

type notificationChannelModel struct {
	ID      types.String `tfsdk:"id"`
	Name    types.String `tfsdk:"name"`
	Address types.String `tfsdk:"address"`
	Events  types.Set    `tfsdk:"events"`
	Enabled types.Bool   `tfsdk:"enabled"`
}

func (r *notificationChannelResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_channel"
}

func (r *notificationChannelResource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "An **email channel**: an address that organization-wide notifications are sent to " +
			"(offboarding, leaks, degraded credentials, expiring admin API keys, access reviews...), and the events " +
			"it receives. Use a dedicated team mailbox or list. Addressed and imported by its `name`. Email is " +
			"only sent once `credvane_notification_settings` sets up an SMTP server.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Server-assigned id.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Unique name, for example `Security team`. Changing it replaces the channel.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"address": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "One email address. A list or group address reaches several people.",
			},
			"events": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				MarkdownDescription: "The events it receives, by name: `CREDENTIAL_EXPIRING`, `CREDENTIAL_EXPIRED`, " +
					"`CREDENTIAL_DEGRADED`, `CREDENTIAL_REJECTED`, `CREDENTIAL_REVOKED_AT_SOURCE`, " +
					"`EXCHANGE_TOKEN_EXPIRING`, `ADMIN_API_KEY_EXPIRING`, `OFFBOARDING_FINISHED`, `LEAK_REPORTED`, " +
					"`ACCESS_REVIEW_STARTED`, `ACCESS_REVIEW_CLOSED`. The `credvane_notification_events` data " +
					"source lists them all.",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether it receives email. Defaults to true.",
			},
		},
	}
}

func (r *notificationChannelResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *notificationChannelResource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse) {
	var plan notificationChannelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, &resp.Diagnostics, &resp.State)
}

func (r *notificationChannelResource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse) {
	var state notificationChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	channel, err := r.client.GetNotificationChannel(ctx, state.Name.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading notification channel", err.Error())
		return
	}
	resp.Diagnostics.Append(toNotificationChannelState(ctx, channel, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *notificationChannelResource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse) {
	var plan notificationChannelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, &resp.Diagnostics, &resp.State)
}

func (r *notificationChannelResource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse) {
	var state notificationChannelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteNotificationChannel(ctx, state.Name.ValueString()); err != nil &&
		!errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Deleting notification channel", err.Error())
	}
}

func (r *notificationChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

func (r *notificationChannelResource) save(ctx context.Context, plan *notificationChannelModel,
	diags *diag.Diagnostics, state *tfsdk.State) {
	var events []string
	diags.Append(plan.Events.ElementsAs(ctx, &events, false)...)
	if diags.HasError() {
		return
	}
	channel, err := r.client.PutNotificationChannel(ctx, plan.Name.ValueString(), client.NotificationChannelUpsert{
		Address: plan.Address.ValueString(),
		Events:  events,
		Enabled: plan.Enabled.ValueBool(),
	})
	if err != nil {
		diags.AddError("Saving notification channel", err.Error())
		return
	}
	diags.Append(toNotificationChannelState(ctx, channel, plan)...)
	diags.Append(state.Set(ctx, plan)...)
}

func toNotificationChannelState(ctx context.Context, channel *client.NotificationChannel,
	model *notificationChannelModel) diag.Diagnostics {
	model.ID = types.StringValue(channel.ID)
	model.Name = types.StringValue(channel.Name)
	// The server stores addresses in lower case; keep the configured spelling when it is the same address.
	if !strings.EqualFold(model.Address.ValueString(), channel.Address) {
		model.Address = types.StringValue(channel.Address)
	}
	model.Enabled = types.BoolValue(channel.Enabled)
	events, diags := types.SetValueFrom(ctx, types.StringType, channel.Events)
	model.Events = events
	return diags
}

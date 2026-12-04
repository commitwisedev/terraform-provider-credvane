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
	_ resource.Resource                   = (*auditStreamResource)(nil)
	_ resource.ResourceWithConfigure      = (*auditStreamResource)(nil)
	_ resource.ResourceWithImportState    = (*auditStreamResource)(nil)
	_ resource.ResourceWithValidateConfig = (*auditStreamResource)(nil)
)

// NewAuditStreamResource is the credvane_audit_stream resource constructor.
func NewAuditStreamResource() resource.Resource {
	return &auditStreamResource{}
}

type auditStreamResource struct {
	client *client.Client
}

type auditStreamModel struct {
	ID                   types.String `tfsdk:"id"`
	Name                 types.String `tfsdk:"name"`
	Kind                 types.String `tfsdk:"kind"`
	URL                  types.String `tfsdk:"url"`
	HeaderName           types.String `tfsdk:"header_name"`
	HeaderValueWO        types.String `tfsdk:"header_value_wo"`
	HeaderValueWOVersion types.Int64  `tfsdk:"header_value_wo_version"`
	HeaderValueSet       types.Bool   `tfsdk:"header_value_set"`
	Gzip                 types.Bool   `tfsdk:"gzip"`
	Host                 types.String `tfsdk:"host"`
	Port                 types.Int64  `tfsdk:"port"`
	Transport            types.String `tfsdk:"transport"`
	CAPem                types.String `tfsdk:"ca_pem"`
	Actions              types.Set    `tfsdk:"actions"`
	MinSeverity          types.String `tfsdk:"min_severity"`
	Enabled              types.Bool   `tfsdk:"enabled"`
	StartFrom            types.String `tfsdk:"start_from"`
}

func (r *auditStreamResource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_audit_stream"
}

func (r *auditStreamResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "An **audit stream**: forwards the organization's audit log, as it is written, to a SIEM " +
			"over HTTP (JSON lines, for example Splunk HEC's `/services/collector/raw`) or syslog (RFC 5424 over TLS, " +
			"TCP or UDP). Delivery is at least once; each record carries its `id`. Addressed and imported by `name`.\n\n" +
			"The HTTP header's value (an ingest token) is **write-only** (Terraform 1.11 or later): sent to Credvane, " +
			"kept in its secret store, never stored in Terraform state. Bump `header_value_wo_version` to send a new one.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Server-assigned id.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Unique name. Changing it replaces the stream.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"kind": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "`HTTP` or `SYSLOG`. Changing it replaces the stream.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"url": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "HTTP: where entries are POSTed as JSON lines.",
			},
			"header_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "HTTP: the header carrying the receiver's token, for example `Authorization`.",
			},
			"header_value_wo": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				WriteOnly: true,
				MarkdownDescription: "HTTP: the header's value, for example `Splunk <hec-token>`. Write-only: never " +
					"stored in state. Sent on create and whenever `header_value_wo_version` changes.",
			},
			"header_value_wo_version": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Change this number to send `header_value_wo` again.",
			},
			"header_value_set": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether Credvane holds a header value for this stream.",
			},
			"gzip": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "HTTP: compress request bodies.",
			},
			"host": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Syslog: the collector's host.",
			},
			"port": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Syslog: the collector's port, usually 6514 for TLS.",
			},
			"transport": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "Syslog: `TLS`, `TCP` or `UDP`. TCP and UDP are unencrypted and only accepted " +
					"by a server that allows private hosts; UDP may lose messages.",
			},
			"ca_pem": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "A CA certificate (PEM) to trust, for a receiver with a private certificate.",
			},
			"actions": schema.SetAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Only these actions (for example `CREDENTIAL_REVOKED`). Leave it out for all.",
			},
			"min_severity": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Only entries at this severity or above: `info`, `notice` or `warning`.",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether entries are forwarded. Defaults to true.",
			},
			"start_from": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "When the stream is created, send entries from this time (RFC 3339, up to 400 " +
					"days back) instead of from now. Ignored afterwards.",
			},
		},
	}
}

func (r *auditStreamResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest,
	resp *resource.ValidateConfigResponse) {
	var config auditStreamModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	oneOf := func(attr string, v types.String, allowed ...string) {
		if v.IsNull() || v.IsUnknown() {
			return
		}
		for _, a := range allowed {
			if v.ValueString() == a {
				return
			}
		}
		resp.Diagnostics.AddAttributeError(path.Root(attr), "Invalid "+attr,
			attr+" must be one of "+joinQuoted(allowed)+".")
	}
	oneOf("kind", config.Kind, "HTTP", "SYSLOG")
	oneOf("transport", config.Transport, "TLS", "TCP", "UDP")
	oneOf("min_severity", config.MinSeverity, "info", "notice", "warning")
	if config.Kind.ValueString() == "HTTP" && config.URL.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("url"), "Missing url", "An HTTP stream needs a url.")
	}
	if config.Kind.ValueString() == "SYSLOG" && (config.Host.IsNull() || config.Port.IsNull() ||
		config.Transport.IsNull()) {
		resp.Diagnostics.AddAttributeError(path.Root("host"), "Missing syslog settings",
			"A syslog stream needs host, port and transport.")
	}
}

func joinQuoted(values []string) string {
	out := ""
	for i, v := range values {
		if i > 0 {
			out += ", "
		}
		out += v
	}
	return out
}

func (r *auditStreamResource) Configure(_ context.Context, req resource.ConfigureRequest,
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

func (r *auditStreamResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan auditStreamModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	header := writeOnlyString(ctx, req.Config, "header_value_wo", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, &plan, header, true, &resp.Diagnostics, &resp.State)
}

func (r *auditStreamResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state auditStreamModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	stream, err := r.client.GetAuditStream(ctx, state.Name.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading audit stream", err.Error())
		return
	}
	resp.Diagnostics.Append(toAuditStreamState(ctx, stream, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *auditStreamResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, prior auditStreamModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// The header value is sent only when its version changes; otherwise the stored one is kept.
	var header *string
	if !plan.HeaderValueWOVersion.Equal(prior.HeaderValueWOVersion) {
		header = writeOnlyString(ctx, req.Config, "header_value_wo", &resp.Diagnostics)
		if header == nil {
			empty := "" // a new version with no value removes the stored one
			header = &empty
		}
		if resp.Diagnostics.HasError() {
			return
		}
	}
	r.save(ctx, &plan, header, false, &resp.Diagnostics, &resp.State)
}

func (r *auditStreamResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state auditStreamModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteAuditStream(ctx, state.Name.ValueString()); err != nil &&
		!errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Deleting audit stream", err.Error())
	}
}

func (r *auditStreamResource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

func (r *auditStreamResource) save(ctx context.Context, plan *auditStreamModel, header *string, create bool,
	diags *diag.Diagnostics, state *tfsdk.State) {
	var actions []string
	if !plan.Actions.IsNull() && !plan.Actions.IsUnknown() {
		diags.Append(plan.Actions.ElementsAs(ctx, &actions, false)...)
	}
	if diags.HasError() {
		return
	}
	if actions == nil {
		actions = []string{}
	}
	var port *int64
	if !plan.Port.IsNull() && !plan.Port.IsUnknown() {
		p := plan.Port.ValueInt64()
		port = &p
	}
	var start *string
	if create {
		start = strPtr(plan.StartFrom)
	}
	stream, err := r.client.PutAuditStream(ctx, plan.Name.ValueString(), client.AuditStreamUpsert{
		Kind:        plan.Kind.ValueString(),
		URL:         strPtr(plan.URL),
		HeaderName:  strPtr(plan.HeaderName),
		HeaderValue: header,
		Gzip:        plan.Gzip.ValueBool(),
		Host:        strPtr(plan.Host),
		Port:        port,
		Transport:   strPtr(plan.Transport),
		CAPem:       strPtr(plan.CAPem),
		Actions:     actions,
		MinSeverity: strPtr(plan.MinSeverity),
		Enabled:     plan.Enabled.ValueBool(),
		StartFrom:   start,
	})
	if err != nil {
		diags.AddError("Saving audit stream", err.Error())
		return
	}
	diags.Append(toAuditStreamState(ctx, stream, plan)...)
	diags.Append(state.Set(ctx, plan)...)
}

// writeOnlyString reads a write-only attribute from the configuration: it is never in the plan or state.
func writeOnlyString(ctx context.Context, config tfsdk.Config, attr string, diags *diag.Diagnostics) *string {
	var value types.String
	diags.Append(config.GetAttribute(ctx, path.Root(attr), &value)...)
	return strPtr(value)
}

func toAuditStreamState(ctx context.Context, s *client.AuditStream, model *auditStreamModel) diag.Diagnostics {
	var diags diag.Diagnostics
	model.ID = types.StringValue(s.ID)
	model.Name = types.StringValue(s.Name)
	model.Kind = types.StringValue(s.Kind)
	model.URL = strVal(s.URL)
	model.HeaderName = strVal(s.HeaderName)
	model.HeaderValueWO = types.StringNull()
	model.HeaderValueSet = types.BoolValue(s.HeaderValueSet)
	model.Gzip = types.BoolValue(s.Gzip)
	model.Host = strVal(s.Host)
	if s.Port == nil {
		model.Port = types.Int64Null()
	} else {
		model.Port = types.Int64Value(*s.Port)
	}
	model.Transport = strVal(s.Transport)
	model.CAPem = strVal(s.CAPem)
	// No actions means all of them; keep the configured spelling of "all" (left out, or an empty set).
	if len(s.Actions) == 0 && (model.Actions.IsNull() || len(model.Actions.Elements()) == 0) {
		if model.Actions.IsUnknown() {
			model.Actions = types.SetNull(types.StringType)
		}
	} else {
		actions, d := types.SetValueFrom(ctx, types.StringType, s.Actions)
		diags.Append(d...)
		model.Actions = actions
	}
	model.MinSeverity = strVal(s.MinSeverity)
	model.Enabled = types.BoolValue(s.Enabled)
	// start_from only applies at creation: whatever was configured stays in state.
	return diags
}

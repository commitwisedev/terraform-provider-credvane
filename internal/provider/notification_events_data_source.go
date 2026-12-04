package provider

import (
	"context"

	"github.com/commitwisedev/terraform-provider-credvane/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = (*notificationEventsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*notificationEventsDataSource)(nil)
)

// NewNotificationEventsDataSource lists the events a notification channel can subscribe to.
func NewNotificationEventsDataSource() datasource.DataSource {
	return &notificationEventsDataSource{}
}

type notificationEventsDataSource struct {
	client *client.Client
}

type notificationEventsModel struct {
	Names        types.Set `tfsdk:"names"`
	Descriptions types.Map `tfsdk:"descriptions"`
}

func (d *notificationEventsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_events"
}

func (d *notificationEventsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The events a `credvane_notification_channel` can subscribe to. Use `names` to " +
			"subscribe a channel to everything, including events added in later Credvane versions.",
		Attributes: map[string]schema.Attribute{
			"names": schema.SetAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Every event name.",
			},
			"descriptions": schema.MapAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Each event's description, by name.",
			},
		},
	}
}

func (d *notificationEventsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse) {
	d.client = dataSourceClient(req, &resp.Diagnostics)
}

func (d *notificationEventsDataSource) Read(ctx context.Context, _ datasource.ReadRequest,
	resp *datasource.ReadResponse) {
	events, err := d.client.ListNotificationEvents(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Listing notification events", err.Error())
		return
	}
	names := make([]string, 0, len(events))
	descriptions := make(map[string]string, len(events))
	for _, e := range events {
		names = append(names, e.Name)
		descriptions[e.Name] = e.Description
	}
	var model notificationEventsModel
	set, diags := types.SetValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	descs, diags := types.MapValueFrom(ctx, types.StringType, descriptions)
	resp.Diagnostics.Append(diags...)
	model.Names = set
	model.Descriptions = descs
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

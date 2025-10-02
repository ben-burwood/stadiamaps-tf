// Copyright (c) HashiCorp, Inc.

package provider

import (
	"context"
	"terraform-provider-stadiamaps/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &plansDataSource{}
var _ datasource.DataSourceWithConfigure = &plansDataSource{}

func NewPlansDataSource() datasource.DataSource {
	return &plansDataSource{}
}

type plansDataSource struct {
	client *client.StadiaMapsManagementApiClient
}

type plansDataSourceModel struct {
	Plans []planModel `tfsdk:"plans"`
}

type planModel struct {
	ID                   types.Int64  `tfsdk:"id"`
	Name                 types.String `tfsdk:"name"`
	Interval             types.String `tfsdk:"interval"`
	BasePrice            types.String `tfsdk:"base_price"`
	AdditionalUsagePrice types.String `tfsdk:"additional_usage_price"`
	Currency             types.String `tfsdk:"currency"`
	IncludedCredits      types.Int64  `tfsdk:"included_credits"`
}

func (d *plansDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_plans"
}

func (d *plansDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"plans": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of available plans.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":                     schema.Int64Attribute{Computed: true},
						"name":                   schema.StringAttribute{Computed: true},
						"interval":               schema.StringAttribute{Computed: true},
						"base_price":             schema.StringAttribute{Computed: true},
						"additional_usage_price": schema.StringAttribute{Computed: true},
						"currency":               schema.StringAttribute{Computed: true},
						"included_credits":       schema.Int64Attribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *plansDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state plansDataSourceModel

	plans, err := d.client.ListPlans()
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to list plans",
			err.Error(),
		)
		return
	}

	for _, p := range plans {
		state.Plans = append(state.Plans, planModel{
			ID:                   types.Int64Value(p.ID),
			Name:                 types.StringValue(p.Name),
			Interval:             types.StringValue(p.Interval),
			BasePrice:            types.StringValue(p.BasePrice),
			AdditionalUsagePrice: types.StringValue(p.AdditionalUsagePrice),
			Currency:             types.StringValue(p.Currency),
			IncludedCredits:      types.Int64Value(p.IncludedCredits),
		})
	}

	diags := resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
}

func (d *plansDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*client.StadiaMapsManagementApiClient)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			"Expected *client.StadiaMapsManagementApiClient, got: %T. Please report this issue to the provider developers.",
		)
		return
	}
	d.client = client
}

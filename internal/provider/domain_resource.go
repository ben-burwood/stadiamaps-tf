// Copyright (c) HashiCorp, Inc.

package provider

import (
	"context"
	"fmt"
	"terraform-provider-stadiamaps/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource              = &domainResource{}
	_ resource.ResourceWithConfigure = &domainResource{}
)

func NewDomainResource() resource.Resource {
	return &domainResource{}
}

type domainResourceModel struct {
	ID         types.Int64  `tfsdk:"id"`
	PropertyID types.Int64  `tfsdk:"property_id"`
	BaseDomain types.String `tfsdk:"base_domain"`
	Wildcard   types.Bool   `tfsdk:"wildcard"`
	Subdomain  types.String `tfsdk:"subdomain"`
}

type domainResource struct {
	client *client.StadiaMapsManagementApiClient
}

func (r *domainResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

func (r *domainResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Domain resource for StadiaMaps.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "primary key for the Domain",
				Computed:    true,
			},
			"property_id": schema.Int64Attribute{
				Description: "primary key for a Property",
				Required:    true,
			},
			"base_domain": schema.StringAttribute{
				Description: "must be a non-TLD domain name (e.g., example.com)",
				Required:    true,
			},
			"wildcard": schema.BoolAttribute{
				Description: "determines if the base domain is treated as *.",
				Optional:    true,
			},
			"subdomain": schema.StringAttribute{
				Description: "a subdomain prepended to the base_domain, (e.g., www.)",
				Optional:    true,
			},
		},
	}
}

func (r *domainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan domainResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain, err := r.client.CreateDomain(
		plan.PropertyID.ValueInt64(),
		plan.BaseDomain.ValueString(),
		plan.Wildcard.ValueBool(),
		plan.Subdomain.ValueString(),
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating domain",
			"Could not create domain, unexpected error: "+err.Error(),
		)
		return
	}

	plan.ID = types.Int64Value(domain.ID)
	plan.PropertyID = types.Int64Value(domain.PropertyID)
	plan.BaseDomain = types.StringValue(domain.BaseDomain)
	plan.Wildcard = types.BoolValue(domain.Wildcard)
	plan.Subdomain = types.StringValue(domain.Subdomain)

	diags := resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *domainResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state domainResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	domain, err := r.client.GetDomain(state.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Domain",
			fmt.Sprintf("Could not read domain ID %d: %s", state.ID.ValueInt64(), err.Error()),
		)
		return
	}
	state.ID = types.Int64Value(domain.ID)
	state.PropertyID = types.Int64Value(domain.PropertyID)
	state.BaseDomain = types.StringValue(domain.BaseDomain)
	state.Wildcard = types.BoolValue(domain.Wildcard)
	state.Subdomain = types.StringValue(domain.Subdomain)
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *domainResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan domainResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	domain, err := r.client.PatchDomain(plan.ID.ValueInt64(), map[string]interface{}{
		"base_domain": plan.BaseDomain.ValueString(),
		"wildcard":    plan.Wildcard.ValueBool(),
		"subdomain":   plan.Subdomain.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Error updating domain",
			fmt.Sprintf("Could not update domain ID %d: %s", plan.ID.ValueInt64(), err.Error()),
		)
		return
	}
	plan.ID = types.Int64Value(domain.ID)
	plan.PropertyID = types.Int64Value(domain.PropertyID)
	plan.BaseDomain = types.StringValue(domain.BaseDomain)
	plan.Wildcard = types.BoolValue(domain.Wildcard)
	plan.Subdomain = types.StringValue(domain.Subdomain)
	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *domainResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state domainResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteDomain(state.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error deleting domain",
			fmt.Sprintf("Could not delete domain ID %d: %s", state.ID.ValueInt64(), err.Error()),
		)
		return
	}
}

func (r *domainResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*client.StadiaMapsManagementApiClient)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.StadiaMapsManagementApiClient, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.client = client
}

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
	_ resource.Resource              = &propertyResource{}
	_ resource.ResourceWithConfigure = &propertyResource{}
)

// NewPropertyResource is a helper function to simplify the provider implementation.
func NewPropertyResource() resource.Resource {
	return &propertyResource{}
}

// propertyResourceModel maps the resource schema data for Property.
type propertyResourceModel struct {
	ID        types.Int64  `tfsdk:"id"`
	AccountID types.Int64  `tfsdk:"account_id"`
	Name      types.String `tfsdk:"name"`
}

// propertyResource is the resource implementation.
type propertyResource struct {
	client *client.StadiaMapsManagementApiClient
}

// Metadata returns the resource type name.
func (r *propertyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_property"
}

// Schema defines the schema for the Property resource.
func (r *propertyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Property correlates to an app, web or mobile. All domains and API keys are connected to a property; usage tiers are also managed at the property level.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "the primary key for the Property",
				Computed:    true,
			},
			"account_id": schema.Int64Attribute{
				Description: "your Account ID",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Property name",
				Required:    true,
			},
		},
	}
}

// Create a new resource.
func (r *propertyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan propertyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Only use the property name from the plan
	propertyName := plan.Name.ValueString()

	// Call the property client to create the property
	property, err := r.client.CreateProperty(propertyName)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating property",
			"Could not create property, unexpected error: "+err.Error(),
		)
		return
	}

	// Map response body to schema and populate Computed attribute values
	plan.ID = types.Int64Value(property.ID)
	plan.AccountID = types.Int64Value(property.AccountID)
	plan.Name = types.StringValue(property.Name)

	// Set state to fully populated data
	diags := resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Read resource information.
func (r *propertyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Get current state
	var state propertyResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get refreshed property value from API
	property, err := r.client.GetProperty(state.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Property",
			fmt.Sprintf("Could not read property ID %d: %s", state.ID.ValueInt64(), err.Error()),
		)
		return
	}

	// Overwrite state with refreshed property
	state.ID = types.Int64Value(property.ID)
	state.AccountID = types.Int64Value(property.AccountID)
	state.Name = types.StringValue(property.Name)

	// Set refreshed state
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *propertyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Get planned state
	var plan propertyResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Only update the property name
	updates := map[string]interface{}{
		"name": plan.Name.ValueString(),
	}

	// Patch the property using the client
	property, err := r.client.PatchProperty(plan.ID.ValueInt64(), updates)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error updating property",
			fmt.Sprintf("Could not update property ID %d: %s", plan.ID.ValueInt64(), err.Error()),
		)
		return
	}

	// Update state with refreshed property
	plan.ID = types.Int64Value(property.ID)
	plan.AccountID = types.Int64Value(property.AccountID)
	plan.Name = types.StringValue(property.Name)

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *propertyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Get current state
	var state propertyResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Call the client to delete the property
	err := r.client.DeleteProperty(state.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error deleting property",
			fmt.Sprintf("Could not delete property ID %d: %s", state.ID.ValueInt64(), err.Error()),
		)
		return
	}
}

// Configure adds the provider configured client to the resource.
func (r *propertyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

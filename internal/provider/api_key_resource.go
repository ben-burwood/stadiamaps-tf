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
	_ resource.Resource              = &apiKeyResource{}
	_ resource.ResourceWithConfigure = &apiKeyResource{}
)

// NewAPIKeyResource is a helper function to simplify the provider implementation.
func NewAPIKeyResource() resource.Resource {
	return &apiKeyResource{}
}

// apiKeyResourceModel maps the resource schema data for API Key.
type apiKeyResourceModel struct {
	Key        types.String `tfsdk:"key"`
	PropertyID types.Int64  `tfsdk:"property_id"`
	Kind       types.String `tfsdk:"kind"`
}

// apiKeyResource is the resource implementation.
type apiKeyResource struct {
	client *client.StadiaMapsManagementApiClient
}

// Metadata returns the resource type name.
func (r *apiKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_api_key"
}

// Schema defines the schema for the API Key resource.
func (r *apiKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "API Key resource for StadiaMaps.",
		Attributes: map[string]schema.Attribute{
			"key": schema.StringAttribute{
				Description: "the API Key itself and the primary key for the record",
				Computed:    true,
			},
			"property_id": schema.Int64Attribute{
				Description: "primary key for a Property",
				Required:    true,
			},
			"kind": schema.StringAttribute{
				Description: "value is always master",
				Computed:    true,
			},
		},
	}
}

// Create a new API key resource.
func (r *apiKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan apiKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Call the client to create the API key
	apiKey, err := r.client.CreateAPIKey(plan.PropertyID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating API key",
			"Could not create API key, unexpected error: "+err.Error(),
		)
		return
	}

	// Map response body to schema and populate Computed attribute values
	plan.Key = types.StringValue(apiKey.Key)
	plan.PropertyID = types.Int64Value(apiKey.PropertyID)
	plan.Kind = types.StringValue(apiKey.Kind)

	// Set state to fully populated data
	diags := resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Read API key resource information.
func (r *apiKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Get current state
	var state apiKeyResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get refreshed API key value from API
	apiKey, err := r.client.GetAPIKey(state.Key.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading API Key",
			fmt.Sprintf("Could not read API key %s: %s", state.Key.ValueString(), err.Error()),
		)
		return
	}

	// Overwrite state with refreshed API key
	state.Key = types.StringValue(apiKey.Key)
	state.PropertyID = types.Int64Value(apiKey.PropertyID)
	state.Kind = types.StringValue(apiKey.Kind)

	// Set refreshed state
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *apiKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError(
		"Update Not Supported",
		"The StadiaMaps API does not support updating API keys. To change an API key, please delete and recreate it.",
	)
}

func (r *apiKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Get current state
	var state apiKeyResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Call the client to delete the API key
	err := r.client.DeleteAPIKey(state.Key.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error deleting API key",
			fmt.Sprintf("Could not delete API key %s: %s", state.Key.ValueString(), err.Error()),
		)
		return
	}
}

// Configure adds the provider configured client to the resource.
func (r *apiKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

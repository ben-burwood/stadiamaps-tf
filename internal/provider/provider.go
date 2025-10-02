// Copyright (c) HashiCorp, Inc.

package provider

import (
	"context"
	"os"
	"terraform-provider-stadiamaps/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ provider.Provider = &stadiaMapsProvider{}
)

// New is a helper function to simplify provider server and testing implementation.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &stadiaMapsProvider{
			version: version,
		}
	}
}

// stadiaMapsProviderModel maps provider schema data to a Go type.
type stadiaMapsProviderModel struct {
	ApiKey types.String `tfsdk:"api_key"`
}

// stadiaMapsProvider is the provider implementation.
type stadiaMapsProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance testing.
	version string
}

// Metadata returns the provider type name.
func (p *stadiaMapsProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "stadiamaps"
	resp.Version = p.version
}

// Schema defines the provider-level schema for configuration data.
func (p *stadiaMapsProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Interact with StadiaMaps.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Description: "API key for StadiaMaps. May also be provided via STADIA_API_KEY environment variable.",
				Required:    true,
			},
		},
	}
}

func (p *stadiaMapsProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring StadiaMaps Management Client")

	var config stadiaMapsProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.ApiKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Unknown StadiaMaps API Key",
			"The provider cannot create the StadiaMaps Management Client as there is an unknown configuration value for the StadiaMaps API key. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the STADIA_API_KEY environment variable.",
		)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := os.Getenv("STADIA_API_KEY")
	if apiKey == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Missing StadiaMaps API Key",
			"The provider cannot create the StadiaMaps Management Client as there is a missing or empty value for the StadiaMaps API key. "+
				"Set the api_key value in the configuration or use the STADIA_API_KEY environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = tflog.SetField(ctx, "stadia_maps_api_key", apiKey)
	ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "stadia_maps_api_key")

	tflog.Debug(ctx, "Creating StadiaMaps client")

	// Create a new StadiaMaps client using the configuration values
	client, err := client.NewStadiaMapsManagementApiClient(apiKey)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create StadiaMaps Management Client",
			"An unexpected error occurred when creating the StadiaMaps Management Client. "+
				"If the error is not clear, please contact the provider developers.\n\n"+
				"StadiaMaps Client Error: "+err.Error(),
		)
		return
	}

	// Make the StadiaMaps client available during DataSource and Resource type Configure methods.
	resp.DataSourceData = client
	resp.ResourceData = client

	tflog.Info(ctx, "Configured StadiaMaps Management Client", map[string]any{"success": true})
}

// DataSources defines the data sources implemented in the provider.
func (p *stadiaMapsProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewPlansDataSource,
	}
}

// Resources defines the resources implemented in the provider.
func (p *stadiaMapsProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewPropertyResource,
		NewAPIKeyResource,
		NewDomainResource,
	}
}

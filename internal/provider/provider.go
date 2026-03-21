// Copyright IBM Corp. 2021, 2025
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"net/http"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jemanuels/terraform-provider-sailpoint-isc/internal/client"
    "github.com/jemanuels/terraform-provider-sailpoint-isc/internal/resources"
)

// Ensure ISCProvider satisfies various provider interfaces.
var _ provider.Provider = &ISCProvider{}
var _ provider.ProviderWithFunctions = &ISCProvider{}
var _ provider.ProviderWithEphemeralResources = &ISCProvider{}
var _ provider.ProviderWithActions = &ISCProvider{}

// ISCProvider defines the provider implementation.
type ISCProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// ISCProviderModel describes the provider data model.
type ISCProviderModel struct {
	BaseURL      types.String `tfsdk:"base_url"`
    ClientID     types.String `tfsdk:"client_id"`
    ClientSecret types.String `tfsdk:"client_secret"`
}

func (p *ISCProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "sailpoint-isc"
	resp.Version = p.version
}

func (p *ISCProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"base_url": schema.StringAttribute{
                Optional:    true,
                Description: "ISC tenant base URL. Uses SAILPOINT_BASE_URL env var if not set.",
            },
            "client_id": schema.StringAttribute{
                Optional:    true,
                Description: "OAuth2 Client ID. Uses SAILPOINT_CLIENT_ID env var if not set.",
            },
            "client_secret": schema.StringAttribute{
                Optional:    true,
                Sensitive:   true,
                Description: "OAuth2 Client Secret. Uses SAILPOINT_CLIENT_SECRET env var if not set.",
            },
		},
	}
}

func (p *ISCProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data ISCProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	baseURL := os.Getenv("SAILPOINT_BASE_URL")
    clientID := os.Getenv("SAILPOINT_CLIENT_ID")
    clientSecret := os.Getenv("SAILPOINT_CLIENT_SECRET")

    if !data.BaseURL.IsNull()      { baseURL = data.BaseURL.ValueString() }
    if !data.ClientID.IsNull()     { clientID = data.ClientID.ValueString() }
    if !data.ClientSecret.IsNull() { clientSecret = data.ClientSecret.ValueString() }

    iscClient := client.NewISCClient(baseURL, clientID, clientSecret)
    resp.DataSourceData = iscClient
    resp.ResourceData = iscClient
}

func (p *ISCProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		resources.NewSourceResource,
        resources.NewAccessProfileResource,
        resources.NewRoleResource,
        resources.NewTransformResource,
	}
}

func (p *ISCProvider) EphemeralResources(ctx context.Context) []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{
		NewExampleEphemeralResource,
	}
}

func (p *ISCProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewExampleDataSource,
	}
}

func (p *ISCProvider) Functions(ctx context.Context) []func() function.Function {
	return []func() function.Function{
		NewExampleFunction,
	}
}

func (p *ISCProvider) Actions(ctx context.Context) []func() action.Action {
	return []func() action.Action{
		NewExampleAction,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &ISCProvider{
			version: version,
		}
	}
}

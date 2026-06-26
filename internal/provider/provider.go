// Package provider implements the Terraform/OpenTofu provider for Garage.
package provider

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

var _ provider.Provider = &GarageProvider{}

const (
	maxProviderTimeoutSeconds = 300
	maxProviderRetries        = 10
)

var endpointRegexp = regexp.MustCompile(`^https?://`)

// GarageProvider implements the Terraform/OpenTofu provider for Garage.
type GarageProvider struct {
	version string
}

// GarageProviderModel holds provider configuration attributes.
type GarageProviderModel struct {
	Endpoint     types.String `tfsdk:"endpoint"`
	Token        types.String `tfsdk:"token"`
	Timeout      types.Int64  `tfsdk:"timeout"`
	MaxRetries   types.Int64  `tfsdk:"max_retries"`
	RetryMinWait types.Int64  `tfsdk:"retry_min_wait"`
	RetryMaxWait types.Int64  `tfsdk:"retry_max_wait"`
}

// New returns a factory for a Garage provider instance with the given version string.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &GarageProvider{version: version}
	}
}

// Metadata returns the provider type name and version.
func (p *GarageProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "garage"
	resp.Version = p.version
}

// Schema defines provider configuration attributes.
func (p *GarageProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage Garage S3-compatible object storage via the Admin API (v2).",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Description: "Garage Admin API endpoint URL (e.g., http://localhost:3903). " +
					"Can also be set with the GARAGE_ENDPOINT environment variable.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(endpointRegexp, "must be a valid HTTP or HTTPS URL"),
				},
			},
			"token": schema.StringAttribute{
				Description: "Garage Admin API bearer token. Can also be set with the GARAGE_TOKEN environment variable.",
				Optional:    true,
				Sensitive:   true,
			},
			"timeout": schema.Int64Attribute{
				Description: "HTTP request timeout in seconds. Defaults to 30.",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(1, maxProviderTimeoutSeconds),
				},
			},
			"max_retries": schema.Int64Attribute{
				Description: "Maximum number of retries on transient failures. Defaults to 3.",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(0, maxProviderRetries),
				},
			},
			"retry_min_wait": schema.Int64Attribute{
				Description: "Minimum wait between retries in seconds. Defaults to 1.",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"retry_max_wait": schema.Int64Attribute{
				Description: "Maximum wait between retries in seconds. Defaults to 30.",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
		},
	}
}

// Configure creates the shared Garage API client for resources and data sources.
func (p *GarageProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config GarageProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := providerStringOrEnv(config.Endpoint, "GARAGE_ENDPOINT")
	token := providerStringOrEnv(config.Token, "GARAGE_TOKEN")
	appendMissingCredentialErrors(resp, endpoint, token)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := garageClientOptionsFromConfig(config)
	client, err := garage.NewClient(endpoint, token, opts...)
	if err != nil {
		resp.Diagnostics.AddError("Unable to Create Garage API Client", err.Error())
		return
	}

	resp.DataSourceData = client
	resp.ResourceData = client
}

// Resources returns the provider's managed resource constructors.
func (p *GarageProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewBucketResource,
		NewKeyResource,
		NewBucketPermissionResource,
		NewBucketAliasResource,
	}
}

// DataSources returns the provider's data source constructors.
func (p *GarageProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewBucketDataSource,
		NewBucketsDataSource,
		NewKeyDataSource,
		NewKeysDataSource,
	}
}

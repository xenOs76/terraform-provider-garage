package provider

import (
	"os"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func providerStringOrEnv(attr types.String, envKey string) string {
	if !attr.IsNull() && !attr.IsUnknown() {
		return attr.ValueString()
	}
	return os.Getenv(envKey)
}

func appendMissingCredentialErrors(resp *provider.ConfigureResponse, endpoint, token string) {
	if endpoint == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Missing Garage API Endpoint",
			"Set endpoint in the provider configuration or GARAGE_ENDPOINT environment variable.",
		)
	}
	if token == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Missing Garage API Token",
			"Set token in the provider configuration or GARAGE_TOKEN environment variable.",
		)
	}
}

func garageClientOptionsFromConfig(config GarageProviderModel) []garage.ClientOption {
	var opts []garage.ClientOption
	if !config.Timeout.IsNull() && !config.Timeout.IsUnknown() {
		opts = append(opts, garage.WithTimeout(config.Timeout.ValueInt64()))
	}
	if !config.MaxRetries.IsNull() && !config.MaxRetries.IsUnknown() {
		opts = append(opts, garage.WithMaxRetries(int(config.MaxRetries.ValueInt64())))
	}
	if !config.RetryMinWait.IsNull() && !config.RetryMinWait.IsUnknown() &&
		!config.RetryMaxWait.IsNull() && !config.RetryMaxWait.IsUnknown() {
		opts = append(opts, garage.WithRetryWait(config.RetryMinWait.ValueInt64(), config.RetryMaxWait.ValueInt64()))
	}
	return opts
}

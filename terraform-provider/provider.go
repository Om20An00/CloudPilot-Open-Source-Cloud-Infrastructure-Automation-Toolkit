// Package provider implements the CloudPilot Terraform provider using the
// HashiCorp Terraform Plugin Framework.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	linode "github.com/om20an00/cloudpilot/sdk"
	"github.com/om20an00/cloudpilot/terraform-provider/datasources"
	"github.com/om20an00/cloudpilot/terraform-provider/resources"
)

var _ provider.Provider = (*CloudPilotProvider)(nil)

// CloudPilotProvider is the provider implementation.
type CloudPilotProvider struct{ version string }

// New returns a provider factory for the given version.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &CloudPilotProvider{version: version} }
}

type providerModel struct {
	Token  types.String `tfsdk:"token"`
	APIURL types.String `tfsdk:"api_url"`
}

func (p *CloudPilotProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudpilot"
	resp.Version = p.version
}

func (p *CloudPilotProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provision and manage Akamai Cloud (Linode) infrastructure with the CloudPilot SDK.",
		Attributes: map[string]schema.Attribute{
			"token": schema.StringAttribute{
				Description: "API personal access token. May also be set with the CLOUDPILOT_TOKEN or LINODE_TOKEN environment variable.",
				Optional:    true,
				Sensitive:   true,
			},
			"api_url": schema.StringAttribute{
				Description: "API base URL, default `" + linode.DefaultBaseURL + "`. May also be set with CLOUDPILOT_API_URL. Useful for the bundled mock server.",
				Optional:    true,
			},
		},
	}
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

func (p *CloudPilotProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Values that are not known yet (e.g. derived from another resource) cannot be used.
	if cfg.Token.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("token"), "Unknown API token",
			"The provider cannot be configured with a token that is not known until apply. Use a static value, a variable or an environment variable.")
	}
	if cfg.APIURL.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("api_url"), "Unknown API URL",
			"The provider cannot be configured with an api_url that is not known until apply.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	token := cfg.Token.ValueString()
	if token == "" {
		token = firstEnv("CLOUDPILOT_TOKEN", "LINODE_TOKEN")
	}
	apiURL := cfg.APIURL.ValueString()
	if apiURL == "" {
		apiURL = firstEnv("CLOUDPILOT_API_URL")
	}
	if apiURL == "" {
		apiURL = linode.DefaultBaseURL
	}

	if token == "" {
		resp.Diagnostics.AddAttributeError(path.Root("token"), "Missing API token",
			"Set the `token` provider attribute or the CLOUDPILOT_TOKEN (or LINODE_TOKEN) environment variable.")
		return
	}

	client := linode.NewClient(token,
		linode.WithBaseURL(apiURL),
		linode.WithUserAgent("terraform-provider-cloudpilot/"+p.version),
	)
	resp.ResourceData = client
	resp.DataSourceData = client
}

func (p *CloudPilotProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		resources.NewInstanceResource,
		resources.NewDomainResource,
	}
}

func (p *CloudPilotProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		datasources.NewInstanceDataSource,
		datasources.NewInstancesDataSource,
		datasources.NewDomainDataSource,
	}
}

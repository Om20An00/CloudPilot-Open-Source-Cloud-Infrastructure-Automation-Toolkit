package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	linode "github.com/om20an00/cloudpilot/sdk"
)

var ctx = context.Background()

func TestProviderSchemasAreValid(t *testing.T) {
	p := New("test")()

	var meta fwprovider.MetadataResponse
	p.Metadata(ctx, fwprovider.MetadataRequest{}, &meta)
	if meta.TypeName != "cloudpilot" || meta.Version != "test" {
		t.Fatalf("metadata = %+v", meta)
	}

	var ps fwprovider.SchemaResponse
	p.Schema(ctx, fwprovider.SchemaRequest{}, &ps)
	if d := ps.Schema.ValidateImplementation(ctx); d.HasError() {
		t.Fatalf("provider schema: %v", d)
	}
	if !ps.Schema.Attributes["token"].IsSensitive() {
		t.Error("token must be sensitive")
	}

	wantResources := map[string]bool{"cloudpilot_instance": false, "cloudpilot_domain": false}
	for _, f := range p.Resources(ctx) {
		r := f()
		var m resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: meta.TypeName}, &m)
		if _, ok := wantResources[m.TypeName]; !ok {
			t.Errorf("unexpected resource %q", m.TypeName)
		}
		wantResources[m.TypeName] = true
		var s resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &s)
		if d := s.Schema.ValidateImplementation(ctx); d.HasError() {
			t.Errorf("%s schema: %v", m.TypeName, d)
		}
		if _, ok := r.(resource.ResourceWithImportState); !ok {
			t.Errorf("%s must support import", m.TypeName)
		}
	}
	for name, seen := range wantResources {
		if !seen {
			t.Errorf("resource %s not registered", name)
		}
	}

	wantData := map[string]bool{"cloudpilot_instance": false, "cloudpilot_instances": false, "cloudpilot_domain": false}
	for _, f := range p.DataSources(ctx) {
		d := f()
		var m datasource.MetadataResponse
		d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: meta.TypeName}, &m)
		if _, ok := wantData[m.TypeName]; !ok {
			t.Errorf("unexpected data source %q", m.TypeName)
		}
		wantData[m.TypeName] = true
		var s datasource.SchemaResponse
		d.Schema(ctx, datasource.SchemaRequest{}, &s)
		if diags := s.Schema.ValidateImplementation(ctx); diags.HasError() {
			t.Errorf("%s schema: %v", m.TypeName, diags)
		}
	}
	for name, seen := range wantData {
		if !seen {
			t.Errorf("data source %s not registered", name)
		}
	}
}

func configure(t *testing.T, m providerModel) *fwprovider.ConfigureResponse {
	t.Helper()
	p := New("1.2.3")()
	var ps fwprovider.SchemaResponse
	p.Schema(ctx, fwprovider.SchemaRequest{}, &ps)
	st := tfsdk.State{Schema: ps.Schema, Raw: tftypes.NewValue(ps.Schema.Type().TerraformType(ctx), nil)}
	if d := st.Set(ctx, m); d.HasError() {
		t.Fatal(d)
	}
	resp := &fwprovider.ConfigureResponse{}
	p.Configure(ctx, fwprovider.ConfigureRequest{Config: tfsdk.Config{Schema: ps.Schema, Raw: st.Raw}}, resp)
	return resp
}

func clearEnv(t *testing.T) {
	for _, k := range []string{"CLOUDPILOT_TOKEN", "LINODE_TOKEN", "CLOUDPILOT_API_URL"} {
		t.Setenv(k, "")
	}
}

func TestConfigureFromAttributes(t *testing.T) {
	clearEnv(t)
	resp := configure(t, providerModel{Token: types.StringValue("abc"), APIURL: types.StringValue("http://localhost:8080/v4")})
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	c, ok := resp.ResourceData.(*linode.Client)
	if !ok || c.BaseURL() != "http://localhost:8080/v4" {
		t.Fatalf("ResourceData = %#v", resp.ResourceData)
	}
	if resp.DataSourceData != resp.ResourceData {
		t.Fatal("resources and data sources must share one client")
	}
}

func TestConfigureFromEnvironment(t *testing.T) {
	clearEnv(t)
	t.Setenv("LINODE_TOKEN", "env-token")
	t.Setenv("CLOUDPILOT_API_URL", "http://env.example/v4")
	resp := configure(t, providerModel{Token: types.StringNull(), APIURL: types.StringNull()})
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if c := resp.ResourceData.(*linode.Client); c.BaseURL() != "http://env.example/v4" {
		t.Fatalf("base url = %s", c.BaseURL())
	}
}

func TestConfigureDefaultsAndErrors(t *testing.T) {
	clearEnv(t)

	resp := configure(t, providerModel{Token: types.StringValue("abc"), APIURL: types.StringNull()})
	if resp.Diagnostics.HasError() || resp.ResourceData.(*linode.Client).BaseURL() != linode.DefaultBaseURL {
		t.Fatalf("default URL not applied: %v", resp.Diagnostics)
	}

	missing := configure(t, providerModel{Token: types.StringNull(), APIURL: types.StringNull()})
	if !missing.Diagnostics.HasError() || missing.Diagnostics.Errors()[0].Summary() != "Missing API token" {
		t.Fatalf("expected missing-token diagnostic, got %v", missing.Diagnostics)
	}

	unknown := configure(t, providerModel{Token: types.StringUnknown(), APIURL: types.StringNull()})
	if !unknown.Diagnostics.HasError() {
		t.Fatal("unknown token must be rejected")
	}
}

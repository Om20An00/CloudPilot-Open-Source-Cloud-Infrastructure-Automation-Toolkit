package datasources

import (
	"context"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/om20an00/cloudpilot/internal/mockserver"
	linode "github.com/om20an00/cloudpilot/sdk"
)

var ctx = context.Background()

func setup(t *testing.T) (*linode.Client, []linode.Instance) {
	t.Helper()
	srv := httptest.NewServer(mockserver.New(mockserver.Options{Token: "tok"}))
	t.Cleanup(srv.Close)
	c := linode.NewClient("tok", linode.WithBaseURL(srv.URL+"/v4"), linode.WithRetry(0, time.Millisecond, time.Millisecond))
	var out []linode.Instance
	for _, spec := range []struct {
		label, region string
		tags          []string
	}{
		{"web-1", "us-east", []string{"prod"}},
		{"web-2", "us-east", []string{"staging"}},
		{"db-1", "eu-west", []string{"prod", "db"}},
	} {
		i, err := c.Instances.Create(ctx, &linode.CreateInstanceRequest{Region: spec.region, Type: "g6-nanode-1", Label: spec.label, Tags: spec.tags})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, *i)
	}
	return c, out
}

func schemaOf(t *testing.T, d datasource.DataSource) schema.Schema {
	t.Helper()
	var resp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if d := resp.Schema.ValidateImplementation(ctx); d.HasError() {
		t.Fatal(d)
	}
	return resp.Schema
}

func configOf(t *testing.T, s schema.Schema, model any) tfsdk.Config {
	t.Helper()
	st := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if d := st.Set(ctx, model); d.HasError() {
		t.Fatal(d)
	}
	return tfsdk.Config{Schema: s, Raw: st.Raw}
}

func emptyState(s schema.Schema) tfsdk.State {
	return tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
}

func TestInstanceDataSource(t *testing.T) {
	c, created := setup(t)
	ds := &InstanceDataSource{client: c}
	s := schemaOf(t, ds)

	resp := &datasource.ReadResponse{State: emptyState(s)}
	ds.Read(ctx, datasource.ReadRequest{Config: configOf(t, s, instanceItem{ID: types.StringValue(strconv.Itoa(created[2].ID))})}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	var got instanceItem
	_ = resp.State.Get(ctx, &got)
	if got.Label.ValueString() != "db-1" || got.Region.ValueString() != "eu-west" || len(got.Tags) != 2 || len(got.IPv4) != 1 {
		t.Fatalf("got %+v", got)
	}

	// Unknown and invalid IDs produce diagnostics.
	for _, id := range []string{"999999", "abc"} {
		resp := &datasource.ReadResponse{State: emptyState(s)}
		ds.Read(ctx, datasource.ReadRequest{Config: configOf(t, s, instanceItem{ID: types.StringValue(id)})}, resp)
		if !resp.Diagnostics.HasError() {
			t.Errorf("id %q should error", id)
		}
	}
}

func TestInstancesDataSourceFilters(t *testing.T) {
	c, _ := setup(t)
	ds := &InstancesDataSource{client: c}
	s := schemaOf(t, ds)

	read := func(region, tag types.String) []instanceItem {
		t.Helper()
		resp := &datasource.ReadResponse{State: emptyState(s)}
		ds.Read(ctx, datasource.ReadRequest{Config: configOf(t, s, instancesModel{ID: types.StringNull(), Region: region, Tag: tag})}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		var m instancesModel
		_ = resp.State.Get(ctx, &m)
		return m.Instances
	}

	if n := len(read(types.StringNull(), types.StringNull())); n != 3 {
		t.Errorf("unfiltered = %d, want 3", n)
	}
	if n := len(read(types.StringValue("us-east"), types.StringNull())); n != 2 {
		t.Errorf("region filter = %d, want 2", n)
	}
	if got := read(types.StringNull(), types.StringValue("prod")); len(got) != 2 {
		t.Errorf("tag filter = %d, want 2", len(got))
	}
	got := read(types.StringValue("us-east"), types.StringValue("prod"))
	if len(got) != 1 || got[0].Label.ValueString() != "web-1" {
		t.Errorf("combined filter = %+v", got)
	}
	if n := len(read(types.StringValue("ap-south"), types.StringNull())); n != 0 {
		t.Errorf("no-match filter = %d, want 0", n)
	}
}

func TestDomainDataSource(t *testing.T) {
	c, _ := setup(t)
	if _, err := c.Domains.Create(ctx, &linode.CreateDomainRequest{Domain: "example.com", SOAEmail: "a@example.com", Tags: []string{"dns"}}); err != nil {
		t.Fatal(err)
	}
	ds := &DomainDataSource{client: c}
	s := schemaOf(t, ds)

	resp := &datasource.ReadResponse{State: emptyState(s)}
	ds.Read(ctx, datasource.ReadRequest{Config: configOf(t, s, domainDSModel{Domain: types.StringValue("example.com")})}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	var got domainDSModel
	_ = resp.State.Get(ctx, &got)
	if got.ID.ValueString() == "" || got.SOAEmail.ValueString() != "a@example.com" || got.Type.ValueString() != "master" {
		t.Fatalf("got %+v", got)
	}

	missing := &datasource.ReadResponse{State: emptyState(s)}
	ds.Read(ctx, datasource.ReadRequest{Config: configOf(t, s, domainDSModel{Domain: types.StringValue("nope.com")})}, missing)
	if !missing.Diagnostics.HasError() {
		t.Fatal("missing domain should produce an error")
	}
}

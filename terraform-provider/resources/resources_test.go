package resources

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/om20an00/cloudpilot/internal/mockserver"
	linode "github.com/om20an00/cloudpilot/sdk"
)

var ctx = context.Background()

func newClient(t *testing.T) *linode.Client {
	t.Helper()
	srv := httptest.NewServer(mockserver.New(mockserver.Options{Token: "tok", ProvisionDelay: 30 * time.Millisecond}))
	t.Cleanup(srv.Close)
	return linode.NewClient("tok", linode.WithBaseURL(srv.URL+"/v4"), linode.WithRetry(0, time.Millisecond, time.Millisecond))
}

func noErrors(t *testing.T, what string, d diag.Diagnostics) {
	t.Helper()
	if d.HasError() {
		t.Fatalf("%s returned errors: %v", what, d)
	}
}

func schemaOf(t *testing.T, r resource.Resource) schema.Schema {
	t.Helper()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)
	noErrors(t, "Schema", resp.Diagnostics)
	noErrors(t, "ValidateImplementation", resp.Schema.ValidateImplementation(ctx))
	return resp.Schema
}

func nullState(s schema.Schema) tfsdk.State {
	return tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
}

func planOf(t *testing.T, s schema.Schema, model any) tfsdk.Plan {
	t.Helper()
	p := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	noErrors(t, "plan.Set", p.Set(ctx, model))
	return p
}

func strSet(vals ...string) types.Set {
	s, _ := types.SetValueFrom(ctx, types.StringType, vals)
	return s
}

func TestInstanceFullLifecycle(t *testing.T) {
	client := newClient(t)
	r := &InstanceResource{client: client, pollInterval: 10 * time.Millisecond}
	s := schemaOf(t, r)

	// CREATE: label/region/type/image/tags configured, everything else unknown.
	plan := planOf(t, s, instanceModel{
		ID: types.StringUnknown(), Label: types.StringValue("web-prod"),
		Region: types.StringValue("us-east"), Type: types.StringValue("g6-nanode-1"),
		Image: types.StringValue("linode/ubuntu22.04"), RootPass: types.StringUnknown(),
		AuthorizedKeys: types.SetNull(types.StringType), Tags: strSet("prod"),
		Status: types.StringUnknown(), IPv4: types.ListUnknown(types.StringType), IPv6: types.StringUnknown(),
	})
	cresp := &resource.CreateResponse{State: nullState(s)}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, cresp)
	noErrors(t, "Create", cresp.Diagnostics)

	var created instanceModel
	noErrors(t, "state.Get", cresp.State.Get(ctx, &created))
	if created.ID.ValueString() == "" || created.Status.ValueString() != "running" {
		t.Fatalf("unexpected state after create (should wait for running): %+v", created)
	}
	if len(created.RootPass.ValueString()) < 20 {
		t.Fatalf("expected a generated root password, got %q", created.RootPass.ValueString())
	}
	if created.IPv4.IsUnknown() || created.IPv6.IsUnknown() || created.Label.ValueString() != "web-prod" {
		t.Fatalf("computed values not resolved: %+v", created)
	}

	// READ is a no-op refresh that preserves non-API values.
	rresp := &resource.ReadResponse{State: cresp.State}
	r.Read(ctx, resource.ReadRequest{State: cresp.State}, rresp)
	noErrors(t, "Read", rresp.Diagnostics)
	var read instanceModel
	_ = rresp.State.Get(ctx, &read)
	if read.RootPass.ValueString() != created.RootPass.ValueString() {
		t.Fatal("Read must preserve root_pass from state")
	}

	// UPDATE label and tags in place.
	uplan := planOf(t, s, instanceModel{
		ID: created.ID, Label: types.StringValue("web-prod-2"),
		Region: created.Region, Type: created.Type, Image: created.Image, RootPass: created.RootPass,
		AuthorizedKeys: types.SetNull(types.StringType), Tags: strSet("prod", "blue"),
		Status: types.StringUnknown(), IPv4: created.IPv4, IPv6: created.IPv6,
	})
	uresp := &resource.UpdateResponse{State: cresp.State}
	r.Update(ctx, resource.UpdateRequest{Plan: uplan, State: cresp.State}, uresp)
	noErrors(t, "Update", uresp.Diagnostics)
	var updated instanceModel
	_ = uresp.State.Get(ctx, &updated)
	if updated.Label.ValueString() != "web-prod-2" || len(updated.Tags.Elements()) != 2 || updated.ID != created.ID {
		t.Fatalf("update not applied: %+v", updated)
	}
	remote, err := client.Instances.Get(ctx, mustAtoi(t, created.ID.ValueString()))
	if err != nil || remote.Label != "web-prod-2" {
		t.Fatalf("remote not updated: %+v %v", remote, err)
	}

	// IMPORT into a fresh state, then Read populates everything.
	iresp := &resource.ImportStateResponse{State: nullState(s)}
	r.ImportState(ctx, resource.ImportStateRequest{ID: created.ID.ValueString()}, iresp)
	noErrors(t, "ImportState", iresp.Diagnostics)
	r2 := &resource.ReadResponse{State: iresp.State}
	r.Read(ctx, resource.ReadRequest{State: iresp.State}, r2)
	noErrors(t, "Read after import", r2.Diagnostics)
	var imported instanceModel
	_ = r2.State.Get(ctx, &imported)
	if imported.Label.ValueString() != "web-prod-2" || imported.Region.ValueString() != "us-east" ||
		imported.Image.ValueString() != "linode/ubuntu22.04" || imported.RootPass.ValueString() != "" {
		t.Fatalf("imported state wrong: %+v", imported)
	}

	// Import with a bad ID is rejected with a diagnostic.
	bad := &resource.ImportStateResponse{State: nullState(s)}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "not-a-number"}, bad)
	if !bad.Diagnostics.HasError() {
		t.Fatal("expected error for non-numeric import ID")
	}

	// DELETE, then Read removes the resource from state; deleting again is idempotent.
	dresp := &resource.DeleteResponse{State: uresp.State}
	r.Delete(ctx, resource.DeleteRequest{State: uresp.State}, dresp)
	noErrors(t, "Delete", dresp.Diagnostics)
	gone := &resource.ReadResponse{State: uresp.State}
	r.Read(ctx, resource.ReadRequest{State: uresp.State}, gone)
	noErrors(t, "Read after delete", gone.Diagnostics)
	if !gone.State.Raw.IsNull() {
		t.Fatal("resource should be removed from state when it no longer exists")
	}
	again := &resource.DeleteResponse{State: uresp.State}
	r.Delete(ctx, resource.DeleteRequest{State: uresp.State}, again)
	noErrors(t, "second Delete", again.Diagnostics)
}

func TestInstanceCreateSurfacesAPIErrors(t *testing.T) {
	r := &InstanceResource{client: newClient(t)}
	s := schemaOf(t, r)
	plan := planOf(t, s, instanceModel{
		ID: types.StringUnknown(), Label: types.StringUnknown(),
		Region: types.StringValue("mars-1"), Type: types.StringValue("g6-nanode-1"),
		Image: types.StringNull(), RootPass: types.StringUnknown(),
		AuthorizedKeys: types.SetNull(types.StringType), Tags: types.SetNull(types.StringType),
		Status: types.StringUnknown(), IPv4: types.ListUnknown(types.StringType), IPv6: types.StringUnknown(),
	})
	resp := &resource.CreateResponse{State: nullState(s)}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected diagnostics for an invalid region")
	}
	if d := resp.Diagnostics.Errors()[0]; d.Summary() != "Unable to create instance" || !contains(d.Detail(), "region is not valid") {
		t.Fatalf("diagnostic = %q / %q", d.Summary(), d.Detail())
	}
}

func TestDomainFullLifecycle(t *testing.T) {
	client := newClient(t)
	r := &DomainResource{client: client}
	s := schemaOf(t, r)

	plan := planOf(t, s, domainModel{
		ID: types.StringUnknown(), Domain: types.StringValue("example.com"), Type: types.StringValue("master"),
		SOAEmail: types.StringValue("admin@example.com"), Description: types.StringValue("main site"),
		Tags: strSet("dns"), TTLSec: types.Int64Unknown(), Status: types.StringUnknown(),
	})
	cresp := &resource.CreateResponse{State: nullState(s)}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, cresp)
	noErrors(t, "Create", cresp.Diagnostics)
	var created domainModel
	_ = cresp.State.Get(ctx, &created)
	if created.ID.ValueString() == "" || created.Status.ValueString() != "active" || created.TTLSec.IsUnknown() {
		t.Fatalf("created = %+v", created)
	}

	// Update: change description, clear it later, change tags.
	up := created
	up.Description = types.StringValue("renamed")
	up.Tags = strSet("dns", "prod")
	up.TTLSec = types.Int64Value(300)
	uresp := &resource.UpdateResponse{State: cresp.State}
	r.Update(ctx, resource.UpdateRequest{Plan: planOf(t, s, up), State: cresp.State}, uresp)
	noErrors(t, "Update", uresp.Diagnostics)
	var updated domainModel
	_ = uresp.State.Get(ctx, &updated)
	if updated.Description.ValueString() != "renamed" || updated.TTLSec.ValueInt64() != 300 || len(updated.Tags.Elements()) != 2 {
		t.Fatalf("updated = %+v", updated)
	}

	up.Description = types.StringNull()
	uresp2 := &resource.UpdateResponse{State: uresp.State}
	r.Update(ctx, resource.UpdateRequest{Plan: planOf(t, s, up), State: uresp.State}, uresp2)
	noErrors(t, "Update (clear description)", uresp2.Diagnostics)
	var cleared domainModel
	_ = uresp2.State.Get(ctx, &cleared)
	if !cleared.Description.IsNull() {
		t.Fatalf("description should be null after clearing, got %+v", cleared.Description)
	}

	// Import + read.
	iresp := &resource.ImportStateResponse{State: nullState(s)}
	r.ImportState(ctx, resource.ImportStateRequest{ID: created.ID.ValueString()}, iresp)
	noErrors(t, "ImportState", iresp.Diagnostics)
	rresp := &resource.ReadResponse{State: iresp.State}
	r.Read(ctx, resource.ReadRequest{State: iresp.State}, rresp)
	noErrors(t, "Read", rresp.Diagnostics)
	var imported domainModel
	_ = rresp.State.Get(ctx, &imported)
	if imported.Domain.ValueString() != "example.com" || imported.SOAEmail.ValueString() != "admin@example.com" {
		t.Fatalf("imported = %+v", imported)
	}

	// Duplicate create is surfaced as an error diagnostic.
	dup := &resource.CreateResponse{State: nullState(s)}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, dup)
	if !dup.Diagnostics.HasError() {
		t.Fatal("duplicate domain should fail")
	}

	dresp := &resource.DeleteResponse{State: uresp2.State}
	r.Delete(ctx, resource.DeleteRequest{State: uresp2.State}, dresp)
	noErrors(t, "Delete", dresp.Diagnostics)
	gone := &resource.ReadResponse{State: uresp2.State}
	r.Read(ctx, resource.ReadRequest{State: uresp2.State}, gone)
	if !gone.State.Raw.IsNull() {
		t.Fatal("domain should be removed from state after deletion")
	}
}

func TestValidators(t *testing.T) {
	check := func(v validator.String, in string, wantErr bool) {
		t.Helper()
		resp := &validator.StringResponse{}
		v.ValidateString(ctx, validator.StringRequest{ConfigValue: types.StringValue(in)}, resp)
		if resp.Diagnostics.HasError() != wantErr {
			t.Errorf("%T(%q): error=%v, want %v", v, in, resp.Diagnostics.HasError(), wantErr)
		}
	}
	for in, bad := range map[string]bool{"web-1": false, "my.server_2": false, "ab": true, "-bad-": true, "has space": true} {
		check(labelValidator, in, bad)
	}
	for in, bad := range map[string]bool{"example.com": false, "sub.example.co.uk": false, "nodot": true, "bad_domain.com": true} {
		check(domainValidator, in, bad)
	}
	check(emailValidator, "a@b.co", false)
	check(emailValidator, "nope", true)
	check(oneOf("master", "slave"), "slave", false)
	check(oneOf("master", "slave"), "primary", true)

	// null and unknown values are never validated
	resp := &validator.StringResponse{}
	labelValidator.ValidateString(ctx, validator.StringRequest{ConfigValue: types.StringNull()}, resp)
	labelValidator.ValidateString(ctx, validator.StringRequest{ConfigValue: types.StringUnknown()}, resp)
	if resp.Diagnostics.HasError() {
		t.Error("null/unknown must be skipped")
	}
}

func TestReplacementRules(t *testing.T) {
	pw := func(state, plan types.String) bool {
		resp := &stringplanmodifier.RequiresReplaceIfFuncResponse{}
		rootPassRequiresReplace(ctx, planmodifier.StringRequest{StateValue: state, PlanValue: plan}, resp)
		return resp.RequiresReplace
	}
	if pw(types.StringValue("a"), types.StringValue("a")) {
		t.Error("same password must not replace")
	}
	if !pw(types.StringValue("a"), types.StringValue("b")) {
		t.Error("changed known password must replace")
	}
	if pw(types.StringValue(""), types.StringValue("b")) || pw(types.StringNull(), types.StringValue("b")) {
		t.Error("password unknown to state (import) must update in place")
	}
	if pw(types.StringValue("a"), types.StringUnknown()) {
		t.Error("unknown plan must not replace")
	}

	keys := func(state, plan types.Set) bool {
		resp := &setplanmodifier.RequiresReplaceIfFuncResponse{}
		keysRequireReplace(ctx, planmodifier.SetRequest{StateValue: state, PlanValue: plan}, resp)
		return resp.RequiresReplace
	}
	if keys(types.SetNull(types.StringType), strSet("k")) {
		t.Error("keys unknown to state must update in place")
	}
	if !keys(strSet("k1"), strSet("k2")) {
		t.Error("changed keys must replace")
	}
}

func TestConfigureHandlesNilAndWrongType(t *testing.T) {
	r := &InstanceResource{}
	resp := &resource.ConfigureResponse{}
	r.Configure(ctx, resource.ConfigureRequest{ProviderData: nil}, resp)
	noErrors(t, "nil provider data", resp.Diagnostics)
	r.Configure(ctx, resource.ConfigureRequest{ProviderData: "wrong"}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("wrong provider data type should error")
	}
}

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	var n int
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	if n == 0 {
		t.Fatalf("bad id %q", s)
	}
	return n
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

package linode_test

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	linode "github.com/om20an00/cloudpilot/sdk"

	"github.com/om20an00/cloudpilot/internal/mockserver"
)

func newTestClient(t *testing.T) *linode.Client {
	t.Helper()
	srv := httptest.NewServer(mockserver.New(mockserver.Options{Token: "tok"}))
	t.Cleanup(srv.Close)
	return linode.NewClient("tok", linode.WithBaseURL(srv.URL+"/v4"), linode.WithRetry(0, time.Millisecond, time.Millisecond))
}

func TestInstanceLifecycle(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t)

	inst, err := c.Instances.Create(ctx, &linode.CreateInstanceRequest{
		Region: "us-east", Type: "g6-nanode-1", Image: "linode/ubuntu22.04",
		RootPass: "Sup3r-secret!", Label: "web", Tags: []string{"prod"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if inst.Label != "web" || inst.Status != "running" || len(inst.IPv4) != 1 || inst.Specs.VCPUs != 1 {
		t.Fatalf("unexpected instance %+v", inst)
	}

	got, err := c.Instances.Get(ctx, inst.ID)
	if err != nil || got.ID != inst.ID {
		t.Fatalf("get: %+v %v", got, err)
	}

	tags := []string{"prod", "blue"}
	upd, err := c.Instances.Update(ctx, inst.ID, &linode.UpdateInstanceRequest{Label: "web-2", Tags: &tags})
	if err != nil || upd.Label != "web-2" || len(upd.Tags) != 2 {
		t.Fatalf("update: %+v %v", upd, err)
	}

	empty := []string{}
	upd, err = c.Instances.Update(ctx, inst.ID, &linode.UpdateInstanceRequest{Tags: &empty})
	if err != nil || len(upd.Tags) != 0 || upd.Label != "web-2" {
		t.Fatalf("clear tags: %+v %v", upd, err)
	}

	if err := c.Instances.Shutdown(ctx, inst.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.Instances.Get(ctx, inst.ID); got.Status != "offline" {
		t.Fatalf("status after shutdown = %s", got.Status)
	}
	if err := c.Instances.Boot(ctx, inst.ID); err != nil {
		t.Fatal(err)
	}
	if err := c.Instances.Reboot(ctx, inst.ID); err != nil {
		t.Fatal(err)
	}

	list, err := c.Instances.ListAll(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %+v %v", list, err)
	}

	if err := c.Instances.Delete(ctx, inst.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Instances.Get(ctx, inst.ID); !linode.IsNotFound(err) {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestInstanceValidationErrors(t *testing.T) {
	c := newTestClient(t)
	_, err := c.Instances.Create(context.Background(), &linode.CreateInstanceRequest{Region: "mars-1", Type: "g6-nanode-1", Image: "linode/debian12"})
	if !linode.IsValidation(err) {
		t.Fatalf("want validation error, got %v", err)
	}
	var apiErr *linode.APIError
	if !asAPI(err, &apiErr) || len(apiErr.Errors) != 2 {
		t.Fatalf("want 2 field errors (region, root_pass), got %+v", apiErr)
	}
}

func asAPI(err error, target **linode.APIError) bool {
	e, ok := err.(*linode.APIError)
	if ok {
		*target = e
	}
	return ok
}

func TestBadTokenIsUnauthorized(t *testing.T) {
	srv := httptest.NewServer(mockserver.New(mockserver.Options{Token: "right"}))
	defer srv.Close()
	c := linode.NewClient("wrong", linode.WithBaseURL(srv.URL+"/v4"))
	if _, err := c.Profile.Get(context.Background()); !linode.IsUnauthorized(err) {
		t.Fatalf("want unauthorized, got %v", err)
	}
}

func TestDomainLifecycle(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t)

	d, err := c.Domains.Create(ctx, &linode.CreateDomainRequest{Domain: "example.com", SOAEmail: "admin@example.com", Tags: []string{"dns"}})
	if err != nil || d.Type != "master" || d.Status != "active" {
		t.Fatalf("create: %+v %v", d, err)
	}
	if _, err := c.Domains.Create(ctx, &linode.CreateDomainRequest{Domain: "example.com", SOAEmail: "a@b.c"}); !linode.IsValidation(err) {
		t.Fatalf("duplicate should be a validation error, got %v", err)
	}
	found, err := c.Domains.FindByName(ctx, "example.com")
	if err != nil || found == nil || found.ID != d.ID {
		t.Fatalf("FindByName: %+v %v", found, err)
	}
	if none, _ := c.Domains.FindByName(ctx, "nope.com"); none != nil {
		t.Fatal("expected nil for unknown domain")
	}
	upd, err := c.Domains.Update(ctx, d.ID, &linode.UpdateDomainRequest{Description: linode.String("main site"), TTLSec: linode.Int(300)})
	if err != nil || upd.Description != "main site" || upd.TTLSec != 300 {
		t.Fatalf("update: %+v %v", upd, err)
	}
	cleared, err := c.Domains.Update(ctx, d.ID, &linode.UpdateDomainRequest{Description: linode.String("")})
	if err != nil || cleared.Description != "" || cleared.TTLSec != 300 {
		t.Fatalf("clearing description: %+v %v", cleared, err)
	}
	if err := c.Domains.Delete(ctx, d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Domains.Get(ctx, d.ID); !linode.IsNotFound(err) {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestVolumeLifecycleAndPaginationAgainstServer(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t)

	for i := 0; i < 7; i++ {
		if _, err := c.Volumes.Create(ctx, &linode.CreateVolumeRequest{Label: "vol" + string(rune('a'+i)), Region: "us-east", Size: 10}); err != nil {
			t.Fatal(err)
		}
	}
	page, err := c.Volumes.List(ctx, &linode.ListOptions{Page: 2, PageSize: 3})
	if err != nil || len(page.Data) != 3 || page.Pages != 3 || page.Results != 7 {
		t.Fatalf("page: %+v %v", page, err)
	}
	all, err := c.Volumes.ListAll(ctx)
	if err != nil || len(all) != 7 {
		t.Fatalf("ListAll: %d %v", len(all), err)
	}
	v, err := c.Volumes.Update(ctx, all[0].ID, &linode.UpdateVolumeRequest{Label: "renamed"})
	if err != nil || v.Label != "renamed" {
		t.Fatalf("update: %+v %v", v, err)
	}
	if err := c.Volumes.Delete(ctx, all[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Volumes.Create(ctx, &linode.CreateVolumeRequest{Label: "tiny", Region: "us-east", Size: 1}); !linode.IsValidation(err) {
		t.Fatalf("want validation error for size, got %v", err)
	}
}

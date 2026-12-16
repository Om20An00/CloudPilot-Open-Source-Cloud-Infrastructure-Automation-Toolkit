// Package tests contains end-to-end tests that exercise the SDK over a real
// TCP connection against the mock API, and (optionally) the live Linode API.
package tests

import (
	"context"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/om20an00/cloudpilot/internal/mockserver"
	linode "github.com/om20an00/cloudpilot/sdk"
)

// TestEndToEndAgainstMock walks a realistic provisioning workflow.
func TestEndToEndAgainstMock(t *testing.T) {
	srv := httptest.NewServer(mockserver.New(mockserver.Options{Token: "it", ProvisionDelay: 50 * time.Millisecond}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c := linode.NewClient("it", linode.WithBaseURL(srv.URL+"/v4"))

	p, err := c.Profile.Get(ctx)
	if err != nil || p.Username == "" {
		t.Fatalf("profile: %+v %v", p, err)
	}

	// Provision 3 instances, wait until each is running.
	var ids []int
	for _, label := range []string{"app-1", "app-2", "db-1"} {
		inst, err := c.Instances.Create(ctx, &linode.CreateInstanceRequest{
			Region: "us-east", Type: "g6-standard-2", Label: label, Image: "linode/debian12",
			RootPass: "Correct-horse-9", Tags: []string{"it"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if inst.Status != linode.InstanceStatusProvisioning {
			t.Fatalf("new instance status = %s", inst.Status)
		}
		ready, err := c.Instances.WaitForStatus(ctx, inst.ID, linode.InstanceStatusRunning, 5*time.Second, 10*time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, ready.ID)
	}

	// Attach a volume and add DNS.
	vol, err := c.Volumes.Create(ctx, &linode.CreateVolumeRequest{Label: "db-data", Size: 50, LinodeID: &ids[2]})
	if err != nil || vol.Region != "us-east" || vol.LinodeID == nil || *vol.LinodeID != ids[2] {
		t.Fatalf("volume: %+v %v", vol, err)
	}
	if _, err := c.Domains.Create(ctx, &linode.CreateDomainRequest{Domain: "it.example.com", SOAEmail: "ops@example.com"}); err != nil {
		t.Fatal(err)
	}

	all, err := c.Instances.ListAll(ctx)
	if err != nil || len(all) != 3 {
		t.Fatalf("list: %d %v", len(all), err)
	}

	// Tear everything down; the account must end up empty.
	for _, id := range ids {
		if err := c.Instances.Delete(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Volumes.Delete(ctx, vol.ID); err != nil {
		t.Fatal(err)
	}
	if left, _ := c.Instances.ListAll(ctx); len(left) != 0 {
		t.Fatalf("instances left behind: %+v", left)
	}
}

// TestLiveAPIReadOnly runs only when CLOUDPILOT_LIVE_TOKEN is set. It performs
// read-only calls, so it never creates or bills for resources.
func TestLiveAPIReadOnly(t *testing.T) {
	token := os.Getenv("CLOUDPILOT_LIVE_TOKEN")
	if token == "" {
		t.Skip("set CLOUDPILOT_LIVE_TOKEN to run read-only tests against the real API")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c := linode.NewClient(token)
	if _, err := c.Profile.Get(ctx); err != nil {
		t.Fatalf("profile: %v", err)
	}
	if _, err := c.Instances.ListAll(ctx); err != nil {
		t.Fatalf("list instances: %v", err)
	}
	if _, err := c.Domains.ListAll(ctx); err != nil {
		t.Fatalf("list domains: %v", err)
	}
}

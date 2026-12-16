// Example: provision, inspect and delete an instance with the CloudPilot Go SDK.
//
//	CLOUDPILOT_TOKEN=demo CLOUDPILOT_API_URL=http://127.0.0.1:8080/v4 go run ./examples/sdk
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	linode "github.com/om20an00/cloudpilot/sdk"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	opts := []linode.Option{}
	if u := os.Getenv("CLOUDPILOT_API_URL"); u != "" {
		opts = append(opts, linode.WithBaseURL(u))
	}
	client := linode.NewClient(os.Getenv("CLOUDPILOT_TOKEN"), opts...)

	instance, err := client.Instances.Create(ctx, &linode.CreateInstanceRequest{
		Region:   "us-east",
		Type:     "g6-nanode-1",
		Image:    "linode/ubuntu22.04",
		RootPass: "change-me-Str0ng!",
		Label:    "sdk-example",
	})
	if err != nil {
		log.Fatalf("create: %v", err)
	}
	fmt.Printf("created instance %d (%s), status=%s\n", instance.ID, instance.Label, instance.Status)

	if instance, err = client.Instances.WaitForStatus(ctx, instance.ID, linode.InstanceStatusRunning, 5*time.Minute, 3*time.Second); err != nil {
		log.Fatalf("wait: %v", err)
	}
	fmt.Printf("instance is running at %v\n", instance.IPv4)

	all, err := client.Instances.ListAll(ctx) // follows pagination automatically
	if err != nil {
		log.Fatalf("list: %v", err)
	}
	fmt.Printf("account has %d instance(s)\n", len(all))

	if err := client.Instances.Delete(ctx, instance.ID); err != nil {
		if linode.IsNotFound(err) {
			return
		}
		log.Fatalf("delete: %v", err)
	}
	fmt.Println("deleted")
}

// Package linode is a small, dependency-free Go SDK for the Akamai Cloud
// (Linode) REST API v4.
//
// It provides an authenticated HTTP client with context support, automatic
// retries with exponential backoff and jitter, rate-limit (HTTP 429) handling,
// generic pagination helpers and typed, structured errors.
//
//	client := linode.NewClient(os.Getenv("LINODE_TOKEN"))
//	instance, err := client.Instances.Create(ctx, &linode.CreateInstanceRequest{
//	    Region: "us-east",
//	    Type:   "g6-nanode-1",
//	    Image:  "linode/ubuntu22.04",
//	    RootPass: "a-strong-password",
//	})
package linode

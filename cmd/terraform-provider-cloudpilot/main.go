// Command terraform-provider-cloudpilot is the CloudPilot Terraform provider plugin.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	provider "github.com/om20an00/cloudpilot/terraform-provider"
)

// Set at build time via -ldflags.
var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider with support for debuggers such as delve")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/om20an00/cloudpilot",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err.Error())
	}
}

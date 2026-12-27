// The Terraform provider for the config of a Limentin gateway.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/Limentin/iac/internal/provider"
	framework "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

// Set by the build of a release.
var version = "dev"

func main() {
	isDebug := flag.Bool("debug", false, "wait for a debugger")
	flag.Parse()
	limentin, err := provider.New(version)
	if err != nil {
		log.Fatal(err)
	}
	options := providerserver.ServeOpts{Address: "registry.terraform.io/limentin/limentin", Debug: *isDebug}
	fresh := func() framework.Provider { return limentin }
	if err := providerserver.Serve(context.Background(), fresh, options); err != nil {
		log.Fatal(err)
	}
}

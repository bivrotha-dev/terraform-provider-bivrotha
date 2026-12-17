package main

import (
	"context"
	"flag"
	"log"

	"github.com/bivrotha-dev/terraform-provider-bivrotha/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var version = "dev" // set by goreleaser

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run with support for debuggers like delve")
	flag.Parse()
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/bivrotha-dev/bivrotha",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}

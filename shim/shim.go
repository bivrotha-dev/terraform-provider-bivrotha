// Package shim exposes the provider constructor outside internal/, for the Pulumi bridge (sdk/pulumi).
package shim

import (
	"github.com/bivrotha-dev/terraform-provider-bivrotha/internal/provider"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
)

// New returns the Terraform provider factory for the given version.
func New(version string) func() fwprovider.Provider { return provider.New(version) }

// terraform-provider-clusterconn is a small, hand-written, unpublished
// Terraform/OpenTofu provider used only inside this project. It stands in
// for a real provider like `helm`, whose provider block needs a value
// (cluster endpoint, token, etc.) that only exists after another module's
// resources have already been applied - here, foo-module's output.
//
// It is wired up via Terraform CLI `filesystem_mirror`, not a real registry,
// so there is nothing to publish and no network access is required to use it.
// See ../../README.md and ../../provider-mirror.tfrc for how that works.
package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/example/terraform-provider-clusterconn/internal/provider"
)

func main() {
	err := providerserver.Serve(context.Background(), provider.New, providerserver.ServeOpts{
		// This address is never actually used to look anything up in a
		// registry when the provider is wired up via dev_overrides - it
		// just needs to be a syntactically valid provider source address
		// matching what bar-module's required_providers block declares.
		Address: "local/demo/clusterconn",
	})
	if err != nil {
		log.Fatal(err.Error())
	}
}

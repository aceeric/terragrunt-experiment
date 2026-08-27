package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ provider.Provider = &clusterconnProvider{}
)

// clusterconnProvider stands in for a real provider (like `helm`) whose
// configuration needs a value that only exists after another module's
// resources have been applied - e.g. an EKS cluster's endpoint or auth
// token, which foo-module's random+file-based output simulates here.
//
// It has exactly one resource, clusterconn_testme (see resource_testme.go),
// which exists ONLY to make the provider "used" by the configuration - see
// the README caveat: Terraform/OpenTofu never calls Configure() at all on a
// provider block that nothing references.
type clusterconnProvider struct{}

// clusterconnProviderModel maps the provider block's schema to Go.
type clusterconnProviderModel struct {
	InputVal types.Int64 `tfsdk:"input_val"`
}

// New returns a factory function, as required by providerserver.Serve.
func New() provider.Provider {
	return &clusterconnProvider{}
}

func (p *clusterconnProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "clusterconn"
}

func (p *clusterconnProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Simulated provider standing in for something like `helm`: its configuration needs a value that only exists after another module (foo-module) has been applied.",
		Attributes: map[string]schema.Attribute{
			"input_val": schema.Int64Attribute{
				Required:    true,
				Description: "Stand-in for a real value like a cluster endpoint/token. Set directly from bar-module's var.input_val, which itself comes from foo-module's output via terragrunt's dependency block - so by the time bar-module's plan/apply runs, it is already a fully known value, not something that would otherwise be 'known after apply'.",
			},
		},
	}
}

// Configure runs once, before any resource in this provider is planned or
// applied. This is the step that fails in the classic "helm provider can't
// be configured because the EKS cluster doesn't exist yet" problem, when
// the value comes from a resource attribute in the *same* Terraform run.
// Here it always succeeds, because `input_val` arrives as an ordinary,
// already-resolved input variable - the dependency on foo-module's real
// output was already satisfied one layer up, by terragrunt, before
// Terraform was even invoked for bar-module.
func (p *clusterconnProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data clusterconnProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	inputVal := data.InputVal.ValueInt64()

	// Prominent, deliberately loud proof that this code actually ran and
	// what value it actually received. tflog.Debug only surfaces when
	// Terraform's log level is DEBUG or more verbose (i.e. TF_LOG=DEBUG or
	// TF_LOG=TRACE); it's silently dropped at INFO/WARN/ERROR or when
	// TF_LOG is unset, same as any other provider log line.
	tflog.Debug(ctx, fmt.Sprintf("ZZZZZZZZZZZZZZZZZ var.input_val = %d", inputVal))

	// Hand the value down to resources - see resource_testme.go.
	resp.ResourceData = inputVal
}

// Resources returns clusterconn_testme - see resource_testme.go. This is
// the one resource in the provider, kept intentionally trivial; its only
// real job is to make the provider "used" so Configure() actually runs.
func (p *clusterconnProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewTestmeResource,
	}
}

func (p *clusterconnProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}

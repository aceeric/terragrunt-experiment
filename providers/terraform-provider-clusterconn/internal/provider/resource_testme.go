package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource              = &testmeResource{}
	_ resource.ResourceWithConfigure = &testmeResource{}
)

// testmeResource exists for exactly one reason: to make the clusterconn
// provider "used" by the configuration, so Terraform actually calls
// Configure() on it (see the README caveat - a provider block with nothing
// referencing it is never configured at all). Its input_val attribute
// echoes back whatever the provider was configured with, as a second,
// state-visible way to confirm the value actually arrived (alongside the
// TF_LOG=DEBUG line printed in Configure()).
type testmeResource struct {
	inputVal int64
}

type testmeResourceModel struct {
	ID       types.String `tfsdk:"id"`
	InputVal types.Int64  `tfsdk:"input_val"`
}

func NewTestmeResource() resource.Resource {
	return &testmeResource{}
}

func (r *testmeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_testme"
}

func (r *testmeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Exists only to force Terraform to actually configure the clusterconn provider. Has no arguments of its own - input_val is computed, echoing back whatever the provider was configured with.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"input_val": schema.Int64Attribute{
				Computed:    true,
				Description: "The provider's configured input_val, echoed back here as proof it was actually received by running code (not just parsed as HCL).",
			},
		},
	}
}

// Configure receives whatever the provider's Configure method put into
// resp.ResourceData - here, the resolved input_val.
func (r *testmeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	v, ok := req.ProviderData.(int64)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected provider data type",
			fmt.Sprintf("Expected int64, got: %T", req.ProviderData),
		)
		return
	}
	r.inputVal = v
}

func (r *testmeResource) Create(ctx context.Context, _ resource.CreateRequest, resp *resource.CreateResponse) {
	data := testmeResourceModel{
		ID:       types.StringValue("testme"),
		InputVal: types.Int64Value(r.inputVal),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *testmeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data testmeResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *testmeResource) Update(ctx context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	data := testmeResourceModel{
		ID:       types.StringValue("testme"),
		InputVal: types.Int64Value(r.inputVal),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *testmeResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
	// Nothing to clean up - no real side effects.
}

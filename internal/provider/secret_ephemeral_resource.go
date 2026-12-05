// SPDX-FileCopyrightText: The terraform-provider-pasejo Authors
// SPDX-License-Identifier: 0BSD

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/metio/terraform-provider-pasejo/internal/pasejo"
)

var _ ephemeral.EphemeralResourceWithConfigure = &secretEphemeralResource{}

type secretEphemeralResource struct {
	client *pasejo.Client
}

func newSecretEphemeralResource() ephemeral.EphemeralResource {
	return &secretEphemeralResource{}
}

func (r *secretEphemeralResource) Metadata(_ context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_secret"
}

func (r *secretEphemeralResource) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a value from a secret in a pasejo store. The value is never written to the state or the plan.",
		MarkdownDescription: "Reads a value from a secret in a pasejo store. " +
			"The value is never written to the state or the plan.",
		Attributes: map[string]schema.Attribute{
			"secret": schema.StringAttribute{
				MarkdownDescription: secretDescription,
				Required:            true,
			},
			"store": schema.StringAttribute{
				MarkdownDescription: storeDescription,
				Optional:            true,
			},
			"line": schema.Int64Attribute{
				MarkdownDescription: lineDescription,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.NoneOf(0),
					int64validator.ConflictsWith(path.MatchRoot("field")),
				},
			},
			"field": schema.StringAttribute{
				MarkdownDescription: fieldDescription,
				Optional:            true,
			},
			"value": schema.StringAttribute{
				MarkdownDescription: valueDescription,
				Computed:            true,
				Sensitive:           true,
			},
		},
	}
}

func (r *secretEphemeralResource) Configure(_ context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	client, diags := clientFrom(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	r.client = client
}

func (r *secretEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var model secretModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !model.known() {
		model.Value = types.StringUnknown()
	} else {
		resp.Diagnostics.Append(resolve(ctx, r.client, &model)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	resp.Diagnostics.Append(resp.Result.Set(ctx, &model)...)
}

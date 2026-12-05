// SPDX-FileCopyrightText: The terraform-provider-pasejo Authors
// SPDX-License-Identifier: 0BSD

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/metio/terraform-provider-pasejo/internal/pasejo"
)

var _ datasource.DataSourceWithConfigure = &secretDataSource{}

type secretDataSource struct {
	client *pasejo.Client
}

func newSecretDataSource() datasource.DataSource {
	return &secretDataSource{}
}

func (d *secretDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_secret"
}

func (d *secretDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a value from a secret in a pasejo store. The value is written to the state in plain text; " +
			"prefer the ephemeral resource pasejo_secret wherever the value is used in an ephemeral context.",
		MarkdownDescription: "Reads a value from a secret in a pasejo store. " +
			"**The value is written to the state in plain text**, like every attribute of a data source; " +
			"`sensitive` only hides it from the plan output. Prefer the ephemeral resource `pasejo_secret` " +
			"wherever the value goes to a provider block, a write-only attribute or another ephemeral context.",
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
				MarkdownDescription: valueDescription + " Stored in the state in plain text.",
				Computed:            true,
				Sensitive:           true,
			},
		},
	}
}

func (d *secretDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client, diags := clientFrom(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	d.client = client
}

func (d *secretDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model secretModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resolve(ctx, d.client, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// SPDX-FileCopyrightText: The terraform-provider-pasejo Authors
// SPDX-License-Identifier: 0BSD

// Package provider implements the pasejo provider for OpenTofu.
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/metio/terraform-provider-pasejo/internal/pasejo"
)

var (
	_ provider.Provider                       = &pasejoProvider{}
	_ provider.ProviderWithEphemeralResources = &pasejoProvider{}
)

type pasejoProvider struct {
	version string
}

type providerModel struct {
	Binary types.String `tfsdk:"binary"`
	Config types.String `tfsdk:"config"`
	Store  types.String `tfsdk:"store"`
}

// New returns a constructor of the provider for the given release version.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &pasejoProvider{version: version}
	}
}

func (p *pasejoProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "pasejo"
	resp.Version = p.version
}

func (p *pasejoProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads secrets from pasejo stores by running `pasejo secret resolve`.",
		MarkdownDescription: "Reads secrets from [pasejo](https://pasejo.org/) stores by running " +
			"`pasejo secret resolve` on the machine that runs OpenTofu.",
		Attributes: map[string]schema.Attribute{
			"binary": schema.StringAttribute{
				Description:         "The pasejo executable, a path or a name looked up on PATH. Defaults to pasejo.",
				MarkdownDescription: "The pasejo executable, a path or a name looked up on `PATH`. Defaults to `pasejo`.",
				Optional:            true,
			},
			"config": schema.StringAttribute{
				Description: "The pasejo configuration file, passed to pasejo as PASEJO_CONFIG. " +
					"Without it pasejo reads PASEJO_CONFIG from the environment, else its default configuration file.",
				MarkdownDescription: "The pasejo configuration file, passed to pasejo as `PASEJO_CONFIG`. " +
					"Without it pasejo reads `PASEJO_CONFIG` from the environment, else its default configuration file.",
				Optional: true,
			},
			"store": schema.StringAttribute{
				Description: "The store of secrets that name no store, passed to pasejo as --store. " +
					"Without it pasejo uses PASEJO_DEFAULT_STORE, else the configured default store, else the first store.",
				MarkdownDescription: "The store of secrets that name no store, passed to pasejo as `--store`. " +
					"Without it pasejo uses `PASEJO_DEFAULT_STORE`, else the configured default store, else the first store.",
				Optional: true,
			},
		},
	}
}

func (p *pasejoProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client := &pasejo.Client{
		Binary: config.Binary.ValueString(),
		Config: config.Config.ValueString(),
		Store:  config.Store.ValueString(),
	}
	resp.DataSourceData = client
	resp.EphemeralResourceData = client
}

func (p *pasejoProvider) Resources(context.Context) []func() resource.Resource {
	return nil
}

func (p *pasejoProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newSecretDataSource}
}

func (p *pasejoProvider) EphemeralResources(context.Context) []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{newSecretEphemeralResource}
}

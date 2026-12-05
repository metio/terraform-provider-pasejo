// SPDX-FileCopyrightText: The terraform-provider-pasejo Authors
// SPDX-License-Identifier: 0BSD

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/metio/terraform-provider-pasejo/internal/pasejo"
)

// secretModel is the configuration and result of both the ephemeral
// resource and the data source.
type secretModel struct {
	Secret types.String `tfsdk:"secret"`
	Store  types.String `tfsdk:"store"`
	Line   types.Int64  `tfsdk:"line"`
	Field  types.String `tfsdk:"field"`
	Value  types.String `tfsdk:"value"`
}

// The descriptions both schemas share.
const (
	secretDescription = "The path of the secret in its store."
	storeDescription  = "The store that holds the secret. Defaults to the provider's store."
	lineDescription   = "The line of the secret to read, counted from 1; negative numbers count from the end, -1 being the last line. " +
		"Conflicts with field. Without line and field, the first line is read, where pasejo keeps the password."
	fieldDescription = "The key of a `key: value` line of the secret whose value to read. Conflicts with line."
	valueDescription = "The value read from the secret."
)

// known reports whether every argument of the model is known, which pasejo
// needs to look the secret up.
func (m secretModel) known() bool {
	return !m.Secret.IsUnknown() && !m.Store.IsUnknown() && !m.Line.IsUnknown() && !m.Field.IsUnknown()
}

// reference is the model's argument in the shape pasejo reads.
func (m secretModel) reference() pasejo.Reference {
	return pasejo.Reference{
		Secret: m.Secret.ValueString(),
		Store:  m.Store.ValueStringPointer(),
		Line:   m.Line.ValueInt64Pointer(),
		Field:  m.Field.ValueStringPointer(),
	}
}

// resolve reads the value the model names into the model.
func resolve(ctx context.Context, client *pasejo.Client, model *secretModel) diag.Diagnostics {
	var diags diag.Diagnostics
	const name = "value"
	values, err := client.Resolve(ctx, map[string]pasejo.Reference{name: model.reference()})
	if err != nil {
		diags.AddError(fmt.Sprintf("Could not read secret %q", model.Secret.ValueString()), err.Error())
		return diags
	}
	model.Value = types.StringValue(values[name])
	return diags
}

// clientFrom reads the client the provider configured.
func clientFrom(data any) (*pasejo.Client, diag.Diagnostics) {
	var diags diag.Diagnostics
	if data == nil {
		return nil, diags
	}
	client, ok := data.(*pasejo.Client)
	if !ok {
		diags.AddError("Unexpected provider data", fmt.Sprintf("Expected *pasejo.Client, got %T.", data))
	}
	return client, diags
}

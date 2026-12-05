// SPDX-FileCopyrightText: The terraform-provider-pasejo Authors
// SPDX-License-Identifier: 0BSD

package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func server(t *testing.T) tfprotov6.ProviderServer {
	t.Helper()
	s, err := providerserver.NewProtocol6WithError(New("test")())()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSchemaOffersTheSecretAsEphemeralResourceAndDataSource(t *testing.T) {
	resp, err := server(t).GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		t.Errorf("diagnostic: %s: %s", d.Summary, d.Detail)
	}
	for kind, schemas := range map[string]map[string]*tfprotov6.Schema{
		"ephemeral resource": resp.EphemeralResourceSchemas,
		"data source":        resp.DataSourceSchemas,
	} {
		s, ok := schemas["pasejo_secret"]
		if !ok {
			t.Errorf("no %s pasejo_secret", kind)
			continue
		}
		attributes := map[string]*tfprotov6.SchemaAttribute{}
		for _, a := range s.Block.Attributes {
			attributes[a.Name] = a
		}
		if a := attributes["secret"]; a == nil || !a.Required {
			t.Errorf("%s: secret is not required", kind)
		}
		for _, name := range []string{"store", "line", "field"} {
			if a := attributes[name]; a == nil || !a.Optional {
				t.Errorf("%s: %s is not optional", kind, name)
			}
		}
		if a := attributes["value"]; a == nil || !a.Computed || !a.Sensitive {
			t.Errorf("%s: value is not computed and sensitive", kind)
		}
	}
	if len(resp.ResourceSchemas) != 0 {
		t.Errorf("resources = %v, want none", resp.ResourceSchemas)
	}
}

func secretConfig(t *testing.T, line, field tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	objectType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"secret": tftypes.String,
		"store":  tftypes.String,
		"line":   tftypes.Number,
		"field":  tftypes.String,
		"value":  tftypes.String,
	}}
	value, err := tfprotov6.NewDynamicValue(objectType, tftypes.NewValue(objectType, map[string]tftypes.Value{
		"secret": tftypes.NewValue(tftypes.String, "database"),
		"store":  tftypes.NewValue(tftypes.String, nil),
		"line":   line,
		"field":  field,
		"value":  tftypes.NewValue(tftypes.String, nil),
	}))
	if err != nil {
		t.Fatal(err)
	}
	return &value
}

func TestValidationRefusesLineZeroAndLineWithField(t *testing.T) {
	noLine := tftypes.NewValue(tftypes.Number, nil)
	noField := tftypes.NewValue(tftypes.String, nil)
	cases := map[string]struct {
		line, field tftypes.Value
		valid       bool
	}{
		"first line by default": {noLine, noField, true},
		"last line":             {tftypes.NewValue(tftypes.Number, -1), noField, true},
		"field":                 {noLine, tftypes.NewValue(tftypes.String, "username"), true},
		"line zero":             {tftypes.NewValue(tftypes.Number, 0), noField, false},
		"line and field":        {tftypes.NewValue(tftypes.Number, 2), tftypes.NewValue(tftypes.String, "username"), false},
	}
	s := server(t)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			config := secretConfig(t, c.line, c.field)
			ephemeralResp, err := s.ValidateEphemeralResourceConfig(context.Background(), &tfprotov6.ValidateEphemeralResourceConfigRequest{
				TypeName: "pasejo_secret",
				Config:   config,
			})
			if err != nil {
				t.Fatal(err)
			}
			dataResp, err := s.ValidateDataResourceConfig(context.Background(), &tfprotov6.ValidateDataResourceConfigRequest{
				TypeName: "pasejo_secret",
				Config:   config,
			})
			if err != nil {
				t.Fatal(err)
			}
			for kind, diags := range map[string][]*tfprotov6.Diagnostic{
				"ephemeral resource": ephemeralResp.Diagnostics,
				"data source":        dataResp.Diagnostics,
			} {
				if valid := len(diags) == 0; valid != c.valid {
					t.Errorf("%s: valid = %t, want %t (diagnostics %v)", kind, valid, c.valid, diags)
				}
			}
		})
	}
}

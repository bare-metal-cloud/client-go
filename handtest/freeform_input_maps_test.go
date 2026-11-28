// Free-form input maps (BAR-3565). This file lives in handtest/ so that it
// survives client regeneration (scripts/generate.sh never touches this
// directory), but unlike the other files here it carries no build tag: it
// needs no network and must run everywhere.
//
// It proves the free-form input maps: swag writes a Go
// `map[string]any` field as an empty `additionalProperties: {}` schema, which
// openapi-generator turned into `map[string]map[string]interface{}`. With that
// type a caller could not send {"input":{"domain":"apps.example.com"}}, so a
// catalog app could not be installed with a form value from the Go SDK.
// scripts/normalize-spec.py rewrites the empty schema to `true`, and the
// generated field becomes map[string]interface{}.
package handtest

import (
	"encoding/json"
	"reflect"
	"testing"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

func TestFreeFormInputMapsMarshalFlatValues(t *testing.T) {
	cases := []struct {
		name  string
		field string
		value interface{}
	}{
		{
			name:  "HandlersDeploykitResolveRequest.input (resolve + install)",
			field: "input",
			value: withInput(t, map[string]interface{}{"domain": "x"}),
		},
		{
			name:  "HandlersResolveRequirementRequest.payload",
			field: "payload",
			value: withPayload(t, map[string]interface{}{"domain": "x"}),
		},
		{
			name:  "ServicesConsequence.evidence",
			field: "evidence",
			value: withEvidence(t, map[string]interface{}{"domain": "x"}),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.value)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			want := `{"` + tc.field + `":{"domain":"x"}}`
			if string(got) != want {
				t.Fatalf("marshalled JSON\n got: %s\nwant: %s", got, want)
			}
		})
	}
}

// The generated setters return no value, so each helper sets the field on a
// fresh request and hands the object back.
func withInput(t *testing.T, in map[string]interface{}) interface{} {
	t.Helper()
	req := openapiclient.NewHandlersDeploykitResolveRequest()
	req.SetInput(in)
	return req
}

func withPayload(t *testing.T, in map[string]interface{}) interface{} {
	t.Helper()
	req := openapiclient.NewHandlersResolveRequirementRequest()
	req.SetPayload(in)
	return req
}

func withEvidence(t *testing.T, in map[string]interface{}) interface{} {
	t.Helper()
	req := openapiclient.NewServicesConsequence()
	req.SetEvidence(in)
	return req
}

// A round trip proves the wire value is read back as a flat map too, and that
// mixed values (string, number, bool, nested) survive: "any value" is the point.
func TestFreeFormInputRoundTripsFlatAndMixedValues(t *testing.T) {
	in := map[string]interface{}{
		"domain":   "apps.example.com",
		"replicas": float64(2),
		"tls":      true,
		"nested":   map[string]interface{}{"k": "v"},
		"list":     []interface{}{"a", "b"},
	}
	wire, err := json.Marshal(withInput(t, in))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back openapiclient.HandlersDeploykitResolveRequest
	if err := json.Unmarshal(wire, &back); err != nil {
		t.Fatalf("unmarshal %s: %v", wire, err)
	}
	got := back.GetInput()
	for key, want := range in {
		if !reflect.DeepEqual(got[key], want) {
			t.Errorf("input[%q]: got %#v, want %#v", key, got[key], want)
		}
	}
	if len(got) != len(in) {
		t.Errorf("input has %d keys, want %d", len(got), len(in))
	}
}

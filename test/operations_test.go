package test

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/open-and-sustainable/jacquard"
)

func TestCheckerComputedReport(t *testing.T) {
	data, err := os.ReadFile("fixtures/check_input.json")
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := jacquard.CheckJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := jacquard.ValidateOutput(string(encoded)); err != nil {
		t.Fatal(err)
	}
	var got jacquard.Output
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	expectedData, err := os.ReadFile("fixtures/check_output.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected jacquard.Output
	if err := json.Unmarshal(expectedData, &expected); err != nil {
		t.Fatal(err)
	}
	expected.JacquardVersion = got.JacquardVersion
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("computed report differs from independently stated fixture:\ngot %+v\nwant %+v", got, expected)
	}
	if !got.Format.Valid || got.Summary.Claims != 5 || got.Summary.Supported != 5 || len(got.Claims) != 5 {
		t.Fatalf("computed report: %+v", got)
	}
	if got.Claims[2].LiteralCounts[0] != "3" || got.Claims[3].ParsedAmount.Value != "150000000" {
		t.Fatalf("numeric support: %+v", got.Claims)
	}
	for _, claim := range got.Claims {
		if !claim.Quote.Exact || len(claim.Quote.Occurrences) != 1 {
			t.Fatalf("exact source occurrences: %+v", claim)
		}
	}
	var input jacquard.Input
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatal(err)
	}
	typed, err := jacquard.Check(input)
	if err != nil || !reflect.DeepEqual(typed, got) {
		t.Fatalf("typed/JSON parity: %+v %+v %v", typed, got, err)
	}
}

func TestAuditPublicAPI(t *testing.T) {
	data, err := os.ReadFile("fixtures/funnel_input.json")
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := jacquard.AuditSizesJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := jacquard.ValidateFunnelOutput(string(encoded)); err != nil {
		t.Fatal(err)
	}
	var input jacquard.FunnelInput
	var got jacquard.FunnelOutput
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	typed, err := jacquard.AuditSizes(input)
	if err != nil || !reflect.DeepEqual(typed, got) {
		t.Fatalf("typed/JSON audit parity: %+v %+v %v", typed, got, err)
	}
	expectedData, err := os.ReadFile("fixtures/funnel_output.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected jacquard.FunnelOutput
	if err := json.Unmarshal(expectedData, &expected); err != nil {
		t.Fatal(err)
	}
	expected.JacquardVersion = got.JacquardVersion
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("computed audit differs from expected population counts: %+v %+v", got, expected)
	}
}

func Example_check() {
	input := jacquard.Input{
		Document:   jacquard.Document{ID: "example", Language: "en", Text: "Three volunteers attended."},
		Extraction: json.RawMessage(`{"participants":{"value":3,"qualification":"exact","evidence":"Three volunteers attended."}}`),
		Contract:   jacquard.Contract{ID: "participants", LanguageTable: "en", Schema: json.RawMessage(`true`), Claims: []jacquard.ClaimRule{{Path: "#/participants", Kind: "count"}}},
	}
	report, err := jacquard.Check(input)
	if err != nil {
		panic(err)
	}
	fmt.Println(report.Format.Valid, report.Summary.Claims, report.Claims[0].Status, report.Claims[0].LiteralCounts[0])
	// Output:
	// true 1 supported 3
}

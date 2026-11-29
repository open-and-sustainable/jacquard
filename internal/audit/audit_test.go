package audit

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/open-and-sustainable/jacquard/internal/contract"
	"github.com/open-and-sustainable/jacquard/internal/validation"
)

func TestComputedAuditCells(t *testing.T) {
	data, err := os.ReadFile("../../test/fixtures/funnel_input.json")
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := SizesJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := validation.ValidateFunnelOutput(string(encoded)); err != nil {
		t.Fatal(err)
	}
	var got contract.FunnelOutput
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	wantCutoffs := []json.Number{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}
	if !reflect.DeepEqual(got.Cutoffs["size"], wantCutoffs) || len(got.Cells) != 26 {
		t.Fatalf("cutoffs/cells: %+v", got)
	}
	want := map[string]int{"input/missing": 1, "input/unparsed": 1, "input/zero": 1, "input/positive_decile_01": 2, "input/positive_decile_10": 2, "retained/zero": 1, "retained/positive_decile_01": 1}
	for _, cell := range got.Cells {
		if cell.Count != want[cell.Stage+"/"+cell.Bucket] {
			t.Errorf("cell %+v", cell)
		}
	}
	for i := 0; i < 10; i++ {
		next, err := SizesJSON(data)
		if err != nil || !bytes.Equal(encoded, next) {
			t.Fatal("audit output is not reproducible")
		}
	}
}

func TestAuditTiesEmptyReferencesAndPrecision(t *testing.T) {
	input := contract.FunnelInput{Stages: []string{"input"}, ReferenceValues: map[string][]json.Number{"size": {"2", "2", "9"}}, Items: []contract.FunnelItem{{ID: "a", Values: map[string][]contract.Measurement{"size": {{State: "parsed", Value: number("9")}, {State: "parsed", Value: number("9")}}}, PassedStages: []string{"input"}}}}
	before, _ := json.Marshal(input)
	got, err := Sizes(input)
	if err != nil {
		t.Fatal(err)
	}
	after, _ := json.Marshal(input)
	if !bytes.Equal(before, after) {
		t.Fatal("audit modified its input")
	}
	if !reflect.DeepEqual(got.Cutoffs["size"], []json.Number{"2", "2", "2", "2", "2", "2", "9", "9", "9", "9"}) || got.Cells[9].Bucket != "positive_decile_07" || got.Cells[9].Count != 1 {
		t.Fatalf("ties: %+v", got)
	}
	input.ReferenceValues["size"] = []json.Number{"9007199254740992", "9007199254740993"}
	input.Items[0].Values["size"][0].Value = number("9007199254740993")
	input.Items[0].Values["size"] = input.Items[0].Values["size"][:1]
	got, err = Sizes(input)
	if err != nil || got.Cells[8].Count != 1 {
		t.Fatalf("arbitrary precision: %+v %v", got, err)
	}
	input.ReferenceValues["size"] = []json.Number{"0"}
	input.Items[0].Values["size"] = []contract.Measurement{{State: "parsed", Value: number("0")}}
	got, err = Sizes(input)
	if err != nil || len(got.Cutoffs["size"]) != 0 || got.Cells[2].Count != 1 {
		t.Fatalf("zero-only references: %+v %v", got, err)
	}
}

func number(value string) *json.Number { n := json.Number(value); return &n }

func TestAuditPopulationErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(map[string]any)
	}{
		{"duplicate id", func(v map[string]any) { v["items"] = append(v["items"].([]any), v["items"].([]any)[0]) }},
		{"stage prefix", func(v map[string]any) { v["items"].([]any)[0].(map[string]any)["passed_stages"] = []string{"retained"} }},
		{"unknown field", func(v map[string]any) {
			v["items"].([]any)[0].(map[string]any)["values"] = map[string]any{"unknown": []any{}}
		}},
		{"empty positive reference", func(v map[string]any) { v["reference_values"] = map[string]any{"size": []int{0}} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := os.ReadFile("../../test/fixtures/funnel_input.json")
			if err != nil {
				t.Fatal(err)
			}
			var value map[string]any
			if err := json.Unmarshal(data, &value); err != nil {
				t.Fatal(err)
			}
			tc.change(value)
			data, _ = json.Marshal(value)
			_, err = SizesJSON(data)
			var op *contract.OperationError
			if !errors.As(err, &op) || op.Code != "invalid_request" {
				t.Fatalf("population error: %v", err)
			}
		})
	}
}

func TestAuditFieldOrderAndMixedBuckets(t *testing.T) {
	input := contract.FunnelInput{Stages: []string{"input", "kept"}, ReferenceValues: map[string][]json.Number{"z": {}, "a": {"1"}}, Items: []contract.FunnelItem{
		{ID: "item", Values: map[string][]contract.Measurement{"a": {{State: "parsed", Value: number("100")}, {State: "missing"}, {State: "unparsed"}, {State: "missing"}}}, PassedStages: []string{"input", "kept"}},
	}}
	got, err := Sizes(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Cells) != 52 || got.Cells[0].Field != "a" || got.Cells[13].Field != "z" || got.Cells[26].Stage != "kept" {
		t.Fatalf("cell ordering: %+v", got.Cells)
	}
	for _, index := range []int{0, 1, 12, 13, 26, 27, 38, 39} {
		if got.Cells[index].Count != 1 {
			t.Errorf("missing/out-of-range/mixed bucket: %+v", got.Cells[index])
		}
	}
}

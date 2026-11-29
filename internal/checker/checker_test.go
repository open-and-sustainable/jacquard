package checker

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/open-and-sustainable/jacquard/internal/contract"
	"github.com/open-and-sustainable/jacquard/internal/validation"
)

func request(text, kind string, claim any) map[string]any {
	return map[string]any{
		"document":   map[string]any{"document_id": "synthetic", "language": "en-US", "text": text},
		"extraction": map[string]any{"claim": claim},
		"contract":   map[string]any{"id": "test", "language_table": "en", "schema": true, "claims": []any{map[string]any{"path": "#/claim", "kind": kind}}},
	}
}

func checkValue(t *testing.T, value any) contract.Output {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	data, err := CheckJSON(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if err := validation.ValidateOutput(string(data)); err != nil {
		t.Fatalf("computed report violates its schema: %v\n%s", err, data)
	}
	var output contract.Output
	if err := json.Unmarshal(data, &output); err != nil {
		t.Fatal(err)
	}
	return output
}

func hasIssue(output contract.Output, code, path string) bool {
	for _, issue := range output.Format.Issues {
		if issue.Code == code && issue.Path == path {
			return true
		}
	}
	return false
}

func TestClaimSemanticsAndEvidenceStatuses(t *testing.T) {
	for _, tc := range []struct {
		name, kind, text, claim, status, reason, code, path string
		valid                                               bool
	}{
		{"supported text", "text", "Room A.", `{"as_written":"Room A","evidence":"Room A."}`, "supported", "", "", "", true},
		{"text elsewhere", "text", "Room A. Room B.", `{"as_written":"Room A","evidence":"Room B."}`, "value_not_in_quote", "", "value_not_in_quote", "#/claim/as_written", false},
		{"missing quote", "text", "Room A.", `{"as_written":"Room A","evidence":"Room B."}`, "quote_not_in_text", "", "quote_not_exact", "#/claim/evidence", false},
		{"missing evidence", "text", "Room A.", `{"as_written":"Room A"}`, "not_checked", "missing_evidence", "missing_evidence", "#/claim/evidence", false},
		{"absent claim", "text", "Room A.", `null`, "not_checked", "absent_claim", "", "", true},
		{"invalid claim", "text", "Room A.", `3`, "not_checked", "invalid_claim", "invalid_part", "#/claim", false},
		{"blank text", "text", "Room A.", `{"as_written":" ","evidence":"Room A."}`, "not_checked", "missing_value", "blank_part", "#/claim/as_written", false},
		{"category", "category", "A pilot.", `{"type":"pilot","as_written":"pilot","evidence":"A pilot."}`, "supported", "", "", "", true},
		{"null category", "category", "A pilot.", `{"type":null,"as_written":"pilot","evidence":"A pilot."}`, "supported", "", "unexpected_part", "#/claim/as_written", false},
		{"count", "count", "Three volunteers.", `{"value":3,"qualification":"exact","evidence":"Three volunteers."}`, "supported", "", "", "", true},
		{"unsupported count", "count", "Three volunteers.", `{"value":9,"qualification":"exact","evidence":"Three volunteers."}`, "value_not_in_quote", "", "value_not_in_quote", "#/claim/value", false},
		{"missing qualification", "count", "Three volunteers.", `{"value":3,"evidence":"Three volunteers."}`, "supported", "", "missing_part", "#/claim/qualification", false},
		{"bad count type", "count", "Three volunteers.", `{"value":"3","qualification":"exact","evidence":"Three volunteers."}`, "not_checked", "missing_value", "invalid_part", "#/claim/value", false},
		{"range", "count", "Between three and five.", `{"value":3,"upper_value":5,"qualification":"range","evidence":"Between three and five."}`, "supported", "", "", "", true},
		{"descending range", "count", "Between three and five.", `{"value":5,"upper_value":3,"qualification":"range","evidence":"Between three and five."}`, "supported", "", "invalid_range", "#/claim/upper_value", false},
		{"unquantified", "count", "Several volunteers.", `{"qualification":"unquantified","evidence":"Several volunteers."}`, "not_checked", "unquantified", "", "", true},
		{"unquantified nonexact", "count", "Several volunteers.", `{"qualification":"unquantified","evidence":"several volunteers."}`, "quote_not_in_text", "", "quote_not_exact", "#/claim/evidence", false},
		{"amount", "amount", "Budget $1.5 million.", `{"amount_as_written":"$1.5 million","currency_as_written":"$","qualification":"exact","evidence":"Budget $1.5 million."}`, "supported", "", "", "", true},
		{"unquantified amount", "amount", "Budget unreported.", `{"qualification":"unquantified","evidence":"Budget unreported."}`, "not_checked", "unquantified", "", "", true},
		{"note", "note", "A pilot.", `{"kind":"scope","evidence":"A pilot."}`, "supported", "", "", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var claim any
			if err := json.Unmarshal([]byte(tc.claim), &claim); err != nil {
				t.Fatal(err)
			}
			// Re-decode numbers through JSON rather than supplying float64 to the checker.
			output := checkValue(t, request(tc.text, tc.kind, claim))
			if len(output.Claims) != 1 {
				t.Fatalf("claims: %+v", output)
			}
			got := output.Claims[0]
			if got.Status != tc.status || got.Reason != tc.reason || output.Format.Valid != tc.valid {
				t.Fatalf("status/format: %+v %+v", got, output.Format)
			}
			if tc.code != "" && !hasIssue(output, tc.code, tc.path) {
				t.Fatalf("missing %s at %s: %+v", tc.code, tc.path, output.Format.Issues)
			}
			if output.Summary.Claims != 1 || output.Summary.Supported+output.Summary.NotChecked+output.Summary.QuoteNotInText+output.Summary.ValueNotInQuote != 1 {
				t.Fatalf("summary: %+v", output.Summary)
			}
			if tc.name == "text elsewhere" && got.ValueDiagnosis != "as_written_elsewhere_in_text" {
				t.Fatalf("value diagnosis: %+v", got)
			}
			if tc.name == "amount" && (got.ParsedAmount == nil || got.ParsedAmount.Value != "150000000") {
				t.Fatalf("amount reading: %+v", got)
			}
		})
	}
}

func TestSchemaFailureShortCircuitsChecking(t *testing.T) {
	input := request("three", "count", map[string]any{"value": 99, "evidence": "missing"})
	input["contract"].(map[string]any)["schema"] = false
	got := checkValue(t, input)
	if got.Format.Valid || got.Format.SchemaValid || len(got.Claims) != 0 || got.Claims == nil || got.Summary.Claims != 0 || !hasIssue(got, "schema_false", "#") {
		t.Fatalf("schema short circuit: %+v", got)
	}
}

func TestMappedPartsReferencesAndRecordRules(t *testing.T) {
	input := request("Three volunteers.", "count", nil)
	input["extraction"] = map[string]any{"a/b": []any{map[string]any{"total": 3, "source": map[string]any{"ref": "q"}, "qualification": "exact"}}, "quotes": map[string]any{"q": "Three volunteers."}}
	c := input["contract"].(map[string]any)
	c["claims"] = []any{map[string]any{"path": "#/a~1b/*", "kind": "count", "parts": map[string]any{"value": "#/total", "evidence_ref": "#/source/ref"}}}
	c["record_rules"] = []any{map[string]any{"path": "#", "any_evidence": []string{"#/a~1b/*"}}}
	got := checkValue(t, input)
	if !got.Format.Valid || got.Claims[0].Path != "#/a~1b/0" || got.Claims[0].Status != "supported" {
		t.Fatalf("mapped claim: %+v", got)
	}
	input["extraction"].(map[string]any)["quotes"] = map[string]any{}
	got = checkValue(t, input)
	if got.Claims[0].Reason != "unresolved_evidence" || !hasIssue(got, "evidence_reference_not_found", "#/a~1b/0/source/ref") || !hasIssue(got, "record_without_evidence", "#") {
		t.Fatalf("unresolved reference: %+v", got)
	}
}

func TestMissingClaimsAndArrayOnlyWildcards(t *testing.T) {
	input := request("", "text", nil)
	input["extraction"] = map[string]any{"records": []any{map[string]any{}, map[string]any{"claim": nil}}}
	input["contract"].(map[string]any)["claims"] = []any{map[string]any{"path": "#/records/*/claim", "kind": "text"}, map[string]any{"path": "#/missing/*/claim", "kind": "text"}, map[string]any{"path": "#/*", "kind": "text"}}
	got := checkValue(t, input)
	if len(got.Claims) != 2 || got.Claims[0].Path != "#/records/0/claim" || got.Claims[1].Path != "#/records/1/claim" {
		t.Fatalf("missing and wildcard selection: %+v", got.Claims)
	}
}

func TestMissingIntermediateObjectsRemainAbsentClaims(t *testing.T) {
	input := request("", "text", nil)
	input["extraction"] = map[string]any{"records": []any{map[string]any{}, map[string]any{"nested": nil}}}
	input["contract"].(map[string]any)["claims"] = []any{map[string]any{"path": "#/records/*/nested/claim", "kind": "text"}}
	got := checkValue(t, input)
	if len(got.Claims) != 2 || got.Summary.NotChecked != 2 || got.Claims[0].Reason != "absent_claim" || got.Claims[1].Path != "#/records/1/nested/claim" {
		t.Fatalf("missing nested claims: %+v", got)
	}
}

func TestCountPolicies(t *testing.T) {
	for _, policy := range []string{"literal", "literal_or_implied"} {
		input := request("No volunteers attended.", "count", map[string]any{"value": 0, "qualification": "exact", "evidence": "No volunteers attended."})
		rule := input["contract"].(map[string]any)["claims"].([]any)[0].(map[string]any)
		rule["count_support"] = policy
		rule["field_words"] = []string{"volunteers"}
		got := checkValue(t, input)
		if (got.Claims[0].Status == "supported") != (policy == "literal_or_implied") {
			t.Fatalf("policy %s: %+v", policy, got.Claims[0])
		}
	}
}

func TestOperationErrors(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		change     func(map[string]any)
	}{
		{"language table", "unsupported_language_table", func(v map[string]any) { v["contract"].(map[string]any)["language_table"] = "unknown" }},
		{"language mismatch", "unsupported_language_table", func(v map[string]any) { v["document"].(map[string]any)["language"] = "fr" }},
		{"undefined language", "unsupported_language_table", func(v map[string]any) { v["document"].(map[string]any)["language"] = "und" }},
		{"malformed language", "invalid_request", func(v map[string]any) { v["document"].(map[string]any)["language"] = "???" }},
		{"underscore language", "invalid_request", func(v map[string]any) { v["document"].(map[string]any)["language"] = "en_US" }},
		{"blank identifier", "invalid_request", func(v map[string]any) { v["document"].(map[string]any)["document_id"] = " " }},
		{"overlap", "invalid_contract", func(v map[string]any) {
			c := v["contract"].(map[string]any)
			c["claims"] = []any{map[string]any{"path": "#/claim", "kind": "text"}, map[string]any{"path": "#/claim", "kind": "note"}}
		}},
		{"wildcard part", "invalid_contract", func(v map[string]any) {
			v["contract"].(map[string]any)["claims"].([]any)[0].(map[string]any)["parts"] = map[string]any{"as_written": "#/*"}
		}},
		{"wrong part for kind", "invalid_contract", func(v map[string]any) {
			v["contract"].(map[string]any)["claims"].([]any)[0].(map[string]any)["required_parts"] = []string{"value"}
		}},
		{"invalid schema", "invalid_contract", func(v map[string]any) { v["contract"].(map[string]any)["schema"] = map[string]any{"type": "invalid"} }},
		{"external schema", "invalid_contract", func(v map[string]any) {
			v["contract"].(map[string]any)["schema"] = map[string]any{"$ref": "https://invalid.example/schema"}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := request("", "text", nil)
			tc.change(input)
			data, _ := json.Marshal(input)
			_, err := CheckJSON(data)
			var op *contract.OperationError
			if !errors.As(err, &op) || op.Code != tc.code {
				t.Fatalf("operation error: %v, want %s", err, tc.code)
			}
		})
	}
	for _, data := range []string{"", "{} {}", "{"} {
		_, err := CheckJSON([]byte(data))
		var op *contract.OperationError
		if !errors.As(err, &op) || op.Code != "invalid_json" {
			t.Fatalf("malformed JSON: %v", err)
		}
	}
}

func TestCanonicalReportsAndRuleHashes(t *testing.T) {
	input := request("Room A.", "text", map[string]any{"as_written": "Room B", "evidence": "Room A."})
	data, _ := json.Marshal(input)
	first, err := CheckJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		next, err := CheckJSON(data)
		if err != nil || !bytes.Equal(first, next) {
			t.Fatalf("unstable output: %s, %v", next, err)
		}
	}
	var typed contract.Input
	if err := json.Unmarshal(data, &typed); err != nil {
		t.Fatal(err)
	}
	got, err := Check(typed)
	if err != nil || got.Summary.ValueNotInQuote != 1 {
		t.Fatalf("typed check: %+v, %v", got, err)
	}
	input["contract"].(map[string]any)["claims"].([]any)[0].(map[string]any)["parts"] = map[string]any{}
	withDeclaredEmptyMap := checkValue(t, input)
	if got.Rules.ContractSHA256 == withDeclaredEmptyMap.Rules.ContractSHA256 {
		t.Fatal("hash omitted an explicitly declared contract field")
	}
	if len(got.Rules.LanguageTableSHA256) != 64 || strings.Count(string(first), "\n") != 0 {
		t.Fatalf("identity or canonical formatting: %s", first)
	}
}

func TestTypedCheckRejectsInvalidSourceUTF8(t *testing.T) {
	_, err := Check(contract.Input{Document: contract.Document{Text: string([]byte{0xff})}})
	var op *contract.OperationError
	if !errors.As(err, &op) || op.Code != "invalid_request" {
		t.Fatalf("source text was silently replaced: %v", err)
	}
}

func TestArrayIndexesAndRequiredMappedParts(t *testing.T) {
	input := request("Three volunteers.", "count", nil)
	input["extraction"] = map[string]any{"records": []any{map[string]any{"claim": map[string]any{"value": 3, "qualification": "exact", "evidence": "Three volunteers."}}}}
	input["contract"].(map[string]any)["claims"] = []any{map[string]any{"path": "#/records/0/claim", "kind": "count", "parts": map[string]any{"causal_scope": "#/meta/a~1b"}, "required_parts": []string{"causal_scope"}}}
	got := checkValue(t, input)
	if len(got.Claims) != 1 || got.Claims[0].Status != "supported" || !hasIssue(got, "missing_part", "#/records/0/claim/meta/a~1b") {
		t.Fatalf("explicit index or required mapping: %+v", got)
	}
	for _, path := range []string{"#/records/01/claim", "#/records/-1/claim", "#/records/999999999999999999999/claim"} {
		input["contract"].(map[string]any)["claims"].([]any)[0].(map[string]any)["path"] = path
		if got := checkValue(t, input); len(got.Claims) != 0 {
			t.Fatalf("array index %s selected a claim: %+v", path, got.Claims)
		}
	}
}

func TestConflictingEvidenceAndRecordExistence(t *testing.T) {
	input := request("Three volunteers.", "count", map[string]any{"value": 3, "qualification": "exact", "evidence": "Three volunteers.", "evidence_ref": "q"})
	got := checkValue(t, input)
	if got.Claims[0].Reason != "unresolved_evidence" || !hasIssue(got, "conflicting_evidence", "#/claim/evidence_ref") {
		t.Fatalf("conflicting evidence: %+v", got)
	}
	input = request("Three volunteers.", "count", map[string]any{"value": 3, "qualification": "exact", "evidence": "Absent quote."})
	input["contract"].(map[string]any)["record_rules"] = []any{map[string]any{"path": "#", "any_evidence": []string{"#/claim"}}}
	got = checkValue(t, input)
	if hasIssue(got, "record_without_evidence", "#") || got.Claims[0].Status != "quote_not_in_text" {
		t.Fatalf("record existence was confused with quote support: %+v", got)
	}
}

func TestContractHashCanonicalizesNumbers(t *testing.T) {
	input := request("", "text", nil)
	var previous string
	for _, number := range []json.Number{"3e0", "3.0", "3"} {
		input["contract"].(map[string]any)["schema"] = map[string]any{"minimum": number}
		got := checkValue(t, input)
		if previous != "" && got.Rules.ContractSHA256 != previous {
			t.Fatal("equivalent JSON numbers changed the contract identity")
		}
		previous = got.Rules.ContractSHA256
	}
}

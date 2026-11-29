package checker

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/open-and-sustainable/jacquard/internal/buildinfo"
	"github.com/open-and-sustainable/jacquard/internal/contract"
	"github.com/open-and-sustainable/jacquard/internal/jsonutil"
	"github.com/open-and-sustainable/jacquard/internal/validation"
	"golang.org/x/text/language"
)

func operationError(code, message string) error {
	return &contract.OperationError{Code: code, Message: message}
}

// Check evaluates a typed request and returns a report even when its evidence fails.
func Check(input contract.Input) (contract.Output, error) {
	if !utf8.ValidString(input.Document.Text) || !utf8.ValidString(input.Document.ID) || !utf8.ValidString(input.Document.Language) {
		return contract.Output{}, operationError("invalid_request", "document fields must contain valid UTF-8")
	}
	if input.Contract.Claims == nil {
		input.Contract.Claims = []contract.ClaimRule{}
	}
	data, err := json.Marshal(input)
	if err != nil {
		return contract.Output{}, operationError("invalid_request", err.Error())
	}
	return checkRequest(data)
}

// CheckJSON evaluates a JSON request and returns the canonical report JSON.
func CheckJSON(input []byte) ([]byte, error) {
	output, err := checkRequest(input)
	if err != nil {
		return nil, err
	}
	return jsonutil.Canonical(output)
}

func checkRequest(data []byte) (contract.Output, error) {
	var output contract.Output
	value, err := jsonutil.Decode(data)
	if err != nil {
		return output, operationError("invalid_json", err.Error())
	}
	if err := validation.ValidateInput(string(data)); err != nil {
		code := "invalid_request"
		if findings, ok := err.(*validation.Error); ok {
			allContract := len(findings.Issues) > 0
			for _, issue := range findings.Issues {
				allContract = allContract && strings.HasPrefix(issue.Path, "#/contract/")
			}
			if allContract {
				code = "invalid_contract"
			}
		}
		return output, operationError(code, err.Error())
	}
	var input contract.Input
	if err := json.Unmarshal(data, &input); err != nil {
		return output, operationError("invalid_request", err.Error())
	}
	if strings.TrimSpace(input.Document.ID) == "" || strings.TrimSpace(input.Contract.ID) == "" {
		return output, operationError("invalid_request", "document and contract identifiers must be nonblank")
	}
	if input.Contract.LanguageTable != "en" {
		return output, operationError("unsupported_language_table", "unsupported language table: "+input.Contract.LanguageTable)
	}
	tag, err := language.Parse(input.Document.Language)
	if err != nil || strings.Contains(input.Document.Language, "_") {
		return output, operationError("invalid_request", "document.language must be a BCP-47 language tag")
	}
	base, confidence := tag.Base()
	if base.String() != "en" || confidence != language.Exact {
		return output, operationError("unsupported_language_table", "the en table requires an English document language")
	}
	var table languageTable
	if err := json.Unmarshal(englishJSON, &table); err != nil {
		return output, operationError("internal_error", "cannot read the English language rules")
	}
	extraction, err := jsonutil.Decode(input.Extraction)
	if err != nil {
		return output, operationError("invalid_request", err.Error())
	}
	plans, err := planClaims(input.Contract, extraction)
	if err != nil {
		return output, operationError("invalid_contract", err.Error())
	}
	quotesPath := input.Contract.QuotesPath
	if quotesPath == "" {
		quotesPath = "#/quotes"
	}
	quoteTokens, err := tokens(quotesPath, false)
	if err != nil {
		return output, operationError("invalid_contract", err.Error())
	}
	dictionary, _ := lookup(extraction, quoteTokens)
	contractHash, err := hash(value.(map[string]any)["contract"])
	if err != nil {
		return output, operationError("invalid_contract", err.Error())
	}
	languageValue, err := jsonutil.Decode(englishJSON)
	if err != nil {
		return output, operationError("internal_error", err.Error())
	}
	languageHash, err := hash(languageValue)
	if err != nil {
		return output, operationError("internal_error", err.Error())
	}
	output = contract.Output{
		JacquardVersion: buildinfo.Version(), DocumentID: input.Document.ID,
		Rules:  contract.RuleIdentity{ContractID: input.Contract.ID, ContractSHA256: contractHash, LanguageTable: table.ID, LanguageTableSHA256: languageHash},
		Format: contract.FormatResult{Issues: []contract.Issue{}}, Claims: []contract.ClaimResult{},
	}
	issues, err := validation.ValidateJSON(input.Extraction, input.Contract.Schema)
	if err != nil {
		return contract.Output{}, operationError("invalid_contract", err.Error())
	}
	if len(issues) > 0 {
		output.Format.Issues = issues
		return output, nil
	}
	output.Format.SchemaValid = true
	evidenced := map[string]bool{}
	for _, plan := range plans {
		for _, selected := range plan.selections {
			result, findings, hasEvidence := evaluateClaim(selected, plan, input.Document.Text, dictionary, table)
			output.Claims = append(output.Claims, result)
			output.Format.Issues = append(output.Format.Issues, findings...)
			evidenced[selected.path] = hasEvidence
			output.Summary.Claims++
			switch result.Status {
			case "supported":
				output.Summary.Supported++
			case "not_checked":
				output.Summary.NotChecked++
			case "quote_not_in_text":
				output.Summary.QuoteNotInText++
			case "value_not_in_quote":
				output.Summary.ValueNotInQuote++
			}
		}
	}
	for _, rule := range input.Contract.RecordRules {
		path, _ := tokens(rule.Path, true)
		for _, record := range selectValues(extraction, path) {
			if record.value == nil {
				continue
			}
			found := false
			for _, pointer := range rule.AnyEvidence {
				parts, _ := tokens(pointer, true)
				for _, selected := range selectValues(record.value, parts) {
					fullPath := record.path + selected.path[1:]
					if has, exists := evidenced[fullPath]; exists {
						found = found || has
					} else if object, ok := selected.value.(map[string]any); ok {
						quote, _ := resolveEvidence(object["evidence"], object["evidence_ref"], dictionary)
						found = found || quote != ""
					}
				}
			}
			if !found {
				output.Format.Issues = append(output.Format.Issues, contract.Issue{Code: "record_without_evidence", Path: record.path, Message: "record has no evidenced claim selected by its record rule"})
			}
		}
	}
	output.Format.Issues = sortIssues(output.Format.Issues)
	output.Format.Valid = len(output.Format.Issues) == 0
	return output, nil
}

func hash(value any) (string, error) {
	data, err := jsonutil.Canonical(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func sortIssues(issues []contract.Issue) []contract.Issue {
	sort.Slice(issues, func(i, j int) bool {
		a, b := issues[i], issues[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.Message < b.Message
	})
	unique := issues[:0]
	for _, issue := range issues {
		if len(unique) == 0 || unique[len(unique)-1].Path != issue.Path || unique[len(unique)-1].Code != issue.Code {
			unique = append(unique, issue)
		}
	}
	return unique
}

func resolveEvidence(inline, reference, dictionary any) (string, string) {
	if inline != nil && reference != nil {
		return "", "unresolved_evidence"
	}
	if inline != nil {
		text, ok := inline.(string)
		if ok && strings.TrimSpace(text) != "" {
			return text, ""
		}
		return "", "missing_evidence"
	}
	if reference != nil {
		name, ok := reference.(string)
		if !ok || strings.TrimSpace(name) == "" {
			return "", "unresolved_evidence"
		}
		if dict, ok := dictionary.(map[string]any); ok {
			if text, ok := dict[name].(string); ok && strings.TrimSpace(text) != "" {
				return text, ""
			}
		}
		return "", "unresolved_evidence"
	}
	return "", "missing_evidence"
}

func evaluateClaim(selected selection, plan claimPlan, text string, dictionary any, table languageTable) (contract.ClaimResult, []contract.Issue, bool) {
	result := contract.ClaimResult{Path: selected.path, Kind: plan.rule.Kind, Status: "not_checked", Reason: "absent_claim"}
	if plan.rule.Kind == "amount" {
		result.AmountParseState = "not_checked"
	}
	issues := []contract.Issue{}
	if selected.value == nil {
		return result, issues, false
	}
	_, object := selected.value.(map[string]any)
	if !object {
		issues = append(issues, contract.Issue{Code: "invalid_part", Path: selected.path, Message: "selected claim must be an object or null"})
		result.Reason = "invalid_claim"
		return result, issues, false
	}
	parts := map[string]any{}
	paths := map[string]string{}
	for name, pointer := range plan.parts {
		parts[name], _ = lookup(selected.value, pointer)
		path := selected.path
		for _, token := range pointer {
			path += "/" + escape(token)
		}
		paths[name] = path
	}
	add := func(part, code, message string) {
		issues = append(issues, contract.Issue{Code: code, Path: paths[part], Message: message})
	}
	for name, value := range parts {
		if value == nil {
			continue
		}
		if name == "value" || name == "upper_value" {
			if n, ok := jsonutil.Integer(value); !ok || n.Sign() < 0 {
				add(name, "invalid_part", "count must be a nonnegative integer")
			}
		} else if str, ok := value.(string); !ok {
			add(name, "invalid_part", "claim part must be a string or null")
		} else if strings.TrimSpace(str) == "" {
			add(name, "blank_part", "claim part must not be blank")
		}
	}
	evidenceSupplied := parts["evidence"] != nil || parts["evidence_ref"] != nil
	if parts["evidence"] != nil && parts["evidence_ref"] != nil {
		add("evidence_ref", "conflicting_evidence", "supply inline evidence or a reference, not both")
	}
	quote, reason := resolveEvidence(parts["evidence"], parts["evidence_ref"], dictionary)
	if parts["evidence_ref"] != nil && parts["evidence"] == nil && reason != "" {
		add("evidence_ref", "evidence_reference_not_found", "reference must identify a nonblank quote")
	}
	populated := false
	for name, value := range parts {
		if name != "evidence" && name != "evidence_ref" && value != nil {
			populated = true
		}
	}
	if populated && !evidenceSupplied {
		add("evidence", "missing_evidence", "populated claim requires evidence")
	}
	require := func(name string) {
		if parts[name] == nil {
			add(name, "missing_part", "claim requires "+name)
		}
	}
	prohibit := func(name string) {
		if parts[name] != nil {
			add(name, "unexpected_part", "part must be absent or null in this claim state")
		}
	}
	if evidenceSupplied {
		for _, name := range plan.rule.RequiredParts {
			require(name)
		}
	}
	qualification, _ := parts["qualification"].(string)
	switch plan.rule.Kind {
	case "text":
		if parts["as_written"] == nil {
			prohibit("evidence")
			prohibit("evidence_ref")
		}
	case "category":
		if parts["type"] == nil {
			prohibit("as_written")
			prohibit("evidence")
			prohibit("evidence_ref")
		} else {
			require("as_written")
		}
	case "count", "amount":
		if !evidenceSupplied {
			for _, name := range kindParts[plan.rule.Kind] {
				prohibit(name)
			}
		} else {
			require("qualification")
		}
		if parts["qualification"] != nil {
			allowed := qualification == "exact" || qualification == "approximate" || qualification == "at_least" || qualification == "more_than" || qualification == "at_most" || qualification == "less_than" || qualification == "unquantified" || (plan.rule.Kind == "count" && qualification == "range")
			if !allowed {
				add("qualification", "invalid_part", "unknown qualification for this claim kind")
			}
		}
		if plan.rule.Kind == "count" {
			if qualification == "unquantified" {
				prohibit("value")
				prohibit("upper_value")
			} else if evidenceSupplied {
				require("value")
			}
			if qualification == "range" {
				lower, lowerOK := jsonutil.Integer(parts["value"])
				upper, upperOK := jsonutil.Integer(parts["upper_value"])
				if parts["upper_value"] == nil || (lowerOK && upperOK && upper.Cmp(lower) < 0) {
					add("upper_value", "invalid_range", "range requires an upper bound at least as large as its lower bound")
				}
			} else {
				prohibit("upper_value")
			}
		} else {
			if qualification == "unquantified" {
				prohibit("amount_as_written")
			} else if evidenceSupplied {
				require("amount_as_written")
			}
		}
	case "note":
		if populated || evidenceSupplied {
			require("kind")
		}
	}
	if quote == "" {
		result.Reason = reason
		return result, issues, false
	}
	checked := checkQuote(text, quote, table)
	result.Quote = &checked
	evidencePart := "evidence"
	if parts["evidence_ref"] != nil {
		evidencePart = "evidence_ref"
	}
	if !checked.Exact {
		result.Status = "quote_not_in_text"
		result.Reason = ""
		add(evidencePart, "quote_not_exact", "evidence is not an exact source substring")
		return result, issues, true
	}
	if qualification == "unquantified" && (plan.rule.Kind == "count" || plan.rule.Kind == "amount") {
		result.Reason = "unquantified"
		if plan.rule.Kind == "amount" {
			result.AmountParseState = "not_checked"
		}
		return result, issues, true
	}
	unsupported := false
	missing := false
	checkText := func(name string, required bool) {
		if parts[name] == nil {
			missing = missing || required
			return
		}
		value, ok := parts[name].(string)
		if !ok || strings.TrimSpace(value) == "" {
			missing = missing || required
			return
		}
		if !strings.Contains(quote, value) {
			unsupported = true
			add(name, "value_not_in_quote", "as-written value does not occur in its quote")
			diagnosis := "as_written_not_in_text"
			if strings.Contains(text, value) {
				diagnosis = "as_written_elsewhere_in_text"
			}
			if result.ValueDiagnosis == "" || diagnosis == "as_written_elsewhere_in_text" {
				result.ValueDiagnosis = diagnosis
			}
		}
	}
	switch plan.rule.Kind {
	case "text", "category":
		checkText("as_written", true)
	case "count":
		result.LiteralCounts = countLiterals(quote, table)
		if plan.rule.CountSupport == "literal_or_implied" {
			result.ImpliedCounts = impliedCounts(quote, plan.rule.FieldWords, table)
		}
		for _, name := range []string{"value", "upper_value"} {
			if name == "upper_value" && qualification != "range" {
				continue
			}
			value, ok := jsonutil.Integer(parts[name])
			if !ok || value.Sign() < 0 {
				missing = true
				continue
			}
			found := false
			for _, values := range [][]json.Number{result.LiteralCounts, result.ImpliedCounts} {
				for _, candidate := range values {
					if candidate.String() == value.String() {
						found = true
					}
				}
			}
			if !found {
				unsupported = true
				add(name, "value_not_in_quote", "count is not recognized in its quote under the declared policy")
			}
		}
	case "amount":
		checkText("amount_as_written", true)
		checkText("currency_as_written", false)
		checkText("scope_as_written", false)
		amount, _ := parts["amount_as_written"].(string)
		currency, _ := parts["currency_as_written"].(string)
		result.ParsedAmount, result.AmountParseState = parseAmount(amount, currency, table)
	}
	if unsupported {
		result.Status = "value_not_in_quote"
		result.Reason = ""
	} else if missing {
		result.Reason = "missing_value"
	} else {
		result.Status = "supported"
		result.Reason = ""
	}
	return result, issues, true
}

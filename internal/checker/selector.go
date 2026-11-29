// Package checker evaluates extracted claims against their source document.
package checker

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/open-and-sustainable/jacquard/internal/contract"
)

type selection struct {
	path  string
	value any
}

func tokens(pointer string, wildcard bool) ([]string, error) {
	if pointer == "#" {
		return nil, nil
	}
	if !strings.HasPrefix(pointer, "#/") {
		return nil, fmt.Errorf("invalid JSON Pointer %q", pointer)
	}
	parts := strings.Split(pointer[2:], "/")
	for i, part := range parts {
		for j := 0; j < len(part); j++ {
			if part[j] == '~' {
				if j+1 == len(part) || (part[j+1] != '0' && part[j+1] != '1') {
					return nil, fmt.Errorf("invalid JSON Pointer escape in %q", pointer)
				}
				j++
			}
		}
		parts[i] = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		if parts[i] == "*" && !wildcard {
			return nil, fmt.Errorf("wildcard is not allowed in %q", pointer)
		}
	}
	return parts, nil
}

func escape(part string) string {
	return strings.ReplaceAll(strings.ReplaceAll(part, "~", "~0"), "/", "~1")
}

func child(value any, part string) (any, bool) {
	switch value := value.(type) {
	case map[string]any:
		v, ok := value[part]
		return v, ok
	case []any:
		if part == "" || (len(part) > 1 && part[0] == '0') {
			return nil, false
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return nil, false
			}
		}
		i, err := strconv.Atoi(part)
		if err != nil || i >= len(value) {
			return nil, false
		}
		return value[i], true
	}
	return nil, false
}

func lookup(value any, parts []string) (any, bool) {
	for _, part := range parts {
		var ok bool
		value, ok = child(value, part)
		if !ok {
			return nil, false
		}
	}
	return value, true
}

func selectValues(value any, parts []string) []selection {
	results := []selection{}
	var walk func(any, []string, string, bool)
	walk = func(value any, remaining []string, path string, missing bool) {
		if len(remaining) == 0 {
			results = append(results, selection{path, value})
			return
		}
		part := remaining[0]
		if part == "*" {
			if array, ok := value.([]any); ok {
				for i, item := range array {
					walk(item, remaining[1:], path+"/"+strconv.Itoa(i), item == nil)
				}
			}
			return
		}
		next, exists := child(value, part)
		if !exists {
			if _, object := value.(map[string]any); !object && !missing {
				return
			}
		}
		walk(next, remaining[1:], path+"/"+escape(part), !exists || next == nil)
	}
	walk(value, parts, "#", false)
	return results
}

var kindParts = map[string][]string{
	"text":     {"as_written"},
	"category": {"type", "as_written"},
	"count":    {"value", "upper_value", "qualification", "causal_scope"},
	"amount":   {"amount_as_written", "currency_as_written", "scope_as_written", "qualification"},
	"note":     {"kind"},
}

type claimPlan struct {
	rule       contract.ClaimRule
	selections []selection
	parts      map[string][]string
}

func planClaims(c contract.Contract, extraction any) ([]claimPlan, error) {
	plans := make([]claimPlan, 0, len(c.Claims))
	seen := map[string]bool{}
	for _, rule := range c.Claims {
		path, err := tokens(rule.Path, true)
		if err != nil {
			return nil, err
		}
		names, known := kindParts[rule.Kind]
		if !known {
			return nil, fmt.Errorf("unknown claim kind %q", rule.Kind)
		}
		parts := map[string][]string{"evidence": {"evidence"}, "evidence_ref": {"evidence_ref"}}
		for _, name := range names {
			parts[name] = []string{name}
		}
		mapped := make([]string, 0, len(rule.Parts))
		for name := range rule.Parts {
			mapped = append(mapped, name)
		}
		sort.Strings(mapped)
		for _, name := range mapped {
			pointer := rule.Parts[name]
			if _, ok := parts[name]; !ok {
				return nil, fmt.Errorf("part %q is not valid for %s claims", name, rule.Kind)
			}
			part, err := tokens(pointer, false)
			if err != nil {
				return nil, err
			}
			parts[name] = part
		}
		for _, name := range rule.RequiredParts {
			if _, ok := parts[name]; !ok {
				return nil, fmt.Errorf("required part %q is not valid for %s claims", name, rule.Kind)
			}
		}
		if rule.Kind != "count" && (rule.CountSupport != "" || len(rule.FieldWords) > 0) {
			return nil, fmt.Errorf("count policies apply only to count claims")
		}
		if rule.CountSupport != "" && rule.CountSupport != "literal" && rule.CountSupport != "literal_or_implied" {
			return nil, fmt.Errorf("unknown count policy %q", rule.CountSupport)
		}
		for _, word := range rule.FieldWords {
			if strings.TrimSpace(word) == "" {
				return nil, fmt.Errorf("field words must be nonblank")
			}
		}
		selected := selectValues(extraction, path)
		for _, s := range selected {
			if seen[s.path] {
				return nil, fmt.Errorf("claim selectors overlap at %s", s.path)
			}
			seen[s.path] = true
		}
		plans = append(plans, claimPlan{rule, selected, parts})
	}
	for _, rule := range c.RecordRules {
		if _, err := tokens(rule.Path, true); err != nil {
			return nil, err
		}
		for _, pointer := range rule.AnyEvidence {
			if _, err := tokens(pointer, true); err != nil {
				return nil, err
			}
		}
	}
	return plans, nil
}

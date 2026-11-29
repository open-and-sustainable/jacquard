package checker

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/open-and-sustainable/jacquard/internal/contract"
)

func span(text string, start, end int) contract.Occurrence {
	return contract.Occurrence{ByteStart: start, ByteEnd: end, CharStart: utf8.RuneCountInString(text[:start]), CharEnd: utf8.RuneCountInString(text[:end])}
}

var ellipses = regexp.MustCompile(`\.{3}|…`)

func checkQuote(text, quote string, table languageTable) contract.QuoteResult {
	result := contract.QuoteResult{Occurrences: []contract.Occurrence{}}
	if quote != "" {
		for start := 0; start <= len(text)-len(quote); {
			i := strings.Index(text[start:], quote)
			if i < 0 {
				break
			}
			i += start
			result.Occurrences = append(result.Occurrences, span(text, i, i+len(quote)))
			_, size := utf8.DecodeRuneInString(text[i:])
			start = i + size
		}
	}
	if len(result.Occurrences) > 0 {
		result.Exact = true
		return result
	}
	diagnosis := &contract.QuoteDiagnosis{Kind: "other"}
	result.Diagnosis = diagnosis
	if quote != "" {
		first, size := utf8.DecodeRuneInString(quote)
		flipped := unicode.ToUpper(first)
		if flipped == first {
			flipped = unicode.ToLower(first)
		}
		if flipped != first && strings.Contains(text, string(flipped)+quote[size:]) {
			diagnosis.Kind = "first_letter_case"
			return result
		}
	}
	pieces := []string{}
	for _, piece := range ellipses.Split(quote, -1) {
		if piece = strings.TrimSpace(piece); piece != "" {
			pieces = append(pieces, piece)
		}
	}
	if len(pieces) >= 2 {
		locations := []contract.Occurrence{}
		gaps := []int{}
		start := 0
		for _, piece := range pieces {
			i := strings.Index(text[start:], piece)
			if i < 0 {
				break
			}
			i += start
			if len(locations) > 0 {
				gaps = append(gaps, i-start)
			}
			locations = append(locations, span(text, i, i+len(piece)))
			start = i + len(piece)
		}
		if len(locations) == len(pieces) {
			diagnosis.Kind = "ellipsis_gap"
			diagnosis.Pieces = locations
			diagnosis.Gaps = gaps
			return result
		}
	}
	if quote != "" && strings.Contains(typography(text, table), typography(quote, table)) {
		diagnosis.Kind = "typography"
		return result
	}
	if quote != "" && strings.Contains(collapseSpace(text), collapseSpace(quote)) {
		diagnosis.Kind = "whitespace"
		return result
	}
	q, t := []rune(quote), []rune(text)
	diagnosis.Prefix = string(q[:longestPrefix(t, q)])
	reverse(t)
	reverse(q)
	suffix := q[:longestPrefix(t, q)]
	reverse(suffix)
	diagnosis.Suffix = string(suffix)
	return result
}

func typography(value string, table languageTable) string {
	var out strings.Builder
	for _, r := range value {
		if replacement, ok := table.Typography[string(r)]; ok {
			out.WriteString(replacement)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func collapseSpace(value string) string {
	var out strings.Builder
	space := false
	for _, r := range value {
		if unicode.IsSpace(r) {
			if !space {
				out.WriteByte(' ')
			}
			space = true
		} else {
			out.WriteRune(r)
			space = false
		}
	}
	return out.String()
}

func reverse(value []rune) {
	for i, j := 0, len(value)-1; i < j; i, j = i+1, j-1 {
		value[i], value[j] = value[j], value[i]
	}
}

func longestPrefix(text, pattern []rune) int {
	if len(pattern) == 0 {
		return 0
	}
	failure := make([]int, len(pattern))
	for i, j := 1, 0; i < len(pattern); i++ {
		for j > 0 && pattern[i] != pattern[j] {
			j = failure[j-1]
		}
		if pattern[i] == pattern[j] {
			j++
		}
		failure[i] = j
	}
	longest, matched := 0, 0
	for _, r := range text {
		for matched > 0 && (matched == len(pattern) || pattern[matched] != r) {
			matched = failure[matched-1]
		}
		if pattern[matched] == r {
			matched++
		}
		if matched > longest {
			longest = matched
		}
		if longest == len(pattern) {
			return longest
		}
	}
	return longest
}

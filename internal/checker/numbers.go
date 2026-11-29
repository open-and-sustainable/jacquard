package checker

import (
	_ "embed"
	"encoding/json"
	"math/big"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/open-and-sustainable/jacquard/internal/contract"
)

//go:embed language/en.json
var englishJSON []byte

type languageTable struct {
	ID                 string            `json:"id"`
	Units              map[string]int64  `json:"units"`
	Tens               map[string]int64  `json:"tens"`
	Scales             map[string]int64  `json:"scales"`
	Ordinals           []string          `json:"ordinals"`
	ZeroPhrases        []string          `json:"zero_phrases"`
	IndefiniteArticles []string          `json:"indefinite_articles"`
	Singulars          map[string]string `json:"singulars"`
	AmountScales       map[string]int64  `json:"amount_scales"`
	USDMarkers         []string          `json:"usd_markers"`
	OtherCurrencies    []string          `json:"other_currencies"`
	Typography         map[string]string `json:"typography"`
}

type numberToken struct {
	word       string
	start, end int
}

var words = regexp.MustCompile(`[0-9]+(?:[.,]+[0-9]+)*(?:[\p{L}\p{N}]+)?|[\p{L}\p{N}]+`)
var integerLiteral = regexp.MustCompile(`^(?:[0-9]+|[1-9][0-9]{0,2}(?:,[0-9]{3})+)$`)
var amountLiteral = regexp.MustCompile(`^(?:(?:[0-9]+|[1-9][0-9]{0,2}(?:,[0-9]{3})+)(?:\.[0-9]+)?|\.[0-9]+)$`)
var amountNumbers = regexp.MustCompile(`[0-9][0-9,.]*|\.[0-9]+`)

func lex(text string) []numberToken {
	tokens := []numberToken{}
	for _, pair := range words.FindAllStringIndex(text, -1) {
		tokens = append(tokens, numberToken{strings.ToLower(text[pair[0]:pair[1]]), pair[0], pair[1]})
	}
	return tokens
}

func literal(word string) (*big.Int, bool) {
	if !integerLiteral.MatchString(word) {
		return nil, false
	}
	n, ok := new(big.Int).SetString(strings.ReplaceAll(word, ",", ""), 10)
	return n, ok
}

func wordGap(text string, a, b numberToken) bool {
	gap := text[a.end:b.start]
	if gap == "" {
		return false
	}
	for _, r := range gap {
		if !unicode.IsSpace(r) && r != '-' && r != '‐' && r != '‑' {
			return false
		}
	}
	return true
}

func smallNumber(tokens []numberToken, start int, text string, table languageTable) (*big.Int, int, bool) {
	if start >= len(tokens) {
		return nil, start, false
	}
	word := tokens[start].word
	if n, ok := literal(word); ok {
		return n, start + 1, true
	}
	u, unit := table.Units[word]
	ten, tens := table.Tens[word]
	if !unit && start+1 < len(tokens) && wordGap(text, tokens[start], tokens[start+1]) {
		_, scale := table.Scales[tokens[start+1].word]
		if tokens[start+1].word == "hundred" || scale {
			for _, article := range table.IndefiniteArticles {
				if word == article {
					u, unit = 1, true
				}
			}
		}
	}
	if !unit && !tens {
		return nil, start, false
	}
	value := u
	if tens {
		value = ten
	}
	end := start + 1
	if end < len(tokens) && wordGap(text, tokens[end-1], tokens[end]) {
		if unit && u > 0 && u < 10 && tokens[end].word == "hundred" {
			value *= 100
			end++
			next := end
			if next < len(tokens) && tokens[next].word == "and" && wordGap(text, tokens[next-1], tokens[next]) {
				next++
			}
			if next < len(tokens) && wordGap(text, tokens[next-1], tokens[next]) {
				if n, finish, ok := belowHundred(tokens, next, text, table); ok {
					value += n
					end = finish
				}
			}
		} else if tens {
			if n, ok := table.Units[tokens[end].word]; ok && n > 0 && n < 10 {
				value += n
				end++
			}
		}
	}
	return big.NewInt(value), end, true
}

func belowHundred(tokens []numberToken, start int, text string, table languageTable) (int64, int, bool) {
	if n, ok := table.Units[tokens[start].word]; ok {
		return n, start + 1, true
	}
	if n, ok := table.Tens[tokens[start].word]; ok {
		end := start + 1
		if end < len(tokens) && wordGap(text, tokens[end-1], tokens[end]) {
			if u, ok := table.Units[tokens[end].word]; ok && u > 0 && u < 10 {
				n += u
				end++
			}
		}
		return n, end, true
	}
	return 0, start, false
}

func readNumber(tokens []numberToken, start int, text string, table languageTable) (*big.Int, int, bool) {
	group, end, ok := smallNumber(tokens, start, text, table)
	if !ok {
		return nil, start, false
	}
	total := new(big.Int)
	previousScale := int64(1 << 62)
	for end < len(tokens) && wordGap(text, tokens[end-1], tokens[end]) {
		scale, ok := table.Scales[tokens[end].word]
		if !ok || scale >= previousScale {
			break
		}
		total.Add(total, new(big.Int).Mul(group, big.NewInt(scale)))
		previousScale = scale
		end++
		next := end
		if next < len(tokens) && tokens[next].word == "and" && wordGap(text, tokens[next-1], tokens[next]) {
			next++
		}
		if next >= len(tokens) || !wordGap(text, tokens[next-1], tokens[next]) {
			return total, end, true
		}
		var finish int
		group, finish, ok = smallNumber(tokens, next, text, table)
		if !ok {
			return total, end, true
		}
		end = finish
	}
	total.Add(total, group)
	return total, end, true
}

func countLiterals(text string, table languageTable) []json.Number {
	tokens := lex(text)
	found := map[string]*big.Int{}
	ordinals := map[string]bool{}
	for _, word := range table.Ordinals {
		ordinals[word] = true
	}
	fraction := func(word string) bool {
		return word == "half" || word == "halves" || word == "quarter" || word == "quarters" || (strings.HasSuffix(word, "s") && ordinals[strings.TrimSuffix(word, "s")])
	}
	for i := 0; i < len(tokens); {
		n, end, ok := readNumber(tokens, i, text, table)
		if !ok {
			i++
			continue
		}
		if end < len(tokens) && tokens[end].word == "point" && wordGap(text, tokens[end-1], tokens[end]) {
			i = end + 1
			for i < len(tokens) {
				if _, finish, ok := readNumber(tokens, i, text, table); ok {
					i = finish
				} else {
					break
				}
			}
			continue
		}
		valid := true
		if end < len(tokens) && fraction(tokens[end].word) && wordGap(text, tokens[end-1], tokens[end]) {
			valid = false
			end++
		}
		if end+2 < len(tokens) && tokens[end].word == "and" && wordGap(text, tokens[end-1], tokens[end]) && wordGap(text, tokens[end], tokens[end+1]) {
			numeratorEnd := end + 2
			if _, finish, ok := smallNumber(tokens, end+1, text, table); ok {
				numeratorEnd = finish
			} else if tokens[end+1].word != "a" && tokens[end+1].word != "an" {
				numeratorEnd = len(tokens)
			}
			if numeratorEnd < len(tokens) && (fraction(tokens[numeratorEnd].word) || ordinals[tokens[numeratorEnd].word]) && wordGap(text, tokens[numeratorEnd-1], tokens[numeratorEnd]) {
				valid = false
				end = numeratorEnd + 1
			}
		}
		if i > 0 && (tokens[i-1].word == "minus" || tokens[i-1].word == "negative") && wordGap(text, tokens[i-1], tokens[i]) {
			valid = false
		}
		if end < len(tokens) && ordinals[tokens[end].word] && wordGap(text, tokens[end-1], tokens[end]) {
			valid = false
			end++
		} else if n.Cmp(big.NewInt(100)) >= 0 && end+1 < len(tokens) && tokens[end].word == "and" && ordinals[tokens[end+1].word] && wordGap(text, tokens[end-1], tokens[end]) && wordGap(text, tokens[end], tokens[end+1]) {
			valid = false
			end += 2
		}
		if tokens[i].start > 0 {
			before, _ := utf8.DecodeLastRuneInString(text[:tokens[i].start])
			if before == '.' || before == '/' || before == '−' {
				valid = false
			}
			if before == '-' && (tokens[i].start == 1 || !isAlphanumericBefore(text, tokens[i].start-1)) {
				valid = false
			}
		}
		if tokens[end-1].end < len(text) && text[tokens[end-1].end] == '/' {
			valid = false
		}
		if valid {
			found[n.String()] = n
		}
		i = end
	}
	return sortedNumbers(found)
}

func isAlphanumericBefore(text string, end int) bool {
	r, _ := utf8.DecodeLastRuneInString(text[:end])
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func sortedNumbers(values map[string]*big.Int) []json.Number {
	numbers := make([]*big.Int, 0, len(values))
	for _, n := range values {
		numbers = append(numbers, n)
	}
	sort.Slice(numbers, func(i, j int) bool { return numbers[i].Cmp(numbers[j]) < 0 })
	result := make([]json.Number, 0, len(numbers))
	for _, n := range numbers {
		result = append(result, json.Number(n.String()))
	}
	return result
}

func impliedCounts(text string, fieldWords []string, table languageTable) []json.Number {
	tokens := lex(text)
	found := map[string]*big.Int{}
	for _, field := range fieldWords {
		forms := []string{strings.ToLower(field)}
		plural := false
		if singular, ok := table.Singulars[forms[0]]; ok {
			plural = singular != forms[0]
			forms = append(forms, singular)
		} else if strings.HasSuffix(forms[0], "s") {
			plural = true
			forms = append(forms, strings.TrimSuffix(forms[0], "s"))
		}
		for _, form := range forms {
			fieldTokens := lex(form)
			if len(fieldTokens) == 0 {
				continue
			}
			for i := range tokens {
				for _, phrase := range table.ZeroPhrases {
					if matchWords(tokens, i, lex(phrase), text) && matchWords(tokens, i+len(lex(phrase)), fieldTokens, text) && adjacent(tokens, i+len(lex(phrase))-1, i+len(lex(phrase)), text) {
						found["0"] = big.NewInt(0)
					}
				}
				for _, article := range table.IndefiniteArticles {
					if (!plural || form != forms[0]) && tokens[i].word == article && matchWords(tokens, i+1, fieldTokens, text) && adjacent(tokens, i, i+1, text) {
						found["1"] = big.NewInt(1)
					}
				}
			}
		}
	}
	return sortedNumbers(found)
}

func adjacent(tokens []numberToken, a, b int, text string) bool {
	return a >= 0 && b < len(tokens) && wordGap(text, tokens[a], tokens[b])
}
func matchWords(tokens []numberToken, start int, pattern []numberToken, text string) bool {
	if start+len(pattern) > len(tokens) {
		return false
	}
	for j, p := range pattern {
		if tokens[start+j].word != p.word || (j > 0 && !wordGap(text, tokens[start+j-1], tokens[start+j])) {
			return false
		}
	}
	return true
}

func containsMarker(text, marker string) bool {
	if strings.IndexFunc(marker, unicode.IsLetter) < 0 {
		return strings.Contains(text, marker)
	}
	pattern := regexp.MustCompile(`(?i)(?:^|[^\p{L}])` + regexp.QuoteMeta(marker) + `(?:$|[^\p{L}])`)
	return pattern.MatchString(text)
}

func parseAmount(amount, currency string, table languageTable) (*contract.ParsedAmount, string) {
	combined := amount + " " + currency
	for _, marker := range table.OtherCurrencies {
		if containsMarker(combined, marker) {
			return nil, "unsupported_currency"
		}
	}
	restCurrency := currency
	usd := false
	for _, marker := range table.USDMarkers {
		if containsMarker(combined, marker) {
			usd = true
		}
		if marker == "$" {
			restCurrency = strings.ReplaceAll(restCurrency, marker, "")
		} else {
			restCurrency = regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(marker)+`\b`).ReplaceAllString(restCurrency, "")
		}
	}
	if strings.TrimSpace(restCurrency) != "" {
		return nil, "unsupported_currency"
	}
	if !usd {
		return nil, "unparsed"
	}
	matches := amountNumbers.FindAllStringIndex(amount, -1)
	if len(matches) != 1 {
		return nil, "unparsed"
	}
	pair := matches[0]
	number := amount[pair[0]:pair[1]]
	if !amountLiteral.MatchString(number) {
		return nil, "unparsed"
	}
	rest := amount[:pair[0]] + " " + amount[pair[1]:]
	for _, marker := range table.USDMarkers {
		if marker == "$" {
			rest = strings.ReplaceAll(rest, marker, "")
		} else {
			rest = regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(marker)+`\b`).ReplaceAllString(rest, "")
		}
	}
	rest = strings.ToLower(strings.TrimSpace(rest))
	scale := int64(1)
	if rest != "" {
		var ok bool
		scale, ok = table.AmountScales[rest]
		if !ok {
			return nil, "unparsed"
		}
	}
	value, ok := new(big.Rat).SetString(strings.ReplaceAll(number, ",", ""))
	if !ok {
		return nil, "unparsed"
	}
	value.Mul(value, new(big.Rat).SetInt(new(big.Int).Mul(big.NewInt(scale), big.NewInt(100))))
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(value.Num(), value.Denom(), remainder)
	if new(big.Int).Lsh(remainder, 1).Cmp(value.Denom()) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	return &contract.ParsedAmount{Value: json.Number(quotient.String()), Currency: "USD", Unit: "cents"}, "parsed"
}

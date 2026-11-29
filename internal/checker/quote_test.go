package checker

import (
	"encoding/json"
	"math/rand"
	"reflect"
	"testing"

	"github.com/open-and-sustainable/jacquard/internal/contract"
)

func testTable(t *testing.T) languageTable {
	t.Helper()
	var table languageTable
	if err := json.Unmarshal(englishJSON, &table); err != nil {
		t.Fatal(err)
	}
	return table
}

func TestQuoteSpansAgainstRuneWindows(t *testing.T) {
	random := rand.New(rand.NewSource(42))
	alphabet := []rune("abé😀\u0301 ")
	makeText := func(length int) string {
		value := make([]rune, length)
		for i := range value {
			value[i] = alphabet[random.Intn(len(alphabet))]
		}
		return string(value)
	}
	for trial := 0; trial < 500; trial++ {
		text, quote := makeText(random.Intn(25)), makeText(1+random.Intn(8))
		source, needle := []rune(text), []rune(quote)
		want := []contract.Occurrence{}
		for i := 0; i+len(needle) <= len(source); i++ {
			if reflect.DeepEqual(source[i:i+len(needle)], needle) {
				want = append(want, contract.Occurrence{ByteStart: len(string(source[:i])), ByteEnd: len(string(source[:i+len(needle)])), CharStart: i, CharEnd: i + len(needle)})
			}
		}
		got := checkQuote(text, quote, testTable(t))
		if got.Exact != (len(want) > 0) || !reflect.DeepEqual(got.Occurrences, want) {
			t.Fatalf("%q / %q: %+v, want %+v", text, quote, got, want)
		}
	}
}

func TestQuoteOccurrencesAndUnicode(t *testing.T) {
	got := checkQuote("éaaaa café", "aa", testTable(t))
	want := []contract.Occurrence{{ByteStart: 2, ByteEnd: 4, CharStart: 1, CharEnd: 3}, {ByteStart: 3, ByteEnd: 5, CharStart: 2, CharEnd: 4}, {ByteStart: 4, ByteEnd: 6, CharStart: 3, CharEnd: 5}}
	if !got.Exact || got.Diagnosis != nil || !reflect.DeepEqual(got.Occurrences, want) {
		t.Fatalf("overlapping Unicode occurrences: %+v", got)
	}
	got = checkQuote("e\u0301!", "e\u0301", testTable(t))
	if got.Occurrences[0].CharEnd != 2 || got.Occurrences[0].ByteEnd != 3 {
		t.Fatalf("offsets count code points: %+v", got)
	}
}

func TestQuoteDiagnoses(t *testing.T) {
	for _, tc := range []struct{ text, quote, kind string }{
		{"three volunteers", "Three volunteers", "first_letter_case"},
		{"Three volunteers", "three volunteers", "first_letter_case"},
		{"alpha ... beta", "Alpha ... beta", "first_letter_case"},
		{"alpha x beta y beta", "alpha … beta", "ellipsis_gap"},
		{"‘three’—volunteers", "'three'-volunteers", "typography"},
		{"three\u00a0volunteers", "three volunteers", "typography"},
		{"three \n\tvolunteers", "three volunteers", "whitespace"},
		{"three volunteers", " three volunteers", "other"},
		{"é", "e\u0301", "other"},
		{"abcd y efg", "abcdXefg", "other"},
		{"", "anything", "other"},
	} {
		t.Run(tc.quote, func(t *testing.T) {
			got := checkQuote(tc.text, tc.quote, testTable(t))
			if got.Exact || len(got.Occurrences) != 0 || got.Diagnosis == nil || got.Diagnosis.Kind != tc.kind {
				t.Fatalf("diagnosis: %+v", got)
			}
			if tc.kind == "ellipsis_gap" && (len(got.Diagnosis.Pieces) != 2 || !reflect.DeepEqual(got.Diagnosis.Gaps, []int{3})) {
				t.Fatalf("ellipsis source spans: %+v", got.Diagnosis)
			}
			if tc.quote == "abcdXefg" && (got.Diagnosis.Prefix != "abcd" || got.Diagnosis.Suffix != "efg") {
				t.Fatalf("prefix/suffix: %+v", got.Diagnosis)
			}
		})
	}
}

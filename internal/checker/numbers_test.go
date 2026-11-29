package checker

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestCountGrammar(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []json.Number
	}{
		{"three volunteers", []json.Number{"3"}},
		{"between three and five", []json.Number{"3", "5"}},
		{"one hundred and five", []json.Number{"105"}},
		{"a hundred and five", []json.Number{"105"}},
		{"a million volunteers", []json.Number{"1000000"}},
		{"one thousand and five", []json.Number{"1005"}},
		{"one billion two million three thousand four hundred and five", []json.Number{"1002003405"}},
		{"twenty-one and twenty five", []json.Number{"21", "25"}},
		{"0, 003, 1,234 and 9007199254740993", []json.Number{"0", "3", "1234", "9007199254740993"}},
		{"one hundred volunteers and five staff", []json.Number{"5", "100"}},
		{"three,five.Three", []json.Number{"3", "5"}},
		{"2.5 volunteers, .5 staff, 21st place and 1,,000 mistakes", []json.Number{}},
		{"three point five volunteers", []json.Number{}},
		{"two and a half volunteers, three quarters, two and one third", []json.Number{}},
		{"twenty-first place, one hundredth and one hundred and first", []json.Number{}},
		{"minus three volunteers and negative five staff", []json.Number{}},
		{"-3 volunteers and −4 staff; 1/2 share", []json.Number{}},
		{"3-5 volunteers", []json.Number{"3", "5"}},
		{"a3 volunteers and 3people", []json.Number{}},
	} {
		t.Run(tc.text, func(t *testing.T) {
			if got := countLiterals(tc.text, testTable(t)); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("counts: %v, want %v", got, tc.want)
			}
		})
	}
}

func TestScopedImpliedCounts(t *testing.T) {
	for _, tc := range []struct {
		text   string
		fields []string
		want   []json.Number
	}{
		{"No volunteers attended.", []string{"volunteers"}, []json.Number{"0"}},
		{"A volunteer attended.", []string{"volunteers"}, []json.Number{"1"}},
		{"A volunteers attended.", []string{"volunteers"}, []json.Number{}},
		{"Not any people attended.", []string{"people"}, []json.Number{"0"}},
		{"A person attended.", []string{"people"}, []json.Number{"1"}},
		{"No staff attended.", []string{"volunteers"}, []json.Number{}},
		{"A volunteer attended.", nil, []json.Number{}},
		{"No. Volunteers attended.", []string{"volunteers"}, []json.Number{}},
	} {
		if got := impliedCounts(tc.text, tc.fields, testTable(t)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestAmountReading(t *testing.T) {
	for _, tc := range []struct{ amount, currency, state, cents string }{
		{"$1.5 million", "$", "parsed", "150000000"},
		{"1,234.56", "USD", "parsed", "123456"},
		{"0.005 dollars", "dollars", "parsed", "1"},
		{"0.004 dollars", "dollars", "parsed", "0"},
		{"$.50", "$", "parsed", "50"},
		{"$9007199254740993", "$", "parsed", "900719925474099300"},
		{"$2.5bn", "$", "parsed", "250000000000"},
		{"$3 to $5", "$", "unparsed", ""},
		{"$3-$5", "$", "unparsed", ""},
		{"-3", "USD", "unparsed", ""},
		{"1,,000", "USD", "unparsed", ""},
		{"€3", "EUR", "unsupported_currency", ""},
		{"$3", "CAD", "unsupported_currency", ""},
		{"3", "", "unparsed", ""},
	} {
		got, state := parseAmount(tc.amount, tc.currency, testTable(t))
		if state != tc.state {
			t.Errorf("%q/%q: state %s, want %s", tc.amount, tc.currency, state, tc.state)
			continue
		}
		if tc.cents != "" && (got == nil || got.Value.String() != tc.cents || got.Currency != "USD" || got.Unit != "cents") {
			t.Errorf("%q: %+v, want %s cents", tc.amount, got, tc.cents)
		}
		if tc.cents == "" && got != nil {
			t.Errorf("unexpected parsed amount: %+v", got)
		}
	}
}

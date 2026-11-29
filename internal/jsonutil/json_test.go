package jsonutil

import (
	"encoding/json"
	"testing"
)

func TestCanonicalNumbersAndObjects(t *testing.T) {
	input := []byte(`{"z":-0.000e20,"a":[1.2300e2,0.00120,9007199254740993,{"b":1e-3,"a":"é"}]}`)
	value, err := Decode(input)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Canonical(value)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"a":[123,0.0012,9007199254740993,{"a":"é","b":0.001}],"z":0}`
	if string(got) != want {
		t.Fatalf("canonical JSON: %s, want %s", got, want)
	}
	for _, n := range []string{"3.0", "3e2", "9007199254740993"} {
		if _, ok := Integer(json.Number(n)); !ok {
			t.Errorf("integral number rejected: %s", n)
		}
	}
	if _, ok := Integer(json.Number("2.5")); ok {
		t.Fatal("fraction accepted as integer")
	}
}

func TestDecodeRejectsMalformedValues(t *testing.T) {
	for _, data := range [][]byte{[]byte(`{} {}`), []byte(``), {'"', 0xff, '"'}, []byte(`"\ud800"`), []byte(`"\udc00"`), []byte(`"\ud800\ud800"`)} {
		if _, err := Decode(data); err == nil {
			t.Fatalf("accepted %q", data)
		}
	}
}

func TestUnicodeEscapesPreserveSourceText(t *testing.T) {
	for input, want := range map[string]string{`"\ud83d\ude00"`: "😀", `"\\ud800"`: `\ud800`, `"\u0000"`: "\x00"} {
		got, err := Decode([]byte(input))
		if err != nil || got != want {
			t.Fatalf("%s: %q, %v", input, got, err)
		}
	}
}

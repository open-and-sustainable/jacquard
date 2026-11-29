package transport

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/open-and-sustainable/jacquard/internal/contract"
)

func TestOperationErrorChannels(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  func([]byte) ([]byte, error)
		ok   bool
		code string
	}{
		{"negative report", func([]byte) ([]byte, error) { return []byte(`{"format":{"valid":false}}`), nil }, true, ""},
		{"invalid request", func([]byte) ([]byte, error) {
			return nil, &contract.OperationError{Code: "invalid_request", Message: "synthetic failure"}
		}, false, "invalid_request"},
		{"internal error", func([]byte) ([]byte, error) { return nil, errors.New("private implementation detail") }, false, "internal_error"},
		{"panic", func([]byte) ([]byte, error) { panic("synthetic panic") }, false, "internal_error"},
		{"invalid report", func([]byte) ([]byte, error) { return []byte(`{`), nil }, false, "internal_error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, ok := Operation(nil, tc.run)
			var got struct {
				OK    bool                     `json:"ok"`
				Error *contract.OperationError `json:"error"`
			}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if ok != tc.ok || got.OK != tc.ok || (tc.code != "" && (got.Error == nil || got.Error.Code != tc.code)) {
				t.Fatalf("envelope: %s (%v)", data, ok)
			}
		})
	}
}

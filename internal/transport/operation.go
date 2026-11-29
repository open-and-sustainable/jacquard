// Package transport encodes checker and audit operation results for JSON callers.
package transport

import (
	"encoding/json"
	"errors"

	"github.com/open-and-sustainable/jacquard/internal/contract"
	"github.com/open-and-sustainable/jacquard/internal/jsonutil"
)

const internalError = `{"error":{"code":"internal_error","message":"internal operation failure"},"ok":false}`

// Operation returns a canonical envelope and whether an operation produced a report.
// A negative evidence report is a successful operation. Panics never cross the C ABI.
func Operation(input []byte, run func([]byte) ([]byte, error)) (data []byte, ok bool) {
	defer func() {
		if recover() != nil {
			data = []byte(internalError)
			ok = false
		}
	}()
	report, err := run(input)
	var envelope map[string]any
	if err == nil {
		envelope = map[string]any{"ok": true, "report": json.RawMessage(report)}
	} else {
		var op *contract.OperationError
		if !errors.As(err, &op) {
			return []byte(internalError), false
		}
		envelope = map[string]any{"ok": false, "error": op}
	}
	data, encodeErr := jsonutil.Canonical(envelope)
	if encodeErr != nil {
		return []byte(internalError), false
	}
	return data, err == nil
}

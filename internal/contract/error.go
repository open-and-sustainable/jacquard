package contract

// OperationError describes an invalid request or an operation failure.
// Negative evidence findings belong in a report, not in an OperationError.
type OperationError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error returns the operation code and its human-readable explanation.
func (e *OperationError) Error() string { return e.Code + ": " + e.Message }

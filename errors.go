package feature

import "fmt"

// TaError represents an error in the technical analysis library
type TaError struct {
	Type ErrorType
	Msg  string
}

// ErrorType represents the type of error
type ErrorType int

const (
	// ErrorInvalidParameter indicates an invalid parameter was provided
	ErrorInvalidParameter ErrorType = iota
	// ErrorDataItemIncomplete indicates a data item is missing required fields
	ErrorDataItemIncomplete
	// ErrorDataItemInvalid indicates a data item has invalid values
	ErrorDataItemInvalid
)

// Error implements the error interface
func (e *TaError) Error() string {
	if e.Msg != "" {
		return e.Msg
	}
	switch e.Type {
	case ErrorInvalidParameter:
		return "invalid parameter"
	case ErrorDataItemIncomplete:
		return "data item is incomplete"
	case ErrorDataItemInvalid:
		return "data item is invalid"
	default:
		return "unknown error"
	}
}

// NewTaError creates a new TaError
func NewTaError(t ErrorType, msg string) *TaError {
	return &TaError{Type: t, Msg: msg}
}

// NewInvalidParameterError creates an error for invalid parameters
func NewInvalidParameterError(msg string) *TaError {
	return NewTaError(ErrorInvalidParameter, msg)
}

// NewDataItemIncompleteError creates an error for incomplete data items
func NewDataItemIncompleteError(msg string) *TaError {
	return NewTaError(ErrorDataItemIncomplete, msg)
}

// NewDataItemInvalidError creates an error for invalid data items
func NewDataItemInvalidError(msg string) *TaError {
	return NewTaError(ErrorDataItemInvalid, msg)
}

// IsInvalidParameter checks if the error is an invalid parameter error
func (e *TaError) IsInvalidParameter() bool {
	return e.Type == ErrorInvalidParameter
}

// IsDataItemIncomplete checks if the error is a data item incomplete error
func (e *TaError) IsDataItemIncomplete() bool {
	return e.Type == ErrorDataItemIncomplete
}

// IsDataItemInvalid checks if the error is a data item invalid error
func (e *TaError) IsDataItemInvalid() bool {
	return e.Type == ErrorDataItemInvalid
}

// FormatError formats an error with additional context
func FormatError(err error, context string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", context, err)
}

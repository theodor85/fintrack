package service

// AppError represents a business logic error
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

// Error codes
const (
	ErrValidation        = "VALIDATION_ERROR"
	ErrNotFound          = "NOT_FOUND"
	ErrHasChildren       = "HAS_CHILDREN"
	ErrCodeLimitExceeded = "CODE_LIMIT_EXCEEDED"
	ErrDuplicateName     = "DUPLICATE_NAME"
	ErrInvalidParent     = "INVALID_PARENT"
)

// NewValidationError creates a new validation error
func NewValidationError(message string) *AppError {
	return &AppError{Code: ErrValidation, Message: message}
}

// NewNotFoundError creates a new not found error
func NewNotFoundError(message string) *AppError {
	return &AppError{Code: ErrNotFound, Message: message}
}

// NewHasChildrenError creates a new has children error
func NewHasChildrenError(message string) *AppError {
	return &AppError{Code: ErrHasChildren, Message: message}
}

// NewCodeLimitExceededError creates a new code limit exceeded error
func NewCodeLimitExceededError(message string) *AppError {
	return &AppError{Code: ErrCodeLimitExceeded, Message: message}
}

// NewInvalidParentError creates a new invalid parent error
func NewInvalidParentError(message string) *AppError {
	return &AppError{Code: ErrInvalidParent, Message: message}
}

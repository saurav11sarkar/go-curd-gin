package utils

type AppError struct {
	Message string
	Code    int
}

func NewAppError(msg string, code int) *AppError {
	return &AppError{Message: msg, Code: code}
}

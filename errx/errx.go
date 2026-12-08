// Package errx provide app errors.
package errx

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func WithMessage(err *AppError, message string) *AppError {
	return &AppError{Code: err.Code, Message: message, Status: err.Status, Err: err.Err}
}

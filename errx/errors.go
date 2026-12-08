package errx

var (
	ErrBadRequest = &AppError{
		Code:    400,
		Message: "Bad request",
		Status:  400,
	}
	ErrUnauthorized = &AppError{
		Code:    401,
		Message: "Unauthorized",
		Status:  401,
	}
	ErrForbidden = &AppError{
		Code:    403,
		Message: "Forbidden",
		Status:  403,
	}
	ErrNotFound = &AppError{
		Code:    404,
		Message: "Resource not found",
		Status:  404,
	}
	ErrConflict = &AppError{
		Code:    409,
		Message: "Conflict",
		Status:  409,
	}
	ErrInternal = &AppError{
		Code:    500,
		Message: "Internal server error",
		Status:  500,
	}
)

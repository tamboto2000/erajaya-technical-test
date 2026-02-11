package common

type ValidationErrorField struct {
	Field    string   `json:"field"`
	Messages []string `json:"messages"`
}

type ValidationError struct {
	Message string
	Fields  []ValidationErrorField
}

func (validationErr ValidationError) Error() string {
	return validationErr.Message
}

func NewValidationError(msg string, fields []ValidationErrorField) ValidationError {
	if msg == "" {
		msg = "Validation failed"
	}

	return ValidationError{
		Message: msg,
		Fields:  fields,
	}
}

type AlreadyExistsError struct {
	Message string
}

func (alreadyExistsErr AlreadyExistsError) Error() string {
	return alreadyExistsErr.Message
}

func NewAlreadyExistsError(msg string) AlreadyExistsError {
	return AlreadyExistsError{Message: msg}
}

type NotFoundError struct {
	Message string
}

func (notFoundErr NotFoundError) Error() string {
	return notFoundErr.Message
}

func NewNotFoundError(msg string) NotFoundError {
	return NotFoundError{Message: msg}
}

type OverloadError struct {
	Message string
}

func (overloadErr OverloadError) Error() string {
	if overloadErr.Message == "" {
		overloadErr.Message = "Process overload"
	}

	return overloadErr.Message
}

func NewOverloadError(msg string) OverloadError {
	return OverloadError{Message: msg}
}

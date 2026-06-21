package handler

import "github.com/go-playground/validator/v10"

// CustomValidator は Echo の echo.Validator interface を validator/v10 で実装する。
type CustomValidator struct {
	v *validator.Validate
}

func NewValidator() *CustomValidator {
	return &CustomValidator{v: validator.New()}
}

func (cv *CustomValidator) Validate(i any) error {
	return cv.v.Struct(i)
}

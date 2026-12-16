package domain

import validation "github.com/go-ozzo/ozzo-validation/v4"

type Workspace struct {
	ID   int
	Name string
}

func (w Workspace) Validate() error {
	if err := validation.ValidateStruct(
		&w,
		validation.Field(&w.Name, validation.By(notBlank)),
	); err != nil {
		return NewError(CodeInvalidInput, err.Error())
	}

	return nil
}

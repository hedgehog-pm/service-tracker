package domain

import validation "github.com/go-ozzo/ozzo-validation/v4"

type Project struct {
	ID               int
	WorkspaceID      int
	Key              string
	Name             string
	NextNumber       int
	WorkflowSchemeID int
	PrioritySchemeID int
}

func NewProject(workspaceID int, key, name string) Project {
	return Project{
		WorkspaceID: workspaceID,
		Key:         key,
		Name:        name,
		NextNumber:  1,
	}
}

func (p Project) Validate() error {
	if err := validation.ValidateStruct(
		&p,
		validation.Field(&p.Name, validation.By(notBlank)),
	); err != nil {
		return NewError(CodeInvalidInput, err.Error())
	}

	return nil
}

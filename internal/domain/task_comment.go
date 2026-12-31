package domain

import "time"

type TaskComment struct {
	ID        int
	TaskID    int
	AuthorID  int
	ReplyToID *int
	Body      *string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func ValidateCommentBody(body string) error {
	if err := notBlank(body); err != nil {
		return NewError(CodeInvalidInput, "comment body must not be blank")
	}

	return nil
}

package domain

import "time"

var ErrTaskAttachmentNotFound = NewError(CodeNotFound, "task attachment not found")

type TaskAttachment struct {
	ID        string
	TaskID    int
	AuthorID  int
	Name      string
	Size      int64
	CreatedAt time.Time
}

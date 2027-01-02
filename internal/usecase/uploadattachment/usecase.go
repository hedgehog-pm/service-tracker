package uploadattachment

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/hedgehog-pm/service-tracker/internal/access"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

const MaxSize = 10 << 20

var ErrTooLarge = errors.New("attachment exceeds 10 MiB")

type Params struct {
	ProjectID int
	TaskID    int
	Name      string
	Body      io.Reader
}

type Usecase struct {
	tasks       taskRepository
	attachments attachmentRepository
	objects     objectStore
}

func New(tasks taskRepository, attachments attachmentRepository, objects objectStore) *Usecase {
	return &Usecase{tasks: tasks, attachments: attachments, objects: objects}
}

func (u *Usecase) Do(ctx context.Context, p Params) (domain.TaskAttachment, error) {
	if err := access.Project(p.ProjectID).RequireTaskComment(ctx); err != nil {
		return domain.TaskAttachment{}, err
	}

	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return domain.TaskAttachment{}, domain.ErrUnauthorized
	}

	name := strings.TrimSpace(p.Name)
	if !validName(name) {
		return domain.TaskAttachment{}, domain.NewError(domain.CodeInvalidInput, "invalid file name")
	}

	if _, err := u.tasks.GetTask(ctx, p.ProjectID, p.TaskID); err != nil {
		return domain.TaskAttachment{}, err
	}

	data, err := io.ReadAll(io.LimitReader(p.Body, MaxSize+1))
	if err != nil || len(data) == 0 {
		return domain.TaskAttachment{}, domain.NewError(domain.CodeInvalidInput, "invalid or empty file")
	}

	if len(data) > MaxSize {
		return domain.TaskAttachment{}, ErrTooLarge
	}

	attachment := domain.TaskAttachment{
		ID:        uuid.NewString(),
		TaskID:    p.TaskID,
		AuthorID:  userID,
		Name:      name,
		Size:      int64(len(data)),
		CreatedAt: time.Now().UTC().Truncate(time.Microsecond),
	}

	if err := u.attachments.QueueObjectDeletion(ctx, attachment.ID, attachment.CreatedAt.Add(time.Hour)); err != nil {
		return domain.TaskAttachment{}, err
	}

	uploadCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	if err := u.objects.Put(uploadCtx, attachment.ID, bytes.NewReader(data), attachment.Size); err != nil {
		return domain.TaskAttachment{}, err
	}

	if err := u.attachments.InsertTaskAttachment(ctx, p.ProjectID, attachment); err != nil {
		return domain.TaskAttachment{}, err
	}

	return attachment, nil
}

func validName(name string) bool {
	return name != "" && name != "." && name != ".." &&
		utf8.ValidString(name) && !strings.ContainsAny(name, "/\\") &&
		strings.IndexFunc(name, unicode.IsControl) == -1
}

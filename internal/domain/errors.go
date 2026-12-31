package domain

type Code string

const (
	CodeInvalidInput  Code = "invalid_input"
	CodeUnauthorized  Code = "unauthorized"
	CodeForbidden     Code = "forbidden"
	CodeNotFound      Code = "not_found"
	CodeConflict      Code = "conflict"
	CodeInternalError Code = "internal_error"
)

type Error struct {
	Code    Code
	Message string
}

func NewError(code Code, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

func (e *Error) Error() string {
	return e.Message
}

var (
	ErrUnauthorized          = NewError(CodeUnauthorized, "authentication required")
	ErrForbidden             = NewError(CodeForbidden, "access denied")
	ErrBoardNotFound         = NewError(CodeNotFound, "board not found")
	ErrBoardSchemeShared     = NewError(CodeConflict, "columns belong to a shared board scheme")
	ErrBoardColumnNotFound   = NewError(CodeNotFound, "board column not found")
	ErrStatusUnavailable     = NewError(CodeInvalidInput, "status is not available in this project")
	ErrStatusAlreadyMapped   = NewError(CodeConflict, "status already belongs to another column")
	ErrRankExhausted         = NewError(CodeConflict, "task order requires rebalancing")
	ErrWorkspaceNotFound     = NewError(CodeNotFound, "workspace not found")
	ErrProjectNotFound       = NewError(CodeNotFound, "project not found")
	ErrTaskNotFound          = NewError(CodeNotFound, "task not found")
	ErrTaskCommentNotFound   = NewError(CodeNotFound, "task comment not found")
	ErrTaskWorklogNotFound   = NewError(CodeNotFound, "task worklog not found")
	ErrTransitionNotFound    = NewError(CodeNotFound, "transition not found")
	ErrTransitionUnavailable = NewError(
		CodeConflict,
		"transition is not available from the current state",
	)
	ErrTaskTypeUnavailable = NewError(
		CodeInvalidInput,
		"task type is not available in this project",
	)
	ErrModuleNotFound   = NewError(CodeNotFound, "module not found")
	ErrInvalidReference = NewError(
		CodeInvalidInput,
		"referenced resource is missing or not available in this context",
	)
	ErrResourceInUse       = NewError(CodeConflict, "resource is in use")
	ErrAlreadyExists       = NewError(CodeConflict, "resource already exists")
	ErrInternalServerError = NewError(CodeInternalError, "internal error")
)

package taskworklog

import (
	"database/sql"

	"github.com/samber/lo"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/taskworklog"
)

func worklogToDomain(row bobgen.GetTaskWorklogRow) domain.TaskWorklog {
	return domain.TaskWorklog{
		ID:               row.ID,
		TaskID:           row.TaskID,
		UserID:           nullToPointer(row.UserID),
		StartedAt:        row.StartedAt,
		TimeSpentSeconds: row.TimeSpentSeconds,
		Comment:          nullToPointer(row.Comment),
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}

func pointerToNull[T any](value *T) sql.Null[T] {
	return sql.Null[T]{V: lo.FromPtr(value), Valid: value != nil}
}

func nullToPointer[T any](value sql.Null[T]) *T {
	if !value.Valid {
		return nil
	}

	return &value.V
}

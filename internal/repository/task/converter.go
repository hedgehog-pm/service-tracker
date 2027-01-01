package task

import (
	"database/sql"

	"github.com/samber/lo"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/task"
)

func insertedTaskToDomain(task domain.Task, row bobgen.InsertTaskRow) domain.Task {
	task.ID = row.ID
	task.CreatedAt = row.CreatedAt
	task.UpdatedAt = row.UpdatedAt

	return task
}

func updatedTaskToDomain(task domain.Task, row bobgen.UpdateTaskRow) domain.Task {
	task.CreatedAt = row.CreatedAt
	task.UpdatedAt = row.UpdatedAt

	return task
}

func pointerToNull[T any](value *T) sql.Null[T] {
	return sql.Null[T]{
		V:     lo.FromPtr(value),
		Valid: value != nil,
	}
}

func taskToDomain(row bobgen.GetTaskRow) domain.Task {
	return domain.Task{
		ID:              row.ID,
		ParentID:        nullToPointer(row.ParentID),
		CreatedBy:       nullToPointer(row.CreatedBy),
		AssigneeIDs:     row.AssigneeIds,
		ProjectID:       row.ProjectID,
		ProjectKey:      row.ProjectKey,
		Number:          row.Number,
		Rank:            row.Rank,
		TaskTypeID:      row.TaskTypeID,
		WorkflowID:      row.WorkflowID,
		StatusID:        row.StatusID,
		Title:           row.Title,
		Description:     row.Description,
		PriorityID:      row.PriorityID,
		ModuleID:        nullToPointer(row.ModuleID),
		EstimateSeconds: nullToPointer(row.EstimateSeconds),
		DueDate:         nullToPointer(row.DueDate),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

func nullToPointer[T any](value sql.Null[T]) *T {
	if !value.Valid {
		return nil
	}

	return &value.V
}

package task

import "github.com/hedgehog-pm/service-tracker/internal/domain"

type Details struct {
	domain.Task
	Parent   *Preview
	Subtasks []Preview
}

type Preview struct {
	ID     int
	Key    string
	Title  string
	Status domain.Status
}

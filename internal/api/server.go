package api

import (
	"fmt"

	"github.com/labstack/echo/v5"

	"github.com/hedgehog-pm/service-tracker/internal/generated/api/boards"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/modules"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/priorities"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/projects"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/statuses"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/tasks"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/tasktypes"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/taskworklogs"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/transitions"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/workspaces"
)

func NewServer(
	projectHandler projects.StrictServerInterface,
	statusHandler statuses.StrictServerInterface,
	moduleHandler modules.StrictServerInterface,
	taskHandler tasks.StrictServerInterface,
	taskWorklogHandler taskworklogs.StrictServerInterface,
	transitionHandler transitions.StrictServerInterface,
	taskTypeHandler tasktypes.StrictServerInterface,
	priorityHandler priorities.StrictServerInterface,
	boardHandler boards.StrictServerInterface,
	workspaceHandler workspaces.StrictServerInterface,
) (*echo.Echo, error) {
	projectSpec, err := projects.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load projects OpenAPI contract: %w", err)
	}

	statusSpec, err := statuses.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load statuses OpenAPI contract: %w", err)
	}

	moduleSpec, err := modules.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load modules OpenAPI contract: %w", err)
	}

	transitionsSpec, err := transitions.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load transitions OpenAPI contract: %w", err)
	}

	tasktypesSpec, err := tasktypes.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load tasktypes OpenAPI contract: %w", err)
	}

	prioritiesSpec, err := priorities.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load priorities OpenAPI contract: %w", err)
	}

	server := echo.New()
	server.HTTPErrorHandler = HTTPErrorHandler
	projects.RegisterHandlers(
		server.Group("", requestValidator(projectSpec)),
		projects.NewStrictHandler(projectHandler, nil),
	)
	statuses.RegisterHandlers(
		server.Group("", requestValidator(statusSpec)),
		statuses.NewStrictHandler(statusHandler, nil),
	)
	modules.RegisterHandlers(
		server.Group("", requestValidator(moduleSpec)),
		modules.NewStrictHandler(moduleHandler, nil),
	)

	if err := registerTasks(server, taskHandler, taskWorklogHandler); err != nil {
		return nil, err
	}

	transitions.RegisterHandlers(
		server.Group("", requestValidator(transitionsSpec)),
		transitions.NewStrictHandler(transitionHandler, nil),
	)
	tasktypes.RegisterHandlers(
		server.Group("", requestValidator(tasktypesSpec)),
		tasktypes.NewStrictHandler(taskTypeHandler, nil),
	)
	priorities.RegisterHandlers(
		server.Group("", requestValidator(prioritiesSpec)),
		priorities.NewStrictHandler(priorityHandler, nil),
	)

	if err := registerBoards(server, boardHandler); err != nil {
		return nil, err
	}

	if err := registerWorkspaces(server, workspaceHandler); err != nil {
		return nil, err
	}

	return server, nil
}

func registerBoards(
	server *echo.Echo,
	handler boards.StrictServerInterface,
) error {
	boardSpec, err := boards.GetSpec()
	if err != nil {
		return fmt.Errorf("load boards OpenAPI contract: %w", err)
	}

	boards.RegisterHandlers(
		server.Group("", requestValidator(boardSpec)),
		boards.NewStrictHandler(handler, nil),
	)

	return nil
}

func registerWorkspaces(
	server *echo.Echo,
	handler workspaces.StrictServerInterface,
) error {
	workspaceSpec, err := workspaces.GetSpec()
	if err != nil {
		return fmt.Errorf("load workspaces OpenAPI contract: %w", err)
	}

	workspaces.RegisterHandlers(
		server.Group("", requestValidator(workspaceSpec)),
		workspaces.NewStrictHandler(handler, nil),
	)

	return nil
}

func registerTasks(
	server *echo.Echo,
	taskHandler tasks.StrictServerInterface,
	taskWorklogHandler taskworklogs.StrictServerInterface,
) error {
	taskSpec, err := tasks.GetSpec()
	if err != nil {
		return fmt.Errorf("load tasks OpenAPI contract: %w", err)
	}

	worklogSpec, err := taskworklogs.GetSpec()
	if err != nil {
		return fmt.Errorf("load task worklogs OpenAPI contract: %w", err)
	}

	tasks.RegisterHandlers(
		server.Group("", requestValidator(taskSpec)),
		tasks.NewStrictHandler(taskHandler, nil),
	)
	taskworklogs.RegisterHandlers(
		server.Group("", requestValidator(worklogSpec)),
		taskworklogs.NewStrictHandler(taskWorklogHandler, nil),
	)

	return nil
}

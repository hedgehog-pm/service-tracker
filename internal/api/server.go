package api

import (
	"fmt"

	"github.com/labstack/echo/v5"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

type Handler struct {
	*WorkspaceHandler
	*ProjectHandler
	*StatusHandler
	*ModuleHandler
	*TaskHandler
	*TaskAttachmentHandler
	*TaskCommentHandler
	*TaskWorklogHandler
	*TransitionHandler
	*TaskTypeHandler
	*PriorityHandler
	*BoardHandler
}

func NewServer(handler generated.StrictServerInterface) (*echo.Echo, error) {
	spec, err := generated.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load OpenAPI contract: %w", err)
	}

	server := echo.New()
	server.HTTPErrorHandler = HTTPErrorHandler
	generated.RegisterHandlers(authenticatedGroup(server, spec), generated.NewStrictHandler(handler, nil))

	return server, nil
}

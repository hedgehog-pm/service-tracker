package access

import (
	"context"
	"fmt"
	"strconv"

	contracts "github.com/hedgehog-pm/authz-contracts"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

func Project(id int) contracts.Project {
	return contracts.Project(strconv.Itoa(id))
}

func Workspace(id int) contracts.Workspace {
	return contracts.Workspace(strconv.Itoa(id))
}

func VisibleProjects(ctx context.Context) ([]int, error) {
	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return nil, domain.ErrUnauthorized
	}

	visible, err := contracts.LookupViewProjectResources(ctx, contracts.CheckProjectViewInputs{
		User: []contracts.User{contracts.User(strconv.Itoa(userID))},
	})
	if err != nil {
		return nil, err
	}

	return resourceIDs(visible.Definite)
}

func TaskViewProjects(ctx context.Context, userID int) ([]int, error) {
	visible, err := contracts.LookupTaskViewProjectResources(ctx, contracts.CheckProjectTaskViewInputs{
		User: []contracts.User{contracts.User(strconv.Itoa(userID))},
	})
	if err != nil {
		return nil, err
	}

	return resourceIDs(visible.Definite)
}

func VisibleWorkspaces(ctx context.Context) ([]int, error) {
	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return nil, domain.ErrUnauthorized
	}

	visible, err := contracts.LookupViewWorkspaceResources(ctx, contracts.CheckWorkspaceViewInputs{
		User: []contracts.User{contracts.User(strconv.Itoa(userID))},
	})
	if err != nil {
		return nil, err
	}

	return resourceIDs(visible.Definite)
}

func resourceIDs[T ~string](resources []T) ([]int, error) {
	ids := make([]int, len(resources))
	for i, resource := range resources {
		id, err := strconv.Atoi(string(resource))
		if err != nil {
			return nil, fmt.Errorf("parse SpiceDB resource ID %q: %w", resource, err)
		}

		ids[i] = id
	}

	return ids, nil
}

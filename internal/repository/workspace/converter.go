package workspace

import (
	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/workspace"
)

func workspaceToDomain(row bobgen.GetWorkspaceRow) domain.Workspace {
	return domain.Workspace{
		ID:   row.ID,
		Name: row.Name,
	}
}

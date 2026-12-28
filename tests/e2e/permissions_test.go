package e2e

import (
	"fmt"
	"strconv"
	"testing"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/hedgehog-pm/authzed-codegen/pkg/authz"
	engine "github.com/hedgehog-pm/authzed-codegen/pkg/authz/spicedb"
	"github.com/stretchr/testify/require"

	"github.com/hedgehog-pm/service-tracker/internal/storage/spicedb"
)

const (
	spiceToken                  = "tracker-e2e"
	testSystem contracts.System = "tracker"
)

func (p Project) Resource() contracts.Project {
	return contracts.Project(strconv.Itoa(p.ID))
}

func (p Project) Grant(t testing.TB, user *Client, permissions ...contracts.RelationProjectRole) {
	t.Helper()

	project := p.Resource()
	subject := user.Subject()
	id := fmt.Sprintf("project-%s-user-%s", project, subject)
	role := contracts.ProjectRole(id)
	assignment := contracts.ProjectAssignment(id)
	relations := []authz.Relationship{
		project.Participant(subject),
		project.RoleAssignment(assignment),
		assignment.AssignedUser(subject),
		assignment.Role(role),
	}

	wildcards := contracts.ProjectRoleWildcardRelations()
	for _, permission := range permissions {
		relation, ok := wildcards[permission]
		require.True(t, ok, "unknown project role permission %q", permission)

		relations = append(relations, relation(role))
	}

	p.client.SeedPermissions(t, relations...)
}

func (c *Client) Subject() contracts.User {
	return contracts.User(strconv.Itoa(c.userID))
}

func (s Service) initPermissions(t testing.TB) {
	t.Helper()

	ctx := t.Context()
	container, err := s.stack.ServiceContainer(ctx, "spicedb")
	require.NoError(t, err)

	endpoint, err := container.PortEndpoint(ctx, "50051/tcp", "")
	require.NoError(t, err)

	client, err := spicedb.Open(endpoint, spiceToken)
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, client.Close())
	})

	_, err = client.WriteSchema(ctx, &v1.WriteSchemaRequest{Schema: contracts.SchemaText})
	require.NoError(t, err)

	s.API.permissions = engine.NewEngine(client)
	s.API.SeedPermissions(t, testSystem.Administrator(s.API.Subject()))
}

func (c *Client) SeedPermissions(t testing.TB, relationships ...authz.Relationship) {
	t.Helper()

	updates := make([]authz.RelationUpdate, len(relationships))
	for i, relationship := range relationships {
		updates[i] = authz.RelationUpdate{Relationship: relationship, Present: true}
	}

	_, err := c.permissions.WriteRelations(t.Context(), updates)
	require.NoError(t, err)
}

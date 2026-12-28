package e2e

import (
	"strconv"
	"testing"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/hedgehog-pm/authzed-codegen/pkg/authz"
	engine "github.com/hedgehog-pm/authzed-codegen/pkg/authz/spicedb"
	"github.com/stretchr/testify/require"

	"github.com/hedgehog-pm/service-tracker/internal/storage/spicedb"
)

const spiceToken = "tracker-e2e"

func (p Project) Resource() contracts.Project {
	return contracts.Project(strconv.Itoa(p.ID))
}

func (c *Client) Subject() contracts.User {
	return contracts.User(strconv.Itoa(c.userID))
}

func (s Service) SeedPermissions(t testing.TB, relationships ...authz.Relationship) {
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

	updates := make([]authz.RelationUpdate, len(relationships))
	for i, relationship := range relationships {
		updates[i] = authz.RelationUpdate{Relationship: relationship, Present: true}
	}

	_, err = engine.NewEngine(client).WriteRelations(ctx, updates)
	require.NoError(t, err)
}

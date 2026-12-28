package e2e

import (
	"testing"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	"github.com/authzed/authzed-go/v1"
	"github.com/authzed/grpcutil"
	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/hedgehog-pm/authzed-codegen/pkg/authz"
	"github.com/hedgehog-pm/authzed-codegen/pkg/authz/spicedb"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const spiceToken = "tracker-e2e"

func (s Service) SeedPermissions(t testing.TB, relationships ...authz.Relationship) {
	t.Helper()

	ctx := t.Context()
	container, err := s.stack.ServiceContainer(ctx, "spicedb")
	require.NoError(t, err)

	endpoint, err := container.PortEndpoint(ctx, "50051/tcp", "")
	require.NoError(t, err)

	client, err := authzed.NewClient(
		endpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpcutil.WithInsecureBearerToken(spiceToken),
	)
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

	_, err = spicedb.NewEngine(client).WriteRelations(ctx, updates)
	require.NoError(t, err)
}

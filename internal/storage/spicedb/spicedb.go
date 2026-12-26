package spicedb

import (
	"errors"
	"fmt"

	"github.com/authzed/authzed-go/v1"
	"github.com/authzed/grpcutil"
	"github.com/hedgehog-pm/authzed-codegen/pkg/authz"
	engine "github.com/hedgehog-pm/authzed-codegen/pkg/authz/spicedb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func Open(endpoint, token string) (*authzed.Client, error) {
	if endpoint == "" || token == "" {
		return nil, errors.New("SPICEDB_ENDPOINT and SPICEDB_TOKEN are required")
	}

	client, err := authzed.NewClient(
		endpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpcutil.WithInsecureBearerToken(token),
	)
	if err != nil {
		return nil, fmt.Errorf("open SpiceDB: %w", err)
	}

	permissions := engine.NewEngine(client, engine.WithDefaultConsistency(authz.FullyConsistent()))
	permissions.SetProduction(true)
	authz.SetDefaultEngine(permissions)

	return client, nil
}

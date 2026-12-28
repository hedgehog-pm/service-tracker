package config

import (
	"cmp"
	"errors"
	"os"
	"strings"
)

type SpiceDB struct {
	Endpoint string
	Token    string
	systemID string
}

func (c SpiceDB) SystemID() string {
	return c.systemID
}

func LoadSpiceDB() (SpiceDB, error) {
	cfg := SpiceDB{
		Endpoint: cmp.Or(os.Getenv("SPICEDB_ENDPOINT"), "localhost:50051"),
		Token:    os.Getenv("SPICEDB_TOKEN"),
		systemID: os.Getenv("SPICEDB_SYSTEM_ID"),
	}
	if strings.TrimSpace(cfg.systemID) == "" {
		return SpiceDB{}, errors.New("SPICEDB_SYSTEM_ID is not set")
	}

	return cfg, nil
}

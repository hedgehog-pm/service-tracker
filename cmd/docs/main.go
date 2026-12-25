package main

import (
	"encoding/json"
	"log/slog"
	"os"

	"github.com/oapi-codegen/oapi-codegen/v2/pkg/util"
)

func main() {
	opts := util.LoadSwaggerWithOverlayOpts{Path: "api/server/common/overlay.yaml", Strict: true}
	out := json.NewEncoder(os.Stdout)

	for _, path := range os.Args[1:] {
		spec, err := util.LoadSwaggerWithOverlay(path, opts)
		if err != nil {
			slog.Error("build OpenAPI documentation", "file", path, "error", err)
			os.Exit(1)
		}

		if err := out.Encode(spec); err != nil {
			slog.Error("build OpenAPI documentation", "file", path, "error", err)
			os.Exit(1)
		}
	}
}

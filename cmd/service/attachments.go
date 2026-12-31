package main

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/hedgehog-pm/service-tracker/internal/api"
	taskrepository "github.com/hedgehog-pm/service-tracker/internal/repository/task"
	taskattachmentrepository "github.com/hedgehog-pm/service-tracker/internal/repository/taskattachment"
	"github.com/hedgehog-pm/service-tracker/internal/storage/s3"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/deleteobjects"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/taskattachment"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/uploadattachment"
)

func openAttachments() (*s3.Store, error) {
	endpoint := os.Getenv("S3_ENDPOINT")
	bucket := os.Getenv("S3_BUCKET")
	key := os.Getenv("S3_ACCESS_KEY")

	secret := os.Getenv("S3_SECRET_KEY")
	if endpoint == "" && bucket == "" && key == "" && secret == "" {
		return nil, nil
	}

	return s3.New(endpoint, bucket, key, secret)
}

func cleanAttachments(ctx context.Context, cleanup *deleteobjects.Usecase) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		if err := cleanup.Do(ctx); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "clean up attachments", "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func serveTracker(
	ctx context.Context,
	handler api.Handler,
	tasks *taskrepository.Postgres,
	attachments *taskattachmentrepository.Postgres,
) error {
	objects, err := openAttachments()
	if err != nil {
		return err
	}

	if objects != nil {
		handler.TaskAttachmentHandler = api.NewTaskAttachmentHandler(
			taskattachment.New(attachments, objects),
			uploadattachment.New(tasks, attachments, objects),
		)
		cleanupCtx, cancel := context.WithCancel(ctx)

		var workers sync.WaitGroup
		workers.Go(func() { cleanAttachments(cleanupCtx, deleteobjects.New(attachments, objects)) })

		defer workers.Wait()
		defer cancel()
	}

	server, err := api.NewServer(handler)
	if err != nil {
		return err
	}

	return serve(ctx, server)
}

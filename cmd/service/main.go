package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hedgehog-pm/service-tracker/internal/access/spicedb"
	"github.com/hedgehog-pm/service-tracker/internal/api"
	"github.com/hedgehog-pm/service-tracker/internal/config"
	boardrepository "github.com/hedgehog-pm/service-tracker/internal/repository/board"
	modulerepository "github.com/hedgehog-pm/service-tracker/internal/repository/module"
	priorityrepository "github.com/hedgehog-pm/service-tracker/internal/repository/priority"
	projectrepository "github.com/hedgehog-pm/service-tracker/internal/repository/project"
	statusrepository "github.com/hedgehog-pm/service-tracker/internal/repository/status"
	taskrepository "github.com/hedgehog-pm/service-tracker/internal/repository/task"
	taskattachmentrepository "github.com/hedgehog-pm/service-tracker/internal/repository/taskattachment"
	taskcommentrepository "github.com/hedgehog-pm/service-tracker/internal/repository/taskcomment"
	taskworklogrepository "github.com/hedgehog-pm/service-tracker/internal/repository/taskworklog"
	workflowrepository "github.com/hedgehog-pm/service-tracker/internal/repository/workflow"
	workspacerepository "github.com/hedgehog-pm/service-tracker/internal/repository/workspace"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/addprojectmember"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/board"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/createboardcolumn"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/createproject"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/createtask"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/createworkspace"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/deleteboardcolumn"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/deleteproject"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/deleteprojectmember"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/deletetask"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/deletetaskcomment"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/deleteworkspacemember"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/listboardcolumntasks"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/listboards"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/listmodules"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/listtasks"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/listtasktransitions"
	moduleusecase "github.com/hedgehog-pm/service-tracker/internal/usecase/module"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/moveboardtask"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/priority"
	projectusecase "github.com/hedgehog-pm/service-tracker/internal/usecase/project"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/projectsummary"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/projectworklogs"
	statususecase "github.com/hedgehog-pm/service-tracker/internal/usecase/status"
	taskusecase "github.com/hedgehog-pm/service-tracker/internal/usecase/task"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/taskcomment"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/taskdirectory"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/tasktype"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/taskworklog"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/transitiontask"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/updateboardcolumn"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/updatetask"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/workspace"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.ErrorContext(ctx, "service failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}

	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	spiceCfg, err := config.LoadSpiceDB()
	if err != nil {
		return err
	}

	permissions, err := spicedb.Open(spiceCfg.Endpoint, spiceCfg.Token)
	if err != nil {
		return err
	}
	defer func() { _ = permissions.Close() }()

	spicedb.SetDefaultEngine(permissions)

	tasks := taskrepository.NewPostgres(db)
	projects := projectrepository.NewPostgres(db)
	transactor := postgres.NewTransactor(db)
	workflows := workflowrepository.NewPostgres(db)
	priorities := priorityrepository.NewPostgres(db)
	attachments := taskattachmentrepository.NewPostgres(db)
	comments := taskcommentrepository.NewPostgres(db)
	worklogs := taskworklogrepository.NewPostgres(db)
	statuses := statusrepository.NewPostgres(db)
	modules := modulerepository.NewPostgres(db)
	boards := boardrepository.NewPostgres(db)
	workspaces := workspacerepository.NewPostgres(db)

	handler := api.Handler{
		WorkspaceHandler: api.NewWorkspaceHandler(
			workspace.New(workspaces, workspaces),
			createworkspace.New(workspaces, transactor, spiceCfg),
			deleteworkspacemember.New(workspaces, projects, tasks, transactor),
		),
		ProjectHandler: api.NewProjectHandler(
			projectusecase.New(projects, projects),
			deleteproject.New(projects, tasks, comments, attachments, transactor),
			createproject.New(projects, workspaces, boards, workflows, priorities, transactor),
			addprojectmember.New(projects, workspaces, transactor),
			deleteprojectmember.New(projects, tasks, transactor),
			projectsummary.New(projects),
		),
		StatusHandler: api.NewStatusHandler(statususecase.New(statuses, projects)),
		ModuleHandler: api.NewModuleHandler(
			moduleusecase.New(modules),
			listmodules.New(modules, projects),
		),
		TaskHandler: api.NewTaskHandler(
			taskusecase.New(tasks, tasks),
			deletetask.New(tasks, comments, attachments, transactor),
			createtask.New(tasks, tasks, projects, workflows, priorities, transactor),
			listtasks.New(tasks),
			taskdirectory.New(tasks),
			updatetask.New(tasks, transactor),
		),
		TaskCommentHandler: api.NewTaskCommentHandler(taskcomment.New(comments), deletetaskcomment.New(comments, transactor)),
		TaskWorklogHandler: api.NewTaskWorklogHandler(
			taskworklog.New(worklogs),
			projectworklogs.New(worklogs),
		),
		TransitionHandler: api.NewTransitionHandler(
			listtasktransitions.New(tasks, workflows),
			transitiontask.New(tasks, workflows, transactor),
		),
		TaskTypeHandler: api.NewTaskTypeHandler(tasktype.New(workflows, projects)),
		PriorityHandler: api.NewPriorityHandler(priority.New(priorities, projects)),
		BoardHandler: api.NewBoardHandler(
			board.New(boards),
			listboards.New(boards, projects),
			createboardcolumn.New(boards, statuses, transactor),
			updateboardcolumn.New(boards, statuses, transactor),
			deleteboardcolumn.New(boards, transactor),
			listboardcolumntasks.New(boards, tasks),
			moveboardtask.New(tasks, tasks, boards, projects, workflows, transactor),
		),
	}

	return serveTracker(ctx, handler, tasks, attachments)
}

func serve(ctx context.Context, handler http.Handler) error {
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = ":8080"
	}

	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen http: %w", err)
	}
	defer func() { _ = server.Close() }()

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()

	slog.InfoContext(ctx, "http server started", "address", listener.Addr().String())

	select {
	case <-ctx.Done():
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve http: %w", err)
		}

		return nil
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}

	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve http: %w", err)
	}

	return nil
}

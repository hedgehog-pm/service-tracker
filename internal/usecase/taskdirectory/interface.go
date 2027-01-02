package taskdirectory

import "context"

type taskReader interface {
	ListTaskDirectory(ctx context.Context, projectIDs []int, userID int, query Query) ([]Item, error)
}

package librarypath

import "context"

type LibraryPathRepository interface {
	Create(ctx context.Context, path string) error
	Delete(ctx context.Context, id int32) error
	List(ctx context.Context) ([]*LibraryPath, error)
	ListEnabled(ctx context.Context) ([]*LibraryPath, error)
}

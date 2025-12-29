package core

import "context"

type Searcher interface {
	Search(ctx context.Context, phrase string, limit int) ([]Comic, error)
	SearchIndex(ctx context.Context, phrase string, limit int) ([]Comic, error)
}

type DB interface {
	Search(ctx context.Context, words []string, limit int) ([]Comic, error)
	GetAllWords(ctx context.Context) (map[string]map[int]int, error)
	GetComics(ctx context.Context, ids []int) (map[int]string, error)
}

type Words interface {
	Norm(ctx context.Context, phrase string) ([]string, error)
}

type IndexBuilder interface {
	BuildIndex(ctx context.Context) error
}

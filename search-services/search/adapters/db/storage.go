package db

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"yadro.com/course/search/core"
)

type Storage struct {
	log  *slog.Logger
	pool *pgxpool.Pool
}

func New(log *slog.Logger, address string) (*Storage, error) {
	if address == "" {
		return nil, fmt.Errorf("db address must be set")
	}

	pool, err := pgxpool.New(context.Background(), address)
	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}

	return &Storage{
		log:  log,
		pool: pool,
	}, nil
}

func (s *Storage) Close() {
	s.pool.Close()
}

func (s *Storage) Search(ctx context.Context, words []string, limit int) ([]core.Comic, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id, c.url, COUNT(*) as score
		FROM words w
		JOIN comics c ON c.id = w.comic_id
		WHERE w.word = ANY($1)
		GROUP BY c.id, c.url
		ORDER BY score DESC, c.id ASC
		LIMIT $2
	`, words, limit)
	if err != nil {
		return nil, fmt.Errorf("query comics: %w", err)
	}
	defer rows.Close()

	var comics []core.Comic
	for rows.Next() {
		var comic core.Comic
		var score int
		if err := rows.Scan(&comic.ID, &comic.URL, &score); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}

		comics = append(comics, comic)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return comics, nil
}

func (s *Storage) GetAllWords(ctx context.Context) (map[string]map[int]int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT w.word, w.comic_id
		FROM words w
		JOIN comics c ON c.id = w.comic_id
		ORDER BY w.word, w.comic_id
	`)
	if err != nil {
		return nil, fmt.Errorf("query words: %w", err)
	}
	defer rows.Close()

	index := make(map[string]map[int]int)

	for rows.Next() {
		var word string
		var comicID int

		if err := rows.Scan(&word, &comicID); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}

		if index[word] == nil {
			index[word] = make(map[int]int)
		}

		index[word][comicID]++
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return index, nil
}

func (s *Storage) GetComics(ctx context.Context, ids []int) (map[int]string, error) {
	if len(ids) == 0 {
		return make(map[int]string), nil
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, url
		FROM comics
		WHERE id = ANY($1)
	`, ids)
	if err != nil {
		return nil, fmt.Errorf("query comics: %w", err)
	}
	defer rows.Close()

	urls := make(map[int]string)
	for rows.Next() {
		var id int
		var url string

		if err := rows.Scan(&id, &url); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}

		urls[id] = url
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return urls, nil
}


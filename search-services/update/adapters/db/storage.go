package db

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"yadro.com/course/update/adapters/db/tx"
	"yadro.com/course/update/core"
)

type DB struct {
	log        *slog.Logger
	pool       *pgxpool.Pool
	ctxManager tx.CtxManager
	txManager  tx.TxManager
}

func New(log *slog.Logger, address string) (*DB, error) {
	pool, err := pgxpool.New(context.Background(), address)
	if err != nil {
		log.Error("connection problem", "address", address, "error", err)
		return nil, fmt.Errorf("failed to create connection pool: %s", err.Error())
	}

	ctxManager := tx.NewCtxManager(pool)
	txManager := tx.NewTxManager(ctxManager, log)

	return &DB{
		log:        log,
		pool:       pool,
		ctxManager: ctxManager,
		txManager:  txManager,
	}, nil
}

func (db *DB) Add(ctx context.Context, comics core.Comics) error {
	return db.txManager.Do(ctx, func(txCtx context.Context) error {
		tx, err := db.ctxManager.FromContext(txCtx)
		if err != nil {
			return fmt.Errorf("get transaction from context: %s", err.Error())
		}

		_, err = tx.Raw().Exec(txCtx, `
			INSERT INTO comics (id, url, title, safe_title, transcript, alt) 
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO UPDATE 
			SET url = EXCLUDED.url,
			    title = EXCLUDED.title,
			    safe_title = EXCLUDED.safe_title,
			    transcript = EXCLUDED.transcript,
			    alt = EXCLUDED.alt
		`, comics.ID, comics.URL, comics.Title, comics.SafeTitle, comics.Transcript, comics.Alt)
		if err != nil {
			return fmt.Errorf("insert comic: %s", err.Error())
		}

		if len(comics.Words) > 0 {
			for _, word := range comics.Words {
				if word == "" {
					continue
				}

				_, err = tx.Raw().Exec(txCtx, `
					INSERT INTO words (word, comic_id) 
					VALUES ($1, $2)
					ON CONFLICT (word, comic_id) DO NOTHING
				`, word, comics.ID)
				if err != nil {
					return fmt.Errorf("insert word: %s", err.Error())
				}
			}
		}

		return nil
	})
}

func (db *DB) Stats(ctx context.Context) (core.DBStats, error) {
	var stats core.DBStats

	err := db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM words`).Scan(&stats.WordsTotal)
	if err != nil {
		return core.DBStats{}, fmt.Errorf("count total words: %s", err.Error())
	}

	err = db.pool.QueryRow(ctx, `SELECT COUNT(DISTINCT word) FROM words`).Scan(&stats.WordsUnique)
	if err != nil {
		return core.DBStats{}, fmt.Errorf("count unique words: %s", err.Error())
	}

	err = db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM comics`).Scan(&stats.ComicsFetched)
	if err != nil {
		return core.DBStats{}, fmt.Errorf("count comics: %s", err.Error())
	}

	return stats, nil
}

func (db *DB) IDs(ctx context.Context) ([]int, error) {
	rows, err := db.pool.Query(ctx, `SELECT id FROM comics ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("select comic ids: %s", err.Error())
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan comic id: %s", err.Error())
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %s", err.Error())
	}

	return ids, nil
}

func (db *DB) Drop(ctx context.Context) error {
	return db.txManager.Do(ctx, func(txCtx context.Context) error {
		tx, err := db.ctxManager.FromContext(txCtx)
		if err != nil {
			return fmt.Errorf("get transaction from context: %s", err.Error())
		}

		_, err = tx.Raw().Exec(txCtx, `DELETE FROM words`)
		if err != nil {
			return fmt.Errorf("delete words: %s", err.Error())
		}

		_, err = tx.Raw().Exec(txCtx, `DELETE FROM comics`)
		if err != nil {
			return fmt.Errorf("delete comics: %s", err.Error())
		}

		return nil
	})
}

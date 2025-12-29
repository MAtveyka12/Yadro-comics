package core

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
)

type Service struct {
	log         *slog.Logger
	db          DB
	xkcd        XKCD
	words       Words
	concurrency int
	updating    atomic.Bool
}

func NewService(
	log *slog.Logger, db DB, xkcd XKCD, words Words, concurrency int,
) (*Service, error) {
	if concurrency < 1 {
		return nil, fmt.Errorf("wrong concurrency specified: %d", concurrency)
	}

	return &Service{
		log:         log,
		db:          db,
		xkcd:        xkcd,
		words:       words,
		concurrency: concurrency,
	}, nil
}

func (s *Service) Update(ctx context.Context) error {
	if !s.updating.CompareAndSwap(false, true) {
		return ErrUpdateInProgress
	}

	defer s.updating.Store(false)

	return s.doUpdate(ctx)
}

func (s *Service) doUpdate(ctx context.Context) error {
	s.log.Info("starting update")

	lastID, err := s.xkcd.LastID(ctx)
	if err != nil {
		return fmt.Errorf("get last ID: %w", err)
	}

	existingIDs, err := s.db.IDs(ctx)
	if err != nil {
		return fmt.Errorf("get existing IDs: %w", err)
	}

	existingSet := make(map[int]bool, len(existingIDs))
	for _, id := range existingIDs {
		existingSet[id] = true
	}

	var idsToFetch []int
	for i := 1; i <= lastID; i++ {
		if !existingSet[i] {
			idsToFetch = append(idsToFetch, i)
		}
	}

	if len(idsToFetch) == 0 {
		s.log.Info("no new comics to fetch")
		return nil
	}

	s.log.Info("fetching comics", "total", len(idsToFetch), "last_id", lastID)

	type job struct {
		id int
	}

	jobs := make(chan job)
	results := make(chan error, s.concurrency)

	var wg sync.WaitGroup
	for i := 0; i < s.concurrency; i++ {
		wg.Go(func() {
			for j := range jobs {
				if err := s.processComic(ctx, j.id); err != nil {
					s.log.Warn("failed to process comic", "id", j.id, "error", err)
					results <- err
				} else {
					results <- nil
				}
			}
		})
	}

	go func() {
		defer close(jobs)
		for _, id := range idsToFetch {
			select {
			case <-ctx.Done():
				return
			case jobs <- job{id: id}:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var errs int
	for err := range results {
		if err != nil {
			errs++
		}
	}

	s.log.Info("update completed", "fetched", len(idsToFetch), "errors", errs)

	return nil
}

func (s *Service) processComic(ctx context.Context, id int) error {
	xkcdInfo, err := s.xkcd.Get(ctx, id)
	if err != nil {
		if id == 404 {
			placeholder := Comics{ID: 404, URL: "", Words: []string{}}
			if err := s.db.Add(ctx, placeholder); err != nil {
				return fmt.Errorf("add placeholder comic 404: %s", err.Error())
			}

			return nil
		}

		return fmt.Errorf("get comic %d: %w", id, err)
	}

	phrase := strings.Join([]string{
		xkcdInfo.Title,
		xkcdInfo.SafeTitle,
		xkcdInfo.Transcript,
		xkcdInfo.Alt,
	}, " ")

	words, err := s.words.Norm(ctx, phrase)
	if err != nil {
		s.log.Warn("failed to normalize words", "id", id, "error", err)
		words = []string{}
	}

	comics := Comics{
		ID:         xkcdInfo.ID,
		URL:        xkcdInfo.URL,
		Title:      xkcdInfo.Title,
		SafeTitle:  xkcdInfo.SafeTitle,
		Transcript: xkcdInfo.Transcript,
		Alt:        xkcdInfo.Alt,
		Words:      words,
	}

	if err := s.db.Add(ctx, comics); err != nil {
		return fmt.Errorf("add comic to DB: %s", err.Error())
	}

	return nil
}

func (s *Service) Stats(ctx context.Context) (ServiceStats, error) {
	dbStats, err := s.db.Stats(ctx)
	if err != nil {
		return ServiceStats{}, fmt.Errorf("get DB stats: %s", err.Error())
	}

	lastID, err := s.xkcd.LastID(ctx)
	if err != nil {
		return ServiceStats{}, fmt.Errorf("get last ID: %s", err.Error())
	}

	comicsTotal := dbStats.ComicsFetched
	if dbStats.ComicsFetched == 0 {
		comicsTotal = lastID
	}

	return ServiceStats{
		DBStats:     dbStats,
		ComicsTotal: comicsTotal,
	}, nil
}

func (s *Service) Status(ctx context.Context) ServiceStatus {
	if s.updating.Load() {
		return StatusRunning
	}

	return StatusIdle
}

func (s *Service) Drop(ctx context.Context) error {
	return s.db.Drop(ctx)
}

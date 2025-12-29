package core

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
)

type Service struct {
	log          *slog.Logger
	db           DB
	words        Words
	defaultLimit int
	maxLimit     int

	mu    sync.RWMutex
	index map[string]map[int]int
}

var _ Searcher = (*Service)(nil)
var _ IndexBuilder = (*Service)(nil)

func NewService(log *slog.Logger, db DB, words Words, defaultLimit, maxLimit int) (*Service, error) {
	switch {
	case log == nil:
		return nil, fmt.Errorf("logger must not be nil")
	case db == nil:
		return nil, fmt.Errorf("db adapter must not be nil")
	case words == nil:
		return nil, fmt.Errorf("words adapter must not be nil")
	case defaultLimit <= 0:
		return nil, fmt.Errorf("default limit must be positive")
	case maxLimit > 0 && defaultLimit > maxLimit:
		return nil, fmt.Errorf("default limit must not exceed max limit")
	}

	return &Service{
		log:          log,
		db:           db,
		words:        words,
		defaultLimit: defaultLimit,
		maxLimit:     maxLimit,
		index:        make(map[string]map[int]int),
	}, nil
}

func (s *Service) Search(ctx context.Context, phrase string, limit int) ([]Comic, error) {
	phrase = strings.TrimSpace(phrase)
	if phrase == "" {
		return nil, ErrEmptyPhrase
	}

	if limit <= 0 {
		limit = s.defaultLimit
	}

	if s.maxLimit > 0 && limit > s.maxLimit {
		return nil, ErrTooManyRequests
	}

	words, err := s.words.Norm(ctx, phrase)
	if err != nil {
		return nil, fmt.Errorf("normalize phrase: %w", err)
	}

	if len(words) == 0 {
		return nil, ErrNoSearchTerms
	}

	comics, err := s.db.Search(ctx, words, limit)
	if err != nil {
		return nil, fmt.Errorf("search comics: %w", err)
	}

	return comics, nil
}

func (s *Service) SearchIndex(ctx context.Context, phrase string, limit int) ([]Comic, error) {
	phrase = strings.TrimSpace(phrase)
	if phrase == "" {
		return nil, ErrEmptyPhrase
	}

	if limit <= 0 {
		limit = s.defaultLimit
	}

	if s.maxLimit > 0 && limit > s.maxLimit {
		return nil, ErrTooManyRequests
	}

	words, err := s.words.Norm(ctx, phrase)
	if err != nil {
		return nil, fmt.Errorf("normalize phrase: %w", err)
	}

	if len(words) == 0 {
		return nil, ErrNoSearchTerms
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	scores := make(map[int]int)
	for _, word := range words {
		if comics, exists := s.index[word]; exists {
			for comicID, count := range comics {
				scores[comicID] += count
			}
		}
	}

	if len(scores) == 0 {
		return []Comic{}, nil
	}

	comicIDs := make([]int, 0, len(scores))
	for comicID := range scores {
		comicIDs = append(comicIDs, comicID)
	}

	urls, err := s.db.GetComics(ctx, comicIDs)
	if err != nil {
		return nil, fmt.Errorf("get comics: %w", err)
	}

	type scoredComic struct {
		comic Comic
		score int
	}

	scoredComics := make([]scoredComic, 0, len(scores))
	for comicID, score := range scores {
		if url, exists := urls[comicID]; exists {
			scoredComics = append(scoredComics, scoredComic{
				comic: Comic{ID: comicID, URL: url},
				score: score,
			})
		}
	}

	sort.Slice(scoredComics, func(i, j int) bool {
		if scoredComics[i].score != scoredComics[j].score {
			return scoredComics[i].score > scoredComics[j].score
		}

		return scoredComics[i].comic.ID < scoredComics[j].comic.ID
	})

	result := make([]Comic, 0, limit)
	for i := 0; i < len(scoredComics) && i < limit; i++ {
		result = append(result, scoredComics[i].comic)
	}

	return result, nil
}

func (s *Service) BuildIndex(ctx context.Context) error {
	s.log.Info("building index")

	index, err := s.db.GetAllWords(ctx)
	if err != nil {
		return fmt.Errorf("get all words from DB: %w", err)
	}

	s.mu.Lock()
	s.index = index
	s.mu.Unlock()

	s.log.Info("index built", slog.Int("words", len(index)))

	return nil
}

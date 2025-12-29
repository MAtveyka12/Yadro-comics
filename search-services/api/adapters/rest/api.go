package rest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"yadro.com/course/api/core"
)

type pingResponse struct {
	Replies map[string]string `json:"replies"`
}

type updateStatsResponse struct {
	WordsTotal    int `json:"words_total"`
	WordsUnique   int `json:"words_unique"`
	ComicsFetched int `json:"comics_fetched"`
	ComicsTotal   int `json:"comics_total"`
}

type updateStatusResponse struct {
	Status string `json:"status"`
}

type searchComic struct {
	ID  int    `json:"id"`
	URL string `json:"url"`
}

type searchResponse struct {
	Comics []searchComic `json:"comics"`
	Total  int           `json:"total"`
}

type loginRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func NewPingHandler(log *slog.Logger, pingers map[string]core.Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		replies := make(map[string]string, len(pingers))
		for name, p := range pingers {
			if err := p.Ping(r.Context()); err != nil {
				replies[name] = "unavailable"
				log.Warn("service ping failed", slog.String("service", name), slog.Any("err", err))
				continue
			}

			replies[name] = "ok"
		}

		if err := writeJSON(w, http.StatusOK, pingResponse{Replies: replies}); err != nil {
			log.Error("write ping response failed", slog.Any("err", err))
		}
	}
}

type Authenticator interface {
	Login(user, password string) (string, error)
}

func NewLoginHandler(log *slog.Logger, auth Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Error("failed to read login request body", slog.Any("err", err))
			writeError(w, http.StatusBadRequest)
			return
		}

		var req loginRequest
		if err := json.Unmarshal(body, &req); err != nil {
			log.Error("failed to unmarshal login request", slog.Any("err", err))
			writeError(w, http.StatusBadRequest)
			return
		}

		token, err := auth.Login(req.Name, req.Password)
		if err != nil {
			writeError(w, http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(token)); err != nil {
			log.Error("failed to write login response", slog.Any("err", err))
		}
	}
}

func NewUpdateHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		err := updater.Update(ctx)

		if errors.Is(r.Context().Err(), context.Canceled) {
			return
		}

		if err != nil {
			if errors.Is(err, core.ErrUpdateInProgress) {
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte{})
				return
			}
			log.Error("update failed", slog.Any("err", err))
			writeError(w, http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte{})
	}
}

func NewUpdateStatsHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stats, err := updater.Stats(r.Context())
		if err != nil {
			log.Error("failed to get stats", slog.Any("err", err))
			writeError(w, http.StatusInternalServerError)
			return
		}

		resp := updateStatsResponse{
			WordsTotal:    stats.WordsTotal,
			WordsUnique:   stats.WordsUnique,
			ComicsFetched: stats.ComicsFetched,
			ComicsTotal:   stats.ComicsTotal,
		}

		if err := writeJSON(w, http.StatusOK, resp); err != nil {
			log.Error("write stats response failed", slog.Any("err", err))
		}
	}
}

func NewUpdateStatusHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status, err := updater.Status(r.Context())
		if err != nil {
			log.Error("failed to get status", slog.Any("err", err))
			writeError(w, http.StatusInternalServerError)
			return
		}

		var statusStr string
		switch status {
		case core.StatusUpdateRunning:
			statusStr = "running"
		case core.StatusUpdateIdle:
			statusStr = "idle"
		default:
			statusStr = "unknown"
		}

		resp := updateStatusResponse{Status: statusStr}

		if err := writeJSON(w, http.StatusOK, resp); err != nil {
			log.Error("write status response failed", slog.Any("err", err))
		}
	}
}

func NewDropHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		err := updater.Drop(ctx)

		if errors.Is(r.Context().Err(), context.Canceled) {
			return
		}

		if err != nil {
			log.Error("failed to drop", slog.Any("err", err))
			writeError(w, http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte{})
	}
}

func NewSearchHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	const defaultLimit = 10

	return func(w http.ResponseWriter, r *http.Request) {
		phrase := strings.TrimSpace(r.URL.Query().Get("phrase"))
		if phrase == "" {
			writeError(w, http.StatusBadRequest)
			return
		}

		limit := defaultLimit
		if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
			value, err := strconv.Atoi(rawLimit)
			if err != nil || value <= 0 {
				writeError(w, http.StatusBadRequest)
				return
			}
			limit = value
		}

		comics, err := searcher.Search(r.Context(), phrase, limit)
		if err != nil {
			if errors.Is(err, core.ErrInvalidSearchQuery) {
				writeError(w, http.StatusBadRequest)
				return
			}

			log.Error("search request failed", slog.Any("err", err))
			writeError(w, http.StatusBadGateway)
			return
		}

		resp := searchResponse{
			Comics: make([]searchComic, 0, len(comics)),
			Total:  len(comics),
		}

		for _, comic := range comics {
			resp.Comics = append(resp.Comics, searchComic{
				ID:  comic.ID,
				URL: comic.URL,
			})
		}

		if err := writeJSON(w, http.StatusOK, resp); err != nil {
			log.Error("write search response failed", slog.Any("err", err))
		}
	}
}

func NewIndexSearchHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	const defaultLimit = 10

	return func(w http.ResponseWriter, r *http.Request) {
		phrase := strings.TrimSpace(r.URL.Query().Get("phrase"))
		if phrase == "" {
			writeError(w, http.StatusBadRequest)
			return
		}

		limit := defaultLimit
		if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
			value, err := strconv.Atoi(rawLimit)
			if err != nil || value <= 0 {
				writeError(w, http.StatusBadRequest)
				return
			}
			limit = value
		}

		comics, err := searcher.SearchIndex(r.Context(), phrase, limit)
		if err != nil {
			if errors.Is(err, core.ErrInvalidSearchQuery) {
				writeError(w, http.StatusBadRequest)
				return
			}

			log.Error("index search request failed", slog.Any("err", err))
			writeError(w, http.StatusBadGateway)
			return
		}

		resp := searchResponse{
			Comics: make([]searchComic, 0, len(comics)),
			Total:  len(comics),
		}

		for _, comic := range comics {
			resp.Comics = append(resp.Comics, searchComic{
				ID:  comic.ID,
				URL: comic.URL,
			})
		}

		if err := writeJSON(w, http.StatusOK, resp); err != nil {
			log.Error("write index search response failed", slog.Any("err", err))
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	return enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}

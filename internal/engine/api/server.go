// Package api provides the read-only versioned HTTP API.
package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/Ploos-AS/Ploos-Awareness/internal/engine"
	"github.com/Ploos-AS/Ploos-Awareness/internal/engine/storage"
)

type Server struct {
	Store                                        *storage.Store
	InstanceID, InstanceName, Language, Timezone string
	MaxPageSize                                  int
	MaxRequestBytes                              int64
	Started                                      time.Time
	mux                                          *http.ServeMux
}
type envelope struct {
	Data       any         `json:"data"`
	Pagination *pagination `json:"pagination,omitempty"`
	Error      *apiError   `json:"error,omitempty"`
}
type pagination struct {
	Limit      int  `json:"limit"`
	Offset     int  `json:"offset"`
	Total      int  `json:"total"`
	NextOffset *int `json:"next_offset"`
}
type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type itemResponse struct {
	Item      engine.Item      `json:"item"`
	Freshness engine.Freshness `json:"freshness"`
}

func New(store *storage.Store, id, name, lang, tz string, maxPage int, maxBytes int64) *Server {
	s := &Server{Store: store, InstanceID: id, InstanceName: name, Language: lang, Timezone: tz, MaxPageSize: maxPage, MaxRequestBytes: maxBytes, Started: time.Now().UTC(), mux: http.NewServeMux()}
	s.routes()
	return s
}
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeError(w, 405, "method_not_allowed", "only read methods are supported")
			return
		}
		if r.ContentLength > s.MaxRequestBytes {
			writeError(w, 413, "request_too_large", "request body exceeds configured limit")
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, s.MaxRequestBytes+1))
		if err != nil || int64(len(body)) > s.MaxRequestBytes {
			writeError(w, 413, "request_too_large", "request body exceeds configured limit")
			return
		}
		if len(body) > 0 {
			writeError(w, 400, "unexpected_request_body", "read-only endpoints do not accept request bodies")
			return
		}
		r.Body = http.NoBody
		s.mux.ServeHTTP(w, r)
	})
}
func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	s.mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Store.Ping(r.Context()); err != nil {
			writeError(w, 503, "not_ready", "storage unavailable")
			return
		}
		writeJSON(w, 200, map[string]string{"status": "ready"})
	})
	s.mux.HandleFunc("GET /api/v1/status", s.status)
	s.mux.HandleFunc("GET /api/v1/sources", s.sources)
	s.mux.HandleFunc("GET /api/v1/sources/{id...}", s.source)
	s.mux.HandleFunc("GET /api/v1/items", s.items)
	s.mux.HandleFunc("GET /api/v1/items/{id}", s.item)
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { writeError(w, 404, "not_found", "endpoint not found") })
}
func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	if !method(w, r) {
		return
	}
	src, err := s.Store.Sources(r.Context())
	if err != nil {
		writeError(w, 500, "storage_error", "could not read source status")
		return
	}
	writeJSON(w, 200, map[string]any{"instance": map[string]string{"id": s.InstanceID, "name": s.InstanceName}, "language": s.Language, "timezone": s.Timezone, "started_at": s.Started, "source_count": len(src), "api_version": "v1"})
}
func (s *Server) sources(w http.ResponseWriter, r *http.Request) {
	if !method(w, r) {
		return
	}
	sources, err := s.Store.Sources(r.Context())
	if err != nil {
		writeError(w, 500, "storage_error", "could not read sources")
		return
	}
	writeJSON(w, 200, envelope{Data: sources})
}
func (s *Server) source(w http.ResponseWriter, r *http.Request) {
	if !method(w, r) {
		return
	}
	src, err := s.Store.Source(r.Context(), r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "not_found", "source not found")
		return
	}
	if err != nil {
		writeError(w, 500, "storage_error", "could not read source")
		return
	}
	writeJSON(w, 200, envelope{Data: src})
}
func (s *Server) items(w http.ResponseWriter, r *http.Request) {
	if !method(w, r) {
		return
	}
	q := r.URL.Query()
	limit, err := queryInt(q.Get("limit"), min(50, s.MaxPageSize))
	if err != nil || limit < 1 || limit > s.MaxPageSize {
		writeError(w, 400, "invalid_pagination", "limit is outside allowed bounds")
		return
	}
	offset, err := queryInt(q.Get("offset"), 0)
	if err != nil || offset < 0 || offset > 100000 {
		writeError(w, 400, "invalid_pagination", "offset is outside allowed bounds")
		return
	}
	f := storage.Filter{Source: q.Get("source"), Category: q.Get("category"), Language: q.Get("language"), Geographic: q.Get("geographic_relevance"), Severity: q.Get("severity"), Limit: limit, Offset: offset}
	items, total, err := s.Store.Items(r.Context(), f)
	if err != nil {
		writeError(w, 500, "storage_error", "could not read information items")
		return
	}
	var next *int
	if offset+len(items) < total {
		v := offset + len(items)
		next = &v
	}
	views := make([]itemResponse, 0, len(items))
	now := time.Now().UTC()
	for _, item := range items {
		view, err := s.itemView(r.Context(), item, now)
		if err != nil {
			writeError(w, 500, "storage_error", "could not determine item freshness")
			return
		}
		views = append(views, view)
	}
	writeJSON(w, 200, envelope{Data: views, Pagination: &pagination{Limit: limit, Offset: offset, Total: total, NextOffset: next}})
}
func (s *Server) item(w http.ResponseWriter, r *http.Request) {
	if !method(w, r) {
		return
	}
	item, err := s.Store.Item(r.Context(), r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "not_found", "item not found")
		return
	}
	if err != nil {
		writeError(w, 500, "storage_error", "could not read item")
		return
	}
	view, sourceErr := s.itemView(r.Context(), item, time.Now().UTC())
	if sourceErr != nil {
		writeError(w, 500, "storage_error", "could not determine item freshness")
		return
	}
	writeJSON(w, 200, envelope{Data: view})
}
func (s *Server) itemView(ctx context.Context, item engine.Item, now time.Time) (itemResponse, error) {
	source, err := s.Store.Source(ctx, item.SourceID)
	if err != nil {
		return itemResponse{}, err
	}
	threshold := time.Duration(source.StaleAfterMinutes) * time.Minute
	return itemResponse{Item: item, Freshness: engine.ItemFreshnessWithThreshold(item, now, threshold)}, nil
}
func method(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, 405, "method_not_allowed", "only read methods are supported")
		return false
	}
	return true
}
func queryInt(s string, def int) (int, error) {
	if s == "" {
		return def, nil
	}
	return strconv.Atoi(s)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, envelope{Error: &apiError{Code: code, Message: message}})
}

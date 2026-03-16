package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/ideas/db"
	"github.com/ideas/model"
)

type Handler struct{ store *db.Store }

func NewHandler(store *db.Store) *Handler { return &Handler{store: store} }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (h *Handler) UpsertIdea(w http.ResponseWriter, r *http.Request) {
	date := r.PathValue("date")
	if err := model.ValidateDate(date); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var body struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if body.Content == "" {
		writeError(w, http.StatusBadRequest, "content must not be empty")
		return
	}

	idea, err := h.store.UpsertIdea(date, body.Content)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, idea)
}

func (h *Handler) GetIdea(w http.ResponseWriter, r *http.Request) {
	date := r.PathValue("date")
	if err := model.ValidateDate(date); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	idea, err := h.store.GetIdea(date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if idea == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, idea)
}

func (h *Handler) ListIdeas(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 20
	}

	ideas, err := h.store.ListIdeas(offset, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	total, err := h.store.CountIdeas()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if ideas == nil {
		ideas = []model.Idea{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ideas":  ideas,
		"total":  total,
		"offset": offset,
		"limit":  limit,
	})
}

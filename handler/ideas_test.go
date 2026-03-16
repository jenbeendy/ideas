package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/ideas/db"
	"github.com/ideas/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestHandler(t *testing.T) *Handler {
	t.Helper()
	s, err := db.Open(filepath.Join(t.TempDir(), "test.sqlite"))
	require.NoError(t, err)
	require.NoError(t, s.Migrate())
	t.Cleanup(func() { s.Close() })
	return NewHandler(s)
}

func put(t *testing.T, h *Handler, date, content string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"content": content})
	r := httptest.NewRequest(http.MethodPut, "/api/ideas/"+date, bytes.NewReader(body))
	r.SetPathValue("date", date)
	w := httptest.NewRecorder()
	h.UpsertIdea(w, r)
	return w
}

func TestPutIdea_Valid(t *testing.T) {
	h := newTestHandler(t)
	w := put(t, h, "2026-03-16", "hello world")
	assert.Equal(t, http.StatusOK, w.Code)

	var idea model.Idea
	require.NoError(t, json.NewDecoder(w.Body).Decode(&idea))
	assert.Equal(t, "2026-03-16", idea.Date)
	assert.Equal(t, "hello world", idea.Content)
}

func TestPutIdea_BadDate(t *testing.T) {
	h := newTestHandler(t)
	w := put(t, h, "not-a-date", "hello")
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPutIdea_EmptyContent(t *testing.T) {
	h := newTestHandler(t)
	w := put(t, h, "2026-03-16", "")
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetIdea_NotFound(t *testing.T) {
	h := newTestHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/ideas/2026-01-01", nil)
	r.SetPathValue("date", "2026-01-01")
	w := httptest.NewRecorder()
	h.GetIdea(w, r)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestListIdeas_Pagination(t *testing.T) {
	h := newTestHandler(t)
	for i := 1; i <= 25; i++ {
		_, err := h.store.UpsertIdea(fmt.Sprintf("2026-01-%02d", i), "idea")
		require.NoError(t, err)
	}

	r := httptest.NewRequest(http.MethodGet, "/api/ideas?offset=0&limit=10", nil)
	w := httptest.NewRecorder()
	h.ListIdeas(w, r)
	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, float64(25), resp["total"])
	assert.Len(t, resp["ideas"], 10)
}

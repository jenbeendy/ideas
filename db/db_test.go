package db

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.sqlite"))
	require.NoError(t, err)
	require.NoError(t, s.Migrate())
	t.Cleanup(func() { s.Close() })
	return s
}

func TestMigrate_Idempotent(t *testing.T) {
	s := openTestStore(t)
	assert.NoError(t, s.Migrate())
	assert.NoError(t, s.Migrate())
}

func TestUpsertIdea_Insert(t *testing.T) {
	s := openTestStore(t)
	idea, err := s.UpsertIdea("2026-03-16", "test idea")
	require.NoError(t, err)
	assert.Equal(t, "2026-03-16", idea.Date)
	assert.Equal(t, "test idea", idea.Content)
	assert.NotZero(t, idea.ID)
}

func TestUpsertIdea_Replace(t *testing.T) {
	s := openTestStore(t)
	_, err := s.UpsertIdea("2026-03-16", "first")
	require.NoError(t, err)

	idea, err := s.UpsertIdea("2026-03-16", "second")
	require.NoError(t, err)
	assert.Equal(t, "second", idea.Content)

	count, err := s.CountIdeas()
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestUpsertIdea_EmptyContent(t *testing.T) {
	s := openTestStore(t)
	_, err := s.UpsertIdea("2026-03-16", "")
	assert.Error(t, err)
}

func TestListIdeas_Pagination(t *testing.T) {
	s := openTestStore(t)
	for i := 1; i <= 25; i++ {
		_, err := s.UpsertIdea(fmt.Sprintf("2026-%02d-%02d", (i/30)+1, (i%28)+1), "idea")
		require.NoError(t, err)
	}

	page1, err := s.ListIdeas(0, 10)
	require.NoError(t, err)
	assert.Len(t, page1, 10)

	page2, err := s.ListIdeas(10, 10)
	require.NoError(t, err)
	assert.Len(t, page2, 10)

	page3, err := s.ListIdeas(20, 10)
	require.NoError(t, err)
	assert.Len(t, page3, 5)

	// verify DESC order
	assert.True(t, page1[0].Date > page1[1].Date)
}

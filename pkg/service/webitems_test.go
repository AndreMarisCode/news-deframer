package service

import (
	"context"
	"testing"
	"time"

	web "github.com/AndreMarisCode/news-deframer/gen/web"
	"github.com/AndreMarisCode/news-deframer/pkg/database"
	"github.com/AndreMarisCode/news-deframer/pkg/facade"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type streamFacade struct {
	facade.Facade
	got     database.ItemStreamQuery
	items   []database.StreamItem
	hasMore bool
}

func (f *streamFacade) GetItemStream(ctx context.Context, q database.ItemStreamQuery) ([]database.StreamItem, bool, error) {
	f.got = q
	return f.items, f.hasMore, nil
}

func strPtr(s string) *string { return &s }

func TestItemCursorRoundTrip(t *testing.T) {
	// Postgres keeps microseconds; the cursor must not lose them.
	ts := time.Date(2026, 12, 6, 8, 0, 0, 123456000, time.UTC)
	id := uuid.New()

	gotTime, gotID, err := decodeItemCursor(encodeItemCursor(ts, id))
	assert.NoError(t, err)
	assert.True(t, ts.Equal(gotTime))
	assert.Equal(t, id, gotID)

	_, _, err = decodeItemCursor("not a cursor")
	assert.Error(t, err)
}

func TestItems(t *testing.T) {
	ctx := context.Background()
	ts := time.Date(2026, 12, 6, 8, 0, 0, 123456000, time.UTC)
	id := uuid.New()
	item := database.StreamItem{
		AnalyzedItem: database.AnalyzedItem{
			Hash:        "abc",
			URL:         "https://example.org/a",
			ThinkRating: 0.4,
			PubDate:     ts.Add(-time.Hour),
			ThinkResult: &database.ThinkResult{TitleOriginal: "Original", TitleCorrected: "Neutral", Category: "politics"},
			MediaContent: &database.MediaContent{
				URL:    "https://example.org/a.jpg",
				Credit: "Foto: Beispiel",
			},
		},
		ID:        id,
		UpdatedAt: ts,
		Domain:    "example.org",
		Language:  "de",
		Country:   "AT",
	}

	t.Run("page with items", func(t *testing.T) {
		f := &streamFacade{items: []database.StreamItem{item}, hasMore: true}
		w := &WebImpl{facade: f}

		res, err := w.Items(ctx, &web.ItemsPayload{Limit: 50, Since: strPtr("2026-12-06T07:00:00Z"), Lang: strPtr("de"), Country: strPtr("AT")})
		assert.NoError(t, err)
		assert.True(t, res.HasMore)
		assert.Len(t, res.Items, 1)

		assert.Equal(t, 50, f.got.Limit)
		assert.Equal(t, "de", f.got.Language)
		assert.Equal(t, "AT", f.got.Country)
		assert.NotNil(t, f.got.Since)
		assert.Nil(t, f.got.AfterID)

		got := res.Items[0]
		assert.Equal(t, id.String(), got.ID)
		assert.Equal(t, "example.org", got.Domain)
		assert.Equal(t, "de", *got.Language)
		assert.Equal(t, "AT", *got.Country)
		assert.Equal(t, "Original", *got.TitleOriginal)
		assert.Equal(t, "Neutral", *got.TitleCorrected)
		assert.Equal(t, "politics", *got.Category)
		assert.Equal(t, "https://example.org/a.jpg", got.Media.URL)
		assert.Equal(t, "Foto: Beispiel", *got.Media.Credit)

		// the cursor points at the last delivered item
		curTime, curID, err := decodeItemCursor(*res.NextCursor)
		assert.NoError(t, err)
		assert.True(t, ts.Equal(curTime))
		assert.Equal(t, id, curID)
	})

	t.Run("cursor wins over since and survives an empty page", func(t *testing.T) {
		f := &streamFacade{}
		w := &WebImpl{facade: f}
		cursor := encodeItemCursor(ts, id)

		res, err := w.Items(ctx, &web.ItemsPayload{Limit: 10, Cursor: &cursor, Since: strPtr("2020-01-01T00:00:00Z")})
		assert.NoError(t, err)
		assert.Empty(t, res.Items)
		assert.False(t, res.HasMore)
		assert.Nil(t, f.got.Since)
		assert.Equal(t, id, *f.got.AfterID)
		assert.True(t, ts.Equal(*f.got.AfterTime))
		assert.Equal(t, cursor, *res.NextCursor)
	})

	t.Run("invalid cursor is a bad request", func(t *testing.T) {
		w := &WebImpl{facade: &streamFacade{}}
		_, err := w.Items(ctx, &web.ItemsPayload{Limit: 10, Cursor: strPtr("%%%")})
		_, ok := err.(web.BadRequest)
		assert.True(t, ok, "got %T", err)
	})
}

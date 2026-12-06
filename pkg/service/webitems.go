package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	web "github.com/AndreMarisCode/news-deframer/gen/web"
	"github.com/AndreMarisCode/news-deframer/pkg/database"
	"github.com/google/uuid"
	"goa.design/clue/log"
)

// Items lists analyzed items of all enabled feeds in the order they were analyzed or last changed.
// A consumer polls with the returned next_cursor and receives only what is new or changed.
func (w *WebImpl) Items(ctx context.Context, p *web.ItemsPayload) (res *web.ItemsPage, err error) {
	log.Printf(ctx, "handleItems limit=%d", p.Limit)

	q := database.ItemStreamQuery{Limit: p.Limit}
	if p.Lang != nil {
		q.Language = strings.TrimSpace(*p.Lang)
	}
	if p.Country != nil {
		q.Country = strings.TrimSpace(*p.Country)
	}
	if p.Root != nil {
		q.RootDomain = strings.TrimSuffix(strings.TrimSpace(*p.Root), "/")
	}

	// Position to hand back when the page is empty.
	startTime, startID := time.Unix(0, 0).UTC(), uuid.Nil

	switch {
	case p.Cursor != nil && *p.Cursor != "":
		t, id, err := decodeItemCursor(*p.Cursor)
		if err != nil {
			return nil, web.BadRequest("invalid cursor")
		}
		q.AfterTime, q.AfterID = &t, &id
		startTime, startID = t, id
	case p.Since != nil && *p.Since != "":
		t, err := time.Parse(time.RFC3339, *p.Since)
		if err != nil {
			return nil, web.BadRequest("invalid since, expected RFC 3339")
		}
		q.Since = &t
		startTime = t
	}

	items, hasMore, err := w.facade.GetItemStream(ctx, q)
	if err != nil {
		log.Errorf(ctx, err, "GetItemStream failed")
		return nil, fmt.Errorf("failed to list items")
	}

	res = &web.ItemsPage{
		Items:   make([]*web.StreamItem, 0, len(items)),
		HasMore: hasMore,
	}
	for i := range items {
		res.Items = append(res.Items, convertStreamItem(&items[i]))
	}
	if n := len(items); n > 0 {
		startTime, startID = items[n-1].UpdatedAt, items[n-1].ID
	}
	cursor := encodeItemCursor(startTime, startID)
	res.NextCursor = &cursor
	return res, nil
}

// encodeItemCursor packs the position (updated_at, id) into an opaque URL-safe string.
func encodeItemCursor(t time.Time, id uuid.UUID) string {
	raw := t.UTC().Format(time.RFC3339Nano) + "|" + id.String()
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeItemCursor(cursor string) (time.Time, uuid.UUID, error) {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(cursor))
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	timePart, idPart, ok := strings.Cut(string(raw), "|")
	if !ok {
		return time.Time{}, uuid.Nil, fmt.Errorf("malformed cursor")
	}
	t, err := time.Parse(time.RFC3339Nano, timePart)
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	id, err := uuid.Parse(idPart)
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	return t, id, nil
}

func convertStreamItem(item *database.StreamItem) *web.StreamItem {
	if item == nil {
		return nil
	}
	a := convertAnalyzedItem(&item.AnalyzedItem)
	return &web.StreamItem{
		ID:                          item.ID.String(),
		Domain:                      item.Domain,
		Language:                    stringPtr(strings.TrimSpace(item.Language)),
		Country:                     stringPtr(strings.TrimSpace(item.Country)),
		UpdatedAt:                   item.UpdatedAt.UTC().Format(time.RFC3339Nano),
		Hash:                        a.Hash,
		Tags:                        a.Tags,
		URL:                         a.URL,
		LlmModel:                    a.LlmModel,
		TitleOriginal:               a.TitleOriginal,
		DescriptionOriginal:         a.DescriptionOriginal,
		TitleCorrected:              a.TitleCorrected,
		TitleCorrectionReason:       a.TitleCorrectionReason,
		DescriptionCorrected:        a.DescriptionCorrected,
		DescriptionCorrectionReason: a.DescriptionCorrectionReason,
		Framing:                     a.Framing,
		FramingReason:               a.FramingReason,
		Clickbait:                   a.Clickbait,
		ClickbaitReason:             a.ClickbaitReason,
		Persuasive:                  a.Persuasive,
		PersuasiveReason:            a.PersuasiveReason,
		HyperStimulus:               a.HyperStimulus,
		HyperStimulusReason:         a.HyperStimulusReason,
		Speculative:                 a.Speculative,
		SpeculativeReason:           a.SpeculativeReason,
		Overall:                     a.Overall,
		OverallReason:               a.OverallReason,
		Category:                    a.Category,
		Sentiments:                  a.Sentiments,
		SentimentsDeframed:          a.SentimentsDeframed,
		Media:                       a.Media,
		Rating:                      a.Rating,
		Authors:                     a.Authors,
		PubDate:                     a.PubDate,
	}
}

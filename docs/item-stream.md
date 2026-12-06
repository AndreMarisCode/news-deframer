# Item stream (`GET /api/items`)

Server-side consumers (first one: Rudulin Connect) fetch all analyzed items of
all enabled feeds from here and receive only what is new or changed on every
poll. The endpoint belongs to the web service only; the mobile service does not
expose it.

Authentication is the same as for every other `/api` route: HTTP Basic Auth
with `BASIC_AUTH_USER` / `BASIC_AUTH_PASSWORD`, or none while both are empty.

## Parameters

| Parameter | Meaning |
|---|---|
| `cursor` | `next_cursor` of the previous response. Continues right after the last delivered item. Wins over `since`. |
| `since` | RFC 3339 time. Only items analyzed or changed at or after it. Use it for the very first request. |
| `limit` | 1 to 500, default 100. |
| `lang` | Optional language filter, e.g. `de`. |
| `country` | Optional country filter, e.g. `at` (case does not matter). |
| `root` | Optional root domain filter, e.g. `orf.at`. |

Without `cursor` and `since` the stream starts at the oldest item in the
database.

## Response

```json
{
  "items": [
    {
      "id": "0b9c…",
      "hash": "…",
      "url": "https://…",
      "domain": "orf.at",
      "language": "de",
      "country": "at",
      "pubDate": "2026-12-06T07:41:00Z",
      "updated_at": "2026-12-06T07:44:12.482913Z",
      "title_original": "…",
      "description_original": "…",
      "title_corrected": "…",
      "description_corrected": "…",
      "category": "politics",
      "rating": 0.35,
      "overall": 0.35,
      "overall_reason": "…",
      "media": { "url": "https://…", "credit": "…" },
      "authors": ["…"],
      "sentiments": { "valence": 4.8 },
      "sentiments_deframed": { "valence": 5.0 }
    }
  ],
  "next_cursor": "MjAyNi0xMi0wNlQwNzo0NDoxMi40ODI5MTNafDBiOWM…",
  "has_more": false
}
```

An item carries every field of `GET /api/item` (scores with their reasons,
`llm_model`, `tags`, …) plus `id`, `domain`, `language`, `country` and
`updated_at`. Fields without a value are omitted.

## How to poll

1. First request: `?since=<start>&limit=500`.
2. Store `next_cursor`. While `has_more` is `true`, request again at once with
   `?cursor=<next_cursor>`.
3. Later polls: `?cursor=<stored next_cursor>`. An empty page returns the same
   cursor again.

Store items by `id` and overwrite on repeat: an item comes again when it is
re-analyzed. The same article can exist once per feed (syndication), so two
ids may share a `url`.

## Behaviour worth knowing

- Order is `(updated_at, id)` ascending. `updated_at` moves when an item is
  analyzed or changed, not when it was published. An article published
  yesterday and analyzed now appears now.
- The stream stays 5 seconds behind the clock (`facade.ItemStreamLag`), so an
  item whose transaction commits late is not skipped.
- Only items with a successful analysis of enabled, not deleted feeds appear.
- Removed items are not reported. There is no `deleted` flag.

## Index

The query walks `items.updated_at`. The model declares the index
`idx_items_updated_at`; `AutoMigrate` creates it on a fresh database or with a
forced migration. On a large live table create it without blocking writes:

```sql
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_items_updated_at ON items (updated_at);
```

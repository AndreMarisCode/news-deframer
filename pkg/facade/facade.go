package facade

import (
	"context"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/AndreMarisCode/news-deframer/pkg/config"
	"github.com/AndreMarisCode/news-deframer/pkg/database"
)

const MaxItemsForRootDomain = 30

// ItemStreamLag keeps the item stream slightly behind the clock, so that an item whose
// transaction commits a moment late is not skipped by a consumer that already moved on.
const ItemStreamLag = 5 * time.Second

type DomainEntry struct {
	Domain    string               `json:"domain"`
	Language  string               `json:"language"`
	Country   string               `json:"country"`
	Tags      database.StringArray `json:"tags,omitempty"`
	PortalUrl *string              `json:"portal_url,omitempty"`
}

type Facade interface {
	GetItemsForRootDomain(ctx context.Context, rootDomain string, maxScore float64) ([]database.AnalyzedItem, error)
	GetFirstItemForUrl(ctx context.Context, u *url.URL) (*database.AnalyzedItem, error)
	GetRootDomains(ctx context.Context) ([]DomainEntry, error)
	GetTopTrendByDomain(ctx context.Context, domain string, language string, date *time.Time, days int) ([]database.TrendMetric, error)
	GetContextByDomain(ctx context.Context, term string, domain string, language string, date *time.Time, days int) ([]database.TrendContext, error)
	GetLifecycleByDomain(ctx context.Context, term string, domain string, language string, date *time.Time, days int) ([]database.Lifecycle, error)
	GetDomainComparison(ctx context.Context, domainA string, domainB string, language string, date *time.Time, days int) ([]database.DomainComparison, error)
	GetArticlesByTrend(ctx context.Context, term string, domain string, date *time.Time, days int, offset int, limit int) ([]database.AnalyzedArticle, error)
	GetSentimentsByTrend(ctx context.Context, term string, domain string, date *time.Time, days int) (*database.SentimentItem, error)
	// GetItemStream returns up to q.Limit items and whether more are available right now.
	GetItemStream(ctx context.Context, q database.ItemStreamQuery) ([]database.StreamItem, bool, error)
}

type facade struct {
	ctx  context.Context
	cfg  *config.Config
	repo database.Repository
}

func New(ctx context.Context, cfg *config.Config, repo database.Repository) Facade {
	return &facade{
		ctx:  ctx,
		cfg:  cfg,
		repo: repo,
	}
}

func (f *facade) GetItemsForRootDomain(ctx context.Context, rootDomain string, maxScore float64) ([]database.AnalyzedItem, error) {
	dbItems, err := f.repo.FindAnalyzedItemsByRootDomain(rootDomain, MaxItemsForRootDomain)
	if err != nil {
		return nil, err
	}

	items := make([]database.AnalyzedItem, 0, len(dbItems))
	for _, dbItem := range dbItems {
		if maxScore > 0 && dbItem.ThinkRating > maxScore {
			continue
		}
		items = append(items, dbItem)
	}
	return items, nil
}

func (f *facade) GetFirstItemForUrl(ctx context.Context, u *url.URL) (*database.AnalyzedItem, error) {
	return f.repo.FindFirstAnalyzedItemByUrl(u)
}

func (f *facade) GetRootDomains(ctx context.Context) ([]DomainEntry, error) {
	feeds, err := f.repo.GetAllFeeds(false)
	if err != nil {
		return nil, err
	}

	entryMap := make(map[string]DomainEntry)
	for _, feed := range feeds {
		if !feed.Enabled {
			continue
		}
		if feed.RootDomain != nil && *feed.RootDomain != "" {
			lang := ""
			if feed.Language != nil {
				lang = *feed.Language
			}
			country := feed.Country
			key := *feed.RootDomain + "|" + lang + "|" + country

			var portalUrl *string
			if existing, ok := entryMap[key]; ok {
				portalUrl = existing.PortalUrl
			}
			if feed.PortalUrl != nil {
				portalUrl = feed.PortalUrl
			}

			tags := getSupportedDomainTags(feed.Tags)
			if existing, ok := entryMap[key]; ok {
				if len(existing.Tags) > 0 {
					tags = existing.Tags
				}
			}

			entryMap[key] = DomainEntry{Domain: *feed.RootDomain, Language: lang, Country: country, Tags: tags, PortalUrl: portalUrl}
		}
	}

	domains := make([]DomainEntry, 0, len(entryMap))
	for _, entry := range entryMap {
		domains = append(domains, entry)
	}
	sort.Slice(domains, func(i, j int) bool {
		d1 := strings.ToLower(domains[i].Domain)
		d2 := strings.ToLower(domains[j].Domain)
		if d1 == d2 {
			return domains[i].Language < domains[j].Language
		}
		return d1 < d2
	})

	return domains, nil
}

func getSupportedDomainTags(tags database.StringArray) database.StringArray {
	for _, tag := range tags {
		for _, supportedTag := range database.SupportedUserTags {
			if tag == supportedTag {
				return database.SupportedUserTags
			}
		}
	}
	return nil
}

func (f *facade) GetTopTrendByDomain(ctx context.Context, domain string, language string, date *time.Time, days int) ([]database.TrendMetric, error) {
	return f.repo.GetTopTrendByDomain(domain, language, date, days)
}

func (f *facade) GetContextByDomain(ctx context.Context, term string, domain string, language string, date *time.Time, days int) ([]database.TrendContext, error) {
	return f.repo.GetContextByDomain(term, domain, language, date, days)
}

func (f *facade) GetLifecycleByDomain(ctx context.Context, term string, domain string, language string, date *time.Time, days int) ([]database.Lifecycle, error) {
	return f.repo.GetLifecycleByDomain(term, domain, language, date, days)
}

func (f *facade) GetDomainComparison(ctx context.Context, domainA string, domainB string, language string, date *time.Time, days int) ([]database.DomainComparison, error) {
	return f.repo.GetDomainComparison(domainA, domainB, language, date, days, database.DomainComparisonUtilityThreshold, database.DomainComparisonOutlierRatioThreshold, database.DomainComparisonLimit)
}

func (f *facade) GetArticlesByTrend(ctx context.Context, term string, domain string, date *time.Time, days int, offset int, limit int) ([]database.AnalyzedArticle, error) {
	return f.repo.GetArticlesByTrend(term, domain, date, days, offset, limit)
}

func (f *facade) GetSentimentsByTrend(ctx context.Context, term string, domain string, date *time.Time, days int) (*database.SentimentItem, error) {
	return f.repo.GetSentimentsByTrend(term, domain, date, days)
}

func (f *facade) GetItemStream(ctx context.Context, q database.ItemStreamQuery) ([]database.StreamItem, bool, error) {
	if q.Limit <= 0 {
		return []database.StreamItem{}, false, nil
	}
	if q.Until.IsZero() {
		q.Until = time.Now().Add(-ItemStreamLag)
	}

	limit := q.Limit
	q.Limit = limit + 1 // one extra row tells whether another page exists
	items, err := f.repo.FindAnalyzedItemsStream(q)
	if err != nil {
		return nil, false, err
	}
	if len(items) > limit {
		return items[:limit], true, nil
	}
	return items, false, nil
}

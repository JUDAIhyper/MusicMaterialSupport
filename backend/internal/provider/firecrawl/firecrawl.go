package firecrawl

import (
	"context"
	"fmt"
	"log"
	"sync"

	"music-support/internal/model"
)

// Provider implements the provider.Provider interface using Firecrawl
type Provider struct {
	client *Client
}

// NewProvider creates a new Firecrawl provider
func NewProvider(apiKey string) *Provider {
	return &Provider{
		client: NewClient(apiKey),
	}
}

// Name returns the provider name
func (p *Provider) Name() string {
	return "firecrawl"
}

// Search performs a music search using Firecrawl
func (p *Provider) Search(ctx context.Context, req model.SearchRequest) (*model.ProviderResult, error) {
	log.Printf("Firecrawl search: type=%s query=%s", req.Type, req.Query)

	switch req.Type {
	case model.SearchTypeArtist:
		return p.searchArtist(ctx, req.Query)
	case model.SearchTypeAlbum:
		return p.searchAlbum(ctx, req.Query)
	case model.SearchTypeTrack:
		return p.searchTrack(ctx, req.Query)
	default:
		return nil, fmt.Errorf("unsupported search type: %s", req.Type)
	}
}

// searchQuery defines a single search query with its target section
type searchQuery struct {
	query   string
	section string // "biography", "creative", "theory", "reviews"
}

// searchArtist searches for artist information across all four sections
func (p *Provider) searchArtist(ctx context.Context, query string) (*model.ProviderResult, error) {
	queries := []searchQuery{
		{query: fmt.Sprintf("%s musician biography life career", query), section: "biography"},
		{query: fmt.Sprintf("%s music creative background songwriting inspiration", query), section: "creative"},
		{query: fmt.Sprintf("%s music theory analysis harmony melody style genre", query), section: "theory"},
		{query: fmt.Sprintf("%s album review critical reception pitchfork", query), section: "reviews"},
	}
	return p.executeQueries(ctx, queries)
}

// searchAlbum searches for album information
func (p *Provider) searchAlbum(ctx context.Context, query string) (*model.ProviderResult, error) {
	queries := []searchQuery{
		{query: fmt.Sprintf("%s album artist background history", query), section: "biography"},
		{query: fmt.Sprintf("%s album recording process production creative inspiration", query), section: "creative"},
		{query: fmt.Sprintf("%s album music theory composition arrangement", query), section: "theory"},
		{query: fmt.Sprintf("%s album review rating critical reception", query), section: "reviews"},
	}
	return p.executeQueries(ctx, queries)
}

// searchTrack searches for track/single information
func (p *Provider) searchTrack(ctx context.Context, query string) (*model.ProviderResult, error) {
	queries := []searchQuery{
		{query: fmt.Sprintf("%s song artist background", query), section: "biography"},
		{query: fmt.Sprintf("%s songwriting story creation inspiration meaning", query), section: "creative"},
		{query: fmt.Sprintf("%s music theory analysis key tempo chord progression", query), section: "theory"},
		{query: fmt.Sprintf("%s song review critique reception", query), section: "reviews"},
	}
	return p.executeQueries(ctx, queries)
}

// executeQueries runs multiple search queries concurrently and assembles results
func (p *Provider) executeQueries(ctx context.Context, queries []searchQuery) (*model.ProviderResult, error) {
	result := &model.ProviderResult{
		ProviderName: p.Name(),
		Sources:      []model.Source{},
	}

	// Pre-allocate section items map
	sectionItems := map[string][]model.ContentItem{
		"biography": {},
		"creative":  {},
		"theory":    {},
		"reviews":   {},
	}

	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)

	for _, sq := range queries {
		wg.Add(1)
		go func(q searchQuery) {
			defer wg.Done()
			items, sources, err := p.executeSearch(ctx, q.query)
			if err != nil {
				log.Printf("Firecrawl search error for [%s]: %v", q.section, err)
				return
			}

			mu.Lock()
			defer mu.Unlock()

			sectionItems[q.section] = append(sectionItems[q.section], items...)
			result.Sources = append(result.Sources, sources...)
		}(sq)
	}

	wg.Wait()

	// Build sections from collected items
	if items := sectionItems["biography"]; len(items) > 0 {
		result.Biography = &model.Section{Title: "📖 生平事迹", Items: items}
	}
	if items := sectionItems["creative"]; len(items) > 0 {
		result.CreativeBackground = &model.Section{Title: "🎨 创作背景", Items: items}
	}
	if items := sectionItems["theory"]; len(items) > 0 {
		result.MusicTheory = &model.Section{Title: "🎼 乐理分析", Items: items}
	}
	if items := sectionItems["reviews"]; len(items) > 0 {
		result.Reviews = &model.Section{Title: "⭐ 乐评资料", Items: items}
	}

	return result, nil
}

// executeSearch performs a Firecrawl search and returns per-source content items + sources
func (p *Provider) executeSearch(ctx context.Context, query string) ([]model.ContentItem, []model.Source, error) {
	results, err := p.client.Search(ctx, query, 3)
	if err != nil {
		return nil, nil, err
	}

	var (
		items   []model.ContentItem
		sources []model.Source
	)

	for _, r := range results {
		sources = append(sources, model.Source{
			Title: r.Title,
			URL:   r.URL,
		})
		if r.Markdown != "" {
			items = append(items, model.ContentItem{
				SourceTitle: r.Title,
				SourceURL:   r.URL,
				Content:     r.Markdown, // Raw content — processor will clean it
			})
		}
	}

	return items, sources, nil
}

package websearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"music-support/internal/model"
)

const (
	searchURL = "https://api.firecrawl.dev/v2/search"
)

// Provider implements a lightweight web search provider using Firecrawl search-only mode
// It returns titles + descriptions without full-page scraping, consuming fewer credits.
type Provider struct {
	apiKey     string
	httpClient *http.Client
}

// NewProvider creates a new WebSearch provider
func NewProvider(apiKey string) *Provider {
	return &Provider{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the provider name
func (p *Provider) Name() string {
	return "websearch"
}

// searchReq is the Firecrawl search API request body (no scrapeOptions = search-only)
type searchReq struct {
	Query string `json:"query"`
	Limit int    `json:"limit"`
}

type searchResp struct {
	Success bool `json:"success"`
	Data    struct {
		Web []struct {
			Title       string `json:"title"`
			URL         string `json:"url"`
			Description string `json:"description"`
		} `json:"web"`
	} `json:"data"`
}

// Search performs a lightweight web search
func (p *Provider) Search(ctx context.Context, req model.SearchRequest) (*model.ProviderResult, error) {
	log.Printf("WebSearch: type=%s query=%s", req.Type, req.Query)

	result := &model.ProviderResult{
		ProviderName: p.Name(),
		Sources:      []model.Source{},
	}

	queries := p.buildQueries(req)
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
		go func(query, section string) {
			defer wg.Done()
			items, err := p.searchOnly(ctx, query)
			if err != nil {
				log.Printf("WebSearch error for [%s]: %v", section, err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			sectionItems[section] = append(sectionItems[section], items...)
		}(sq.query, sq.section)
	}

	wg.Wait()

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

type queryDef struct {
	query   string
	section string
}

func (p *Provider) buildQueries(req model.SearchRequest) []queryDef {
	q := req.Query
	switch req.Type {
	case model.SearchTypeArtist:
		return []queryDef{
			{fmt.Sprintf("%s musician biography", q), "biography"},
			{fmt.Sprintf("%s music creative background", q), "creative"},
			{fmt.Sprintf("%s music theory analysis", q), "theory"},
			{fmt.Sprintf("%s album review", q), "reviews"},
		}
	case model.SearchTypeAlbum:
		return []queryDef{
			{fmt.Sprintf("%s album artist background", q), "biography"},
			{fmt.Sprintf("%s album recording production", q), "creative"},
			{fmt.Sprintf("%s album music theory", q), "theory"},
			{fmt.Sprintf("%s album review rating", q), "reviews"},
		}
	case model.SearchTypeTrack:
		return []queryDef{
			{fmt.Sprintf("%s song artist", q), "biography"},
			{fmt.Sprintf("%s songwriting meaning", q), "creative"},
			{fmt.Sprintf("%s music theory chord", q), "theory"},
			{fmt.Sprintf("%s song review", q), "reviews"},
		}
	default:
		return nil
	}
}

// searchOnly calls Firecrawl search API without scrape options (lightweight)
func (p *Provider) searchOnly(ctx context.Context, query string) ([]model.ContentItem, error) {
	body := searchReq{
		Query: query,
		Limit: 5,
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", searchURL, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("websearch API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var sr searchResp
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, err
	}

	if !sr.Success {
		return nil, fmt.Errorf("websearch failed")
	}

	var items []model.ContentItem
	for _, r := range sr.Data.Web {
		if r.Description != "" {
			items = append(items, model.ContentItem{
				SourceTitle: r.Title,
				SourceURL:   r.URL,
				Content:     r.Description,
			})
		}
	}
	return items, nil
}

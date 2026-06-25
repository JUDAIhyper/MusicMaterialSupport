package firecrawl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	baseURL = "https://api.firecrawl.dev/v2"
)

// Client is a Firecrawl API client
type Client struct {
	apiKey     string
	httpClient *http.Client
}

// NewClient creates a new Firecrawl API client
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// SearchRequest represents a Firecrawl search request
type SearchRequest struct {
	Query   string        `json:"query"`
	Limit   int           `json:"limit,omitempty"`
	Scrape  *ScrapeOption `json:"scrapeOptions,omitempty"`
}

// ScrapeOption configures how search results are scraped
type ScrapeOption struct {
	Formats []string `json:"formats"`
}

// SearchResponse represents the Firecrawl search API response
type SearchResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Web []SearchResult `json:"web"`
	} `json:"data"`
}

// SearchResult represents a single search result
type SearchResult struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Markdown    string `json:"markdown,omitempty"`
}

// ScrapeResponse represents the Firecrawl scrape API response
type ScrapeResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Markdown string `json:"markdown"`
		Metadata struct {
			Title string `json:"title"`
		} `json:"metadata"`
	} `json:"data"`
}

// Search performs a web search using Firecrawl
func (c *Client) Search(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	body := SearchRequest{
		Query: query,
		Limit: limit,
		Scrape: &ScrapeOption{
			Formats: []string{"markdown"},
		},
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/search", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("firecrawl API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var searchResp SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if !searchResp.Success {
		return nil, fmt.Errorf("firecrawl search failed")
	}

	return searchResp.Data.Web, nil
}

// Scrape fetches content from a specific URL
func (c *Client) Scrape(ctx context.Context, url string) (string, error) {
	body := map[string]interface{}{
		"url":     url,
		"formats": []string{"markdown"},
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/scrape", bytes.NewReader(jsonBody))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("firecrawl API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var scrapeResp ScrapeResponse
	if err := json.NewDecoder(resp.Body).Decode(&scrapeResp); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	if !scrapeResp.Success {
		return "", fmt.Errorf("firecrawl scrape failed")
	}

	return scrapeResp.Data.Markdown, nil
}

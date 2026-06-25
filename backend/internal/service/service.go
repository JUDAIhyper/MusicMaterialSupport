package service

import (
	"context"
	"fmt"
	"log"
	"sync"

	"music-support/internal/cache"
	"music-support/internal/model"
	"music-support/internal/processor"
	"music-support/internal/provider"
)

// Service handles business logic for music research
type Service struct {
	registry *provider.Registry
	cache    *cache.Cache
}

// New creates a new Service
func New(registry *provider.Registry, c *cache.Cache) *Service {
	return &Service{
		registry: registry,
		cache:    c,
	}
}

// Search queries all registered providers and aggregates results
func (s *Service) Search(ctx context.Context, req model.SearchRequest) (*model.ResearchResult, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("%s:%s", req.Query, req.Type)
	if cached, ok := s.cache.Get(cacheKey); ok {
		log.Printf("Cache hit for: %s", cacheKey)
		return cached.(*model.ResearchResult), nil
	}

	providers := s.registry.GetAll()
	if len(providers) == 0 {
		return nil, fmt.Errorf("no data providers configured")
	}

	// Concurrent provider calls
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		results  []*model.ProviderResult
		provErrs []error
	)

	for _, p := range providers {
		wg.Add(1)
		go func(prov provider.Provider) {
			defer wg.Done()
			res, err := prov.Search(ctx, req)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				log.Printf("Provider %s error: %v", prov.Name(), err)
				provErrs = append(provErrs, err)
				return
			}
			if res != nil {
				results = append(results, res)
			}
		}(p)
	}

	wg.Wait()

	if len(results) == 0 {
		errMsg := "no results from any provider"
		if len(provErrs) > 0 {
			errMsg = fmt.Sprintf("%s (errors: %v)", errMsg, provErrs)
		}
		return nil, fmt.Errorf("%s", errMsg)
	}

	// Aggregate results
	aggregated := s.aggregate(req, results)

	// Clean content through processor pipeline
	aggregated = processor.CleanResult(aggregated)

	// Cache the result
	s.cache.Set(cacheKey, aggregated)

	return aggregated, nil
}

// mergeSections merges multiple sections from different providers into one,
// combining all ContentItems and deduplicating by source URL
func mergeSections(sections []*model.Section) *model.Section {
	if len(sections) == 0 {
		return nil
	}

	merged := &model.Section{
		Title: sections[0].Title,
		Items: []model.ContentItem{},
	}
	seen := make(map[string]bool)

	for _, sec := range sections {
		if sec == nil {
			continue
		}
		for _, item := range sec.Items {
			if seen[item.SourceURL] {
				continue
			}
			seen[item.SourceURL] = true
			merged.Items = append(merged.Items, item)
		}
	}

	if len(merged.Items) == 0 {
		return nil
	}
	return merged
}

func (s *Service) aggregate(req model.SearchRequest, results []*model.ProviderResult) *model.ResearchResult {
	result := &model.ResearchResult{
		Query: req.Query,
		Type:  req.Type,
		Title: req.Query,
	}

	var (
		bioSections   []*model.Section
		creativeSections []*model.Section
		theorySections   []*model.Section
		reviewSections   []*model.Section
		allSources       []model.Source
	)

	for _, r := range results {
		if r.Biography != nil {
			bioSections = append(bioSections, r.Biography)
		}
		if r.CreativeBackground != nil {
			creativeSections = append(creativeSections, r.CreativeBackground)
		}
		if r.MusicTheory != nil {
			theorySections = append(theorySections, r.MusicTheory)
		}
		if r.Reviews != nil {
			reviewSections = append(reviewSections, r.Reviews)
		}
		allSources = append(allSources, r.Sources...)
	}

	result.Biography = mergeSections(bioSections)
	result.CreativeBackground = mergeSections(creativeSections)
	result.MusicTheory = mergeSections(theorySections)
	result.Reviews = mergeSections(reviewSections)
	result.Sources = deduplicateSources(allSources)

	return result
}

func deduplicateSources(sources []model.Source) []model.Source {
	seen := make(map[string]bool)
	var result []model.Source
	for _, s := range sources {
		if !seen[s.URL] {
			seen[s.URL] = true
			result = append(result, s)
		}
	}
	return result
}

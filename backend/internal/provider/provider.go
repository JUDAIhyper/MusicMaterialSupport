package provider

import (
	"context"
	"sync"

	"music-support/internal/model"
)

// Provider defines the interface for data sources
type Provider interface {
	Name() string
	Search(ctx context.Context, req model.SearchRequest) (*model.ProviderResult, error)
}

// Registry manages multiple providers
type Registry struct {
	mu        sync.RWMutex
	providers []Provider
}

// NewRegistry creates a new empty provider registry
func NewRegistry() *Registry {
	return &Registry{
		providers: make([]Provider, 0),
	}
}

// Register adds a provider to the registry
func (r *Registry) Register(p Provider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers = append(r.providers, p)
}

// GetAll returns all registered providers
func (r *Registry) GetAll() []Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]Provider, len(r.providers))
	copy(result, r.providers)
	return result
}

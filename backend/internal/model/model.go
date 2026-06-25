package model

// SearchType represents the type of music entity to search for
type SearchType string

const (
	SearchTypeArtist SearchType = "artist"
	SearchTypeAlbum  SearchType = "album"
	SearchTypeTrack  SearchType = "track"
)

// SearchRequest represents an incoming search query
type SearchRequest struct {
	Query string     `form:"q" binding:"required"`
	Type  SearchType `form:"type" binding:"required"`
}

// Validate checks if the SearchType is valid
func (r *SearchRequest) Validate() bool {
	switch r.Type {
	case SearchTypeArtist, SearchTypeAlbum, SearchTypeTrack:
		return true
	default:
		return false
	}
}

// ContentItem represents a single content piece from one source
type ContentItem struct {
	SourceTitle string `json:"source_title"`
	SourceURL   string `json:"source_url"`
	Content     string `json:"content"`
	Snippet     string `json:"snippet"` // Short plain-text summary for search-result display
}

// Section represents a content section with multiple sources
type Section struct {
	Title string        `json:"title"`
	Items []ContentItem `json:"items"`
}

// HasContent returns true if the section has any content items
func (s *Section) HasContent() bool {
	return s != nil && len(s.Items) > 0
}

// MergedContent returns all items' content joined (for backward compat or quick view)
func (s *Section) MergedContent() string {
	if s == nil {
		return ""
	}
	result := ""
	for i, item := range s.Items {
		if i > 0 {
			result += "\n\n---\n\n"
		}
		if item.SourceTitle != "" {
			result += "### " + item.SourceTitle + "\n\n"
		}
		result += item.Content
	}
	return result
}

// Source represents a reference/citation
type Source struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// ResearchResult is the aggregated result returned to the client
type ResearchResult struct {
	Query              string   `json:"query"`
	Type               SearchType `json:"type"`
	Title              string   `json:"title"`
	Biography          *Section `json:"biography,omitempty"`
	CreativeBackground *Section `json:"creative_background,omitempty"`
	MusicTheory        *Section `json:"music_theory,omitempty"`
	Reviews            *Section `json:"reviews,omitempty"`
	Sources            []Source `json:"sources"`
}

// ProviderResult is the standardized result from a single Provider
type ProviderResult struct {
	ProviderName      string
	Biography         *Section
	CreativeBackground *Section
	MusicTheory       *Section
	Reviews           *Section
	Sources           []Source
}

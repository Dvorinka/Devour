package scraper

import (
	"context"
)

// OpenAPIScraper parses OpenAPI/Swagger specifications.
type OpenAPIScraper struct {
	config *Config
}

// NewOpenAPIScraper creates a new OpenAPI scraper.
func NewOpenAPIScraper(config *Config) *OpenAPIScraper {
	return &OpenAPIScraper{config: config}
}

// Scrape fetches and parses an OpenAPI specification.
func (s *OpenAPIScraper) Scrape(ctx context.Context, source *Source) ([]*Document, error) {
	// TODO: Implement OpenAPI parsing
	// 1. Fetch spec from URL
	// 2. Parse endpoints, schemas, descriptions
	// 3. Create documents per endpoint
	// 4. Include authentication, parameters
	return nil, nil
}

// DetectChanges checks if the spec has been updated.
func (s *OpenAPIScraper) DetectChanges(ctx context.Context, source *Source, lastHash string) (bool, string, error) {
	// TODO: Check spec content hash
	return false, "", nil
}

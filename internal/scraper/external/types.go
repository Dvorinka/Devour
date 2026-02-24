package scraper

import (
	"crypto/sha256"
	"encoding/hex"

	basescraper "github.com/yourorg/devour/internal/scraper"
)

type SourceType = basescraper.SourceType

type Source = basescraper.Source

type Document = basescraper.Document

type Config = basescraper.Config

func generateDocID(urlStr string) string {
	hash := sha256.Sum256([]byte(urlStr))
	return hex.EncodeToString(hash[:12])
}

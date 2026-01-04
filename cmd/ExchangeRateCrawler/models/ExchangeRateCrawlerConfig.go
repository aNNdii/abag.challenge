package models

import "abag.challenge/internal/models"

type ExchangeRateCrawlerConfig struct {
	ArchiveInterval int                   `json:"archive_interval_in_seconds"`
	Database        models.DatabaseConfig `json:"database"`
}

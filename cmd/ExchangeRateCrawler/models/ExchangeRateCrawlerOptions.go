package models

import (
	"abag.challenge/cmd/ExchangeRateCrawler/interfaces"
	"time"
)

type ExchangeRateCrawlerOptions struct {
	Id       string
	Crawler  interfaces.IExchangeRateCrawler
	Interval time.Duration
}

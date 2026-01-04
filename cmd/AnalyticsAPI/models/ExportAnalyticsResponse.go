package models

import "time"

type ExportAnalyticsResponse struct {
	From        time.Time                                       `json:"from"`
	To          time.Time                                       `json:"to"`
	MarketPairs map[string]*ExportAnalyticsResponseMarketGrowth `json:"marker_pair"`
}

type ExportAnalyticsResponseMarketGrowth struct {
	Volume float64 `json:"volume_growth"`
	High   float64 `json:"high_growth"`
	Low    float64 `json:"low_growth"`
}

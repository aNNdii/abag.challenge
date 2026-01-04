package models

type BittrexSummariesResponseResult struct {
	Market string  `json:"MarketName"`
	High   float64 `json:"High"`
	Low    float64 `json:"Low"`
	Volume float64 `json:"Volume"`
}

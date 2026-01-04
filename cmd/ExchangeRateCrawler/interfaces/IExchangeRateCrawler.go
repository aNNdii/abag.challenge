package interfaces

import (
	"abag.challenge/internal/models"
)

type IExchangeRateCrawler interface {
	GetExchangeRates() (*[]models.ExchangeRate, error)
}

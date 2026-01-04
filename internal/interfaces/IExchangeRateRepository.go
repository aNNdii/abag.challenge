package interfaces

import (
	"abag.challenge/internal/models"
	"time"
)

type IExchangeRateRepository interface {
	SaveExchangeRates(*[]models.ExchangeRate) error
	GetExchangeRatesForDuration(time.Time, time.Time) (*[]models.ExchangeRate, error)
}

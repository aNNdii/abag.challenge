package interfaces

import (
	"abag.challenge/internal/models"
	"time"
)

type IExchangeRateService interface {
	GetExchangeRatesForDuration(time.Time, time.Time) (*[]models.ExchangeRate, error)
	SaveExchangeRates(*[]models.ExchangeRate) error
}
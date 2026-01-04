package services

import (
	"abag.challenge/internal/interfaces"
	"abag.challenge/internal/models"
	"abag.challenge/internal/repositories"
	"time"
)

type ExchangeRateService struct {
	repository interfaces.IExchangeRateRepository
}

// Create new instance of ExchangeRateService
func NewExchangeRateService() (interfaces.IExchangeRateService, error) {
	repo, err := repositories.NewExchangeRateRepository()
	if err != nil {
		return nil, err
	}

	return &ExchangeRateService{
		repository: repo,
	}, nil
}

// Return previously saved exchange rates from database
func (s *ExchangeRateService) GetExchangeRatesForDuration(from time.Time, to time.Time) (*[]models.ExchangeRate, error) {
	return s.repository.GetExchangeRatesForDuration(from, to)
}

// Save exchange rates to database
func (s *ExchangeRateService) SaveExchangeRates(rates *[]models.ExchangeRate) error {
	return s.repository.SaveExchangeRates(rates)
}

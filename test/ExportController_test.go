package main

import (
	"abag.challenge/cmd/AnalyticsAPI/controllers"
	analyticsModels "abag.challenge/cmd/AnalyticsAPI/models"
	"abag.challenge/internal/models"
	"encoding/json"
	"errors"
	"io/ioutil"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type ExchangeRateService struct {
	Rates []models.ExchangeRate
	Error error
}

func (t *ExchangeRateService) GetExchangeRatesForDuration(from time.Time, to time.Time) (*[]models.ExchangeRate, error) {
	return &t.Rates, t.Error
}

func (t *ExchangeRateService) SaveExchangeRates(er *[]models.ExchangeRate) error {
	return nil
}

func TestExportController(t *testing.T) {
	// Disable log output while testing
	log.SetOutput(ioutil.Discard)

	ers := ExchangeRateService{
		Rates: []models.ExchangeRate{},
		Error: nil,
	}
	ec := controllers.ExportController{
		&ers,
	}

	t.Run("without_parameter", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/export/analytics", nil)
		w := httptest.NewRecorder()

		ec.HandleExportAnalytics(w, req)

		ec := http.StatusBadRequest
		gc := w.Code
		if ec != gc {
			t.Errorf("Expected status code does not match with given. Expected: %d. Given: %d", ec, gc)
		}
	})

	t.Run("from_after_to", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/export/analytics?from=2020-05-26%2000:00:00&to=2020-05-25%2000:00:00", nil)
		w := httptest.NewRecorder()

		ec.HandleExportAnalytics(w, req)

		ec := http.StatusBadRequest
		gc := w.Code
		if ec != gc {
			t.Errorf("Expected status code does not match with given. Expected: %d. Given: %d", ec, gc)
		}
	})

	t.Run("unable_to_load_from_database", func(t *testing.T) {
		ers.Error = errors.New("pretend database error")

		req := httptest.NewRequest("GET", "/export/analytics?from=2020-05-25%2000:00:00&to=2020-05-26%2000:00:00", nil)
		w := httptest.NewRecorder()

		ec.HandleExportAnalytics(w, req)

		ec := http.StatusInternalServerError
		gc := w.Code
		if ec != gc {
			t.Errorf("Expected status code does not match with given. Expected: %d. Given: %d", ec, gc)
		}
	})

	t.Run("valid_request", func(t *testing.T) {
		ers.Error = nil
		ers.Rates = []models.ExchangeRate{
			{
				Market:    "TEST-TEST",
				High:      1.5,
				Low:       0.5,
				Volume:    10.5,
				Timestamp: time.Date(2020, time.May, 25, 14, 05, 00, 00, time.UTC),
			},
			{
				Market:    "TEST-TEST",
				High:      2,
				Low:       0.5,
				Volume:    10.6,
				Timestamp: time.Date(2020, time.May, 25, 14, 10, 00, 00, time.UTC),
			},
			{
				Market:    "FOO-BAR",
				High:      1.25,
				Low:       0.4,
				Volume:    1.2,
				Timestamp: time.Date(2020, time.May, 25, 14, 15, 00, 00, time.UTC),
			},
			{
				Market:    "FOO-BAR",
				High:      0.5,
				Low:       0.2,
				Volume:    0.8,
				Timestamp: time.Date(2020, time.May, 25, 14, 20, 00, 00, time.UTC),
			},
		}

		req := httptest.NewRequest("GET", "/export/analytics?from=2020-05-25%2000:00:00&to=2020-05-26%2000:00:00", nil)
		w := httptest.NewRecorder()

		ec.HandleExportAnalytics(w, req)

		ec := http.StatusOK
		gc := w.Code
		if ec != gc {
			t.Errorf("Expected status code does not match with given. Expected: %d. Given: %d", ec, gc)
		}

		resp := []analyticsModels.ExportAnalyticsResponse{}
		json.Unmarshal(w.Body.Bytes(), &resp)

		el := 2
		gl := len(resp)
		if el != gl {
			t.Errorf("Expected length does not match given. Expected: %d. Given: %d", el, gl)
		}

		evg := 0.00952380952380949
		gvg := resp[0].MarketPairs["TEST-TEST"].Volume
		if evg != gvg {
			t.Errorf("Expected volume growth does not match given. Expected: %f. Given: %f", evg, gvg)
		}

		ehg := -0.6
		ghg := resp[1].MarketPairs["FOO-BAR"].High
		if ehg != ghg {
			t.Errorf("Expected high growth does not match given. Expected: %f. Given: %f", ehg, ghg)
		}

	})

}

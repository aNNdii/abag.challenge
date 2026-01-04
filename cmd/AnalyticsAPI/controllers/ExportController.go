package controllers

import (
	analyticsInterfaces "abag.challenge/cmd/AnalyticsAPI/interfaces"
	analyticsModels "abag.challenge/cmd/AnalyticsAPI/models"
	"abag.challenge/internal/interfaces"
	"abag.challenge/internal/models"
	"abag.challenge/internal/services"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

const DateLayout = "2006-01-02 15:04:05"

type ExportController struct {
	interfaces.IExchangeRateService
}

func NewExportController() (analyticsInterfaces.IExportController, error) {
	ers, err := services.NewExchangeRateService()
	if err != nil {
		return nil, err
	}

	return &ExportController{
		ers,
	}, nil
}

// Handles incoming analytics requests
func (ec *ExportController) HandleExportAnalytics(w http.ResponseWriter, r *http.Request) {
	// Todo: Optional - Write functions to remove duplicated code, checking parameters and write to responsewriter
	f := r.FormValue("from")
	t := r.FormValue("to")

	// Try to parse given from parameter as valid date
	from, err := time.Parse(DateLayout, f)
	if err != nil {
		log.Printf("Unable to parse given from parameter as date. From: %s. Error: %s", f, err)

		w.WriteHeader(http.StatusBadRequest)
		_, err = w.Write([]byte(`Unable to parse given "from" date as valid date.`))
		if err != nil {
			log.Printf("Unable to write to ResponseWriter. Error: %s", err)
		}

		return
	}

	// Try same for given to parameter
	to, err := time.Parse(DateLayout, t)
	if err != nil {
		log.Printf("Unable to parse given to parameter as date. To: %s. Error: %s", t, err)

		w.WriteHeader(http.StatusBadRequest)
		_, err = w.Write([]byte(`Unable to parse given "to" date as valid date.`))
		if err != nil {
			log.Printf("Unable to write to ResponseWriter. Error: %s", err)
		}
		return
	}

	// Check if "from" is after "to"
	if from.After(to) {
		log.Printf("Unable to handle request if from parameter is after to parameter.")

		w.WriteHeader(http.StatusBadRequest)
		_, err = w.Write([]byte(`From can't be bigger then to.`))
		if err != nil {
			log.Printf("Unable to write to ResponseWriter. Error: %s", err)
		}
		return
	}

	log.Printf("Received valid analytics request from %s timespan %s to %s.", r.RemoteAddr, from, to)

	// Get exchange rates for requested duration
	rates, err := ec.GetExchangeRatesForDuration(from, to)
	if err != nil {
		// Todo: Optional - Log failed request and or notify administrator
		log.Printf("Unable to get exchanges rates for given duration. Error: %s", err)

		w.WriteHeader(http.StatusInternalServerError)
		_, err = w.Write([]byte(`Internal server error.`))
		if err != nil {
			log.Printf("Unable to write to ResponseWriter. Error: %s", err)
		}
		return
	}

	// Process exchange rates for requested duration and generate growth values
	ea := ec.processExportAnalyticsRates(rates, time.Minute * 5)

	// Marshal growth response as json
	bytes, err := json.Marshal(ea)
	if err != nil {
		log.Printf("Unable to marshal ExportAnalyticsResponse as json. Error: %s", err)

		w.WriteHeader(http.StatusInternalServerError)
		_, err = w.Write([]byte(`Internal server error.`))
		if err != nil {
			log.Printf("Unable to write to ResponseWriter. Error: %s", err)
		}
		return
	}

	_, err = w.Write(bytes)
	if err != nil {
		log.Printf("Unable to write to ResponseWriter. Error: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}

// Processes given rates and creates volume, high and low growths
func (ec *ExportController) processExportAnalyticsRates(rates *[]models.ExchangeRate, interval time.Duration) *[]*analyticsModels.ExportAnalyticsResponse {
	cache := make(map[int64]*analyticsModels.ExportAnalyticsResponse)
	resp := make([]*analyticsModels.ExportAnalyticsResponse, 0)

	for i, c := 0, len(*rates); i < c; i++ {
		if i == c-1 {
			continue
		}

		cr := (*rates)[i]
		nr := (*rates)[i+1]

		// Check if same market, if not end of data for current marker, skip to next one
		if cr.Market != nr.Market {
			continue
		}

		// Check if duration is greater than five minutes, skip if greater
		if nr.Timestamp.Sub(cr.Timestamp) != interval {
			continue
		}

		// Try to get cache for current date, if not available create
		r, ok := cache[cr.Timestamp.Unix()]
		if !ok {
			ear := &analyticsModels.ExportAnalyticsResponse{
				From:        cr.Timestamp,
				To:          nr.Timestamp,
				MarketPairs: make(map[string]*analyticsModels.ExportAnalyticsResponseMarketGrowth),
			}

			cache[cr.Timestamp.Unix()] = ear
			resp = append(resp, ear)

			r = ear
		}

		// Calculate growth values for volume, high and low
		var vg, hg, lg float64 = 0, 0, 0

		if cr.Volume > 0 {
			vg = nr.Volume/cr.Volume - 1
		}

		if cr.High > 0 {
			hg = nr.High/cr.High - 1
		}

		if cr.Low > 0 {
			lg = nr.Low/cr.Low - 1
		}

		// Append growth results for given market to date summary
		r.MarketPairs[cr.Market] = &analyticsModels.ExportAnalyticsResponseMarketGrowth{
			Volume: vg,
			High:   hg,
			Low:    lg,
		}

	}

	return &resp
}

package services

import (
	crawlerModels "abag.challenge/cmd/ExchangeRateCrawler/models"
	"abag.challenge/internal/infrastructures"
	"abag.challenge/internal/interfaces"
	"abag.challenge/internal/models"
	"encoding/json"
	"errors"
	"io/ioutil"
	"log"
	"net/http"
	"time"
)

const (
	BittrexAPI        string = "https://bittrex.com/api/v1.1"
	BittrexProviderId int    = 1
)

type BittrexService struct {
	interfaces.IHTTPClient
}

// Service to communicate with bittrex api
func NewBittrexService() *BittrexService {
	return &BittrexService{
		infrastructures.NewHTTPClient(),
	}
}

// Returns current exchange rates from bittrex api
func (s *BittrexService) GetExchangeRates() (*[]models.ExchangeRate, error) {
	sum, err := s.getSummaries()
	if err != nil {
		return nil, err
	}

	sc := len(*sum)
	rates := make([]models.ExchangeRate, sc)

	t := time.Now()

	for i := 0; i < sc; i++ {
		rates[i] = models.ExchangeRate{
			Market:    (*(*sum)[i]).Market,
			High:      (*(*sum)[i]).High,
			Low:       (*(*sum)[i]).Low,
			Volume:    (*(*sum)[i]).Volume,
			Provider:  BittrexProviderId,
			Timestamp: t,
		}
	}

	return &rates, nil
}

// Fetches current exchange rates from btitrex api in their format
func (s *BittrexService) getSummaries() (*[]*crawlerModels.BittrexSummariesResponseResult, error) {
	resp, err := s.Get(BittrexAPI + "/public/getmarketsummaries")
	if err != nil || resp.StatusCode != http.StatusOK {
		log.Printf("Unable to obtain summaries data from bittrex api. Error: %s", err)
		return nil, err
	}

	b, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Unable to read bytes from bittrex request body. Error: %s", err)
		return nil, err
	}

	return s.parseSummaries(b)
}

// Parses and validates given data from bittrex api
func (s *BittrexService) parseSummaries(b []byte) (*[]*crawlerModels.BittrexSummariesResponseResult, error) {

	emr := &crawlerModels.BittrexSummariesResponse{}
	err := json.Unmarshal(b, emr)
	if err != nil {
		log.Printf("Unable to unmarshal given bittrex summaries response. Error: %s", err)
		return nil, err
	}

	if !emr.Success {
		log.Printf("Received bittrex summaries data containes error. Error: %s", emr.Message)
		return nil, errors.New(emr.Message)
	}

	return emr.Result, nil
}

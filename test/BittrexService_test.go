package main

import (
	"abag.challenge/cmd/ExchangeRateCrawler/services"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
	"testing"
)

type HTTPClient struct {
	Status     string
	StatusCode int
	Response   string
}

func (t *HTTPClient) Get(s string) (*http.Response, error) {
	r := strings.NewReader(t.Response)
	return &http.Response{
		Status:     t.Status,
		StatusCode: t.StatusCode,
		Body:       ioutil.NopCloser(r),
	}, nil
}

func TestBittrexService(t *testing.T) {
	// Disable log output while testing
	log.SetOutput(ioutil.Discard)

	// Create fake httpclient
	thc := &HTTPClient{
		Status:     "OK",
		StatusCode: 200,
	}

	bs := services.BittrexService{
		thc,
	}

	t.Run("checking invalid json", func(t *testing.T) {
		thc.Response = "[demo]"

		_, err := bs.GetExchangeRates()
		if err == nil {
			t.Error("Service should be unable to parse response and therefore fail.")
		}
	})

	t.Run("response_contains_error", func(t *testing.T) {
		thc.Response = `{"success":false,"message":"custom error","result":[]}`

		_, err := bs.GetExchangeRates()
		if err == nil {
			t.Error("Response contains custom error, therefore service should fail.")
		}
	})

	t.Run("check_valid_response", func(t *testing.T) {
		thc.Response = `{"success":true,"message":"","result":[{"MarketName":"BTC-STPT","High":0.00000125,"Low":0.00000117,"Volume":277275.36425738,"Last":0.00000120,"BaseVolume":0.33800602,"TimeStamp":"2020-05-24T20:03:09.43","Bid":0.00000121,"Ask":0.00000123,"OpenBuyOrders":71,"OpenSellOrders":299,"PrevDay":0.00000118,"Created":"2019-06-11T18:34:44.627"},{"MarketName":"ETH-WAXP","High":0.00027641,"Low":0.00021010,"Volume":203331.29460311,"Last":0.00023224,"BaseVolume":47.87424041,"TimeStamp":"2020-05-24T20:04:49.463","Bid":0.00023431,"Ask":0.00023849,"OpenBuyOrders":123,"OpenSellOrders":99,"PrevDay":0.00021483,"Created":"2018-02-15T01:09:15.167"}]}`

		er, err := bs.GetExchangeRates()
		if err != nil {
			t.Errorf("Response is valid, service should not fail at this point. Error: %s", err)
		}

		el := 2
		gl := len(*er)
		if gl != el {
			t.Errorf("Expected and given rates length does not match. Expected: %d. Given: %d", el, gl)
		}

		em := "BTC-STPT"
		gm := (*er)[0].Market
		if gm != em {
			t.Errorf(`Expected and given market name does not match. Expected: %s. Given: %s`, em, gm)
		}

		ev := 203331.29460311
		gv := (*er)[1].Volume
		if ev != gv {
			t.Errorf(`Expected and given volumne does not match. Expected: %f. Given %f`, ev, gv)
		}
	})
}

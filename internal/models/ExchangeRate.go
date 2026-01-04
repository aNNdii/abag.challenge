package models

import "time"

type ExchangeRate struct {
	Market    string
	High      float64
	Low       float64
	Volume    float64
	Provider  int
	Timestamp time.Time
}

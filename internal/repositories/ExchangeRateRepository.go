package repositories

import (
	"abag.challenge/internal/infrastructures"
	"abag.challenge/internal/interfaces"
	"abag.challenge/internal/models"
	"fmt"
	"log"
	"strings"
	"time"
)

type ExchangeRateRepository struct {
	db interfaces.IDatabase
}

// Create new instance of ExchangeRateRepository
func NewExchangeRateRepository() (interfaces.IExchangeRateRepository, error) {
	db, err := infrastructures.NewDatabase()
	if err != nil {
		return nil, err
	}

	return &ExchangeRateRepository{
		db: db,
	}, nil
}

// Returns exchanges rates for given duration from the database, ordered by market and timestamp ascending
func (r *ExchangeRateRepository) GetExchangeRatesForDuration(from time.Time, to time.Time) (*[]models.ExchangeRate, error){
	query := `	SELECT market, high, low, volume, timestamp 
				FROM abag.exchange_rates 
				WHERE timestamp >= ? AND timestamp <= ?
				ORDER BY market, timestamp;`

	rows, err := r.db.Query(query, from, to)
	if err != nil {
		log.Printf("Unable to query exchanges rates from %s to %s. Error: %s", from, to, err)
		return nil, err
	}

	defer rows.Close()

	rates := make([]models.ExchangeRate, 0)

	for rows.Next() {
		rate := models.ExchangeRate{}

		err := rows.Scan(&rate.Market, &rate.High, &rate.Low, &rate.Volume, &rate.Timestamp)
		if err != nil {
			return nil, err
		}

		rates = append(rates, rate)
	}

	err = rows.Err()
	if err != nil {
		log.Printf("Error happened while looping through received rows. Error: %s", err)
		return nil, err
	}

	return &rates, nil
}

// Create and execute query to save given exchange rates into db
func (r *ExchangeRateRepository) SaveExchangeRates(rates *[]models.ExchangeRate) error {
	q := `INSERT INTO abag.exchange_rates (market, high, low, volume, timestamp, provider_id) VALUES %s;`

	rc := len(*rates)
	v := make([]string, rc)
	args := make([]interface{}, rc*6)

	for i := 0; i < rc; i++ {
		v[i] = `(?, ?, ?, ?, ?, ?)`
		args[i*6] = (*rates)[i].Market
		args[i*6+1] = (*rates)[i].High
		args[i*6+2] = (*rates)[i].Low
		args[i*6+3] = (*rates)[i].Volume
		args[i*6+4] = (*rates)[i].Timestamp.Format("2006-01-02 15:04")
		args[i*6+5] = (*rates)[i].Provider
	}

	q = fmt.Sprintf(q, strings.Join(v, ","))

	_, err := r.db.Exec(q, args...)
	if err != nil {
		log.Printf("Insert query for current exchange rates failed. Error: %s", err)
		return err
	}

	return nil
}

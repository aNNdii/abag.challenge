package main

import (
	crawlerModels "abag.challenge/cmd/ExchangeRateCrawler/models"
	crawlerServices "abag.challenge/cmd/ExchangeRateCrawler/services"
	"abag.challenge/internal/models"
	"abag.challenge/internal/services"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const CrawlerOptionsKey = "crawler_options"

func main() {
	// Todo: Optional - If second backend is added, create factory for crawler instance creation

	ctx, cancel := context.WithCancel(context.Background())

	ers, err := services.NewExchangeRateService()
	if err != nil {
		log.Fatalf("Unable to create instance of ExchangeRateCrawler. Error: %s", err)
		return
	}

	// Create graceful shutdown channel
	q := initCloseSignal()

	// Initialize crawlers
	rch := initCrawlers(ctx)

	for {
		select {
		case <-q:
			log.Println("Received shutdown signal. Closing.")
			cancel()
			time.Sleep(time.Second)
			return
		case rates := <-rch:
			err := ers.SaveExchangeRates(rates)
			if err != nil {
				// Todo: Optional - Notify administrator, requeue rates to try again
				log.Printf("Unable to save given exchange rates. Error: %s", err)
				return
			}

			log.Println("Successfully saved given exchange rates.")
		}
	}
}

// Returns a channel, which receives data if user wishes to close the application
func initCloseSignal() chan os.Signal {
	ch := make(chan os.Signal)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	return ch
}

// Initializes crawler in their own goroutines
func initCrawlers(ctx context.Context) chan *[]models.ExchangeRate {
	crawlers := []crawlerModels.ExchangeRateCrawlerOptions{{
		"bittrex",
		crawlerServices.NewBittrexService(),
		time.Minute * 5,
	}}

	ratesCh := make(chan *[]models.ExchangeRate, len(crawlers))

	for i, c := 0, len(crawlers); i < c; i++ {
		crawlerCtx := context.WithValue(ctx, CrawlerOptionsKey, crawlers[i])
		go initCrawler(crawlerCtx, ratesCh)
	}

	return ratesCh
}

// Initializes crawler to request current exchange rates in given interval
func initCrawler(ctx context.Context, out chan *[]models.ExchangeRate) {
	options, ok := ctx.Value(CrawlerOptionsKey).(crawlerModels.ExchangeRateCrawlerOptions)
	if !ok {
		log.Println("Unable to read crawler options from context.")
		return
	}

	log.Printf("Crawler: %s - Creating crawler.", options.Id)

	for {
		select {
		case <-ctx.Done():
			log.Printf("Crawler: %s - Stopping crawler.", options.Id)
			return
		default:
			rates, err := options.Crawler.GetExchangeRates()
			if err != nil {
				log.Printf("Crawler: %s - Unable to load exchange rates from serivce. Error: %s", options.Id, err)
				return
			}

			log.Printf("Crawler: %s - Successfully crawled exchange rates.", options.Id)
			out <- rates
			time.Sleep(options.Interval)
		}
	}
}

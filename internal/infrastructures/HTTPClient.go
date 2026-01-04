package infrastructures

import (
	"abag.challenge/internal/interfaces"
	"net/http"
	"time"
)

type HTTPClient struct {
	*http.Client
}

// Returns http client with predefined options
func NewHTTPClient() interfaces.IHTTPClient {
	return &HTTPClient{
		&http.Client{
			Timeout: time.Second * 10,
		},
	}
}

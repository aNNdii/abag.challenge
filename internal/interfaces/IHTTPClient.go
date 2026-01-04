package interfaces

import "net/http"

type IHTTPClient interface {
	Get(string) (*http.Response, error)
}

package interfaces

import "net/http"

type IExportController interface {
	HandleExportAnalytics(http.ResponseWriter, *http.Request)
}
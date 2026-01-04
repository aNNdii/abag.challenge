package models

type BittrexSummariesResponse struct {
	Success bool                               `json:"success"`
	Message string                             `json:"message"`
	Result  *[]*BittrexSummariesResponseResult `json:"result"`
}

package view

// CurrencyView represents a currency for API responses
type CurrencyView struct {
	ID     int64  `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

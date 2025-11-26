package models

type CurrencySum struct {
	Currency string  `json:"currency"`
	Value    float64 `json:"value"`
	UsdValue float64 `json:"usd_value"`
}

type TotalSavings struct {
	Currencies []*CurrencySum `json:"currencies"`
	TotalUsd   float64        `json:"total_usd"`
}

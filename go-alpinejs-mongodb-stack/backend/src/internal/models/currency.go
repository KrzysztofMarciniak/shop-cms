package models

import (
	"github.com/stripe/stripe-go/v82"
	"strings"
)

type Currency struct {
	Code   stripe.Currency `json:"code"`
	Name   string          `json:"name"`
	Symbol string          `json:"symbol"`
}

var AvailableCurrencies = []Currency{
	{Code: stripe.CurrencyUSD, Name: "US Dollar", Symbol: "$"},
	{Code: stripe.CurrencyEUR, Name: "Euro", Symbol: "€"},
	{Code: stripe.CurrencyPLN, Name: "Polish Złoty", Symbol: "zł"},
}

var CurrencyByCode = map[stripe.Currency]Currency{}
var CurrencyByName = map[string]Currency{}

func init() {
	for _, c := range AvailableCurrencies {
		CurrencyByCode[c.Code] = c
		CurrencyByName[strings.ToLower(c.Name)] = c
	}
}

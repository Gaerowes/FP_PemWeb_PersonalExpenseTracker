package currency

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// FlexibleString accepts both JSON strings and numbers.
type FlexibleString string

func (s *FlexibleString) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)

	if len(data) == 0 {
		return fmt.Errorf("empty value")
	}

	// Handle JSON strings, including leading zeros.
	if data[0] == '"' {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}

		*s = FlexibleString(value)
		return nil
	}

	// Handle null values.
	if string(data) == "null" {
		*s = ""
		return nil
	}

	// Handle JSON numbers.
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return fmt.Errorf("expected string or number: %w", err)
	}

	*s = FlexibleString(number.String())
	return nil
}

// ExchangeRate represents an exchange rate from Frankfurter API.
type ExchangeRate struct {
	Date  string      `json:"date"`
	Base  string      `json:"base"`
	Quote string      `json:"quote"`
	Rate  json.Number `json:"rate"`
}

// Currency represents a currency returned by Frankfurter API.
type Currency struct {
	ISOCode    string         `json:"iso_code"`
	ISONumeric FlexibleString `json:"iso_numeric"`
	Name       string         `json:"name"`
	Symbol     string         `json:"symbol"`
	Type       string         `json:"type"`
	StartDate  string         `json:"start_date"`
	EndDate    string         `json:"end_date"`
}

// ConversionRequest represents a currency conversion request.
type ConversionRequest struct {
	Amount string `json:"amount"`
	From   string `json:"from"`
	To     string `json:"to"`
}

// ConversionResponse represents the result of a currency conversion.
type ConversionResponse struct {
	Amount          string      `json:"amount"`
	Base            string      `json:"base"`
	Quote           string      `json:"quote"`
	Rate            json.Number `json:"rate"`
	ConvertedAmount string      `json:"converted_amount"`
	RateDate        string      `json:"rate_date"`
	Source          string      `json:"source"`
}

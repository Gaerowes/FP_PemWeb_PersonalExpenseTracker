package currency

import (
	"context"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// CurrencyService handles currency-related business logic.
type CurrencyService struct {
	client *FrankfurterClient
}

// NewCurrencyService creates a new currency service.
func NewCurrencyService(client *FrankfurterClient) *CurrencyService {
	if client == nil {
		client = NewFrankfurterClient()
	}

	return &CurrencyService{
		client: client,
	}
}

// GetRate retrieves one exchange rate.
func (s *CurrencyService) GetRate(
	ctx context.Context,
	base string,
	quote string,
) (ExchangeRate, error) {
	return s.client.GetRate(ctx, base, quote)
}

// GetRates retrieves multiple exchange rates.
func (s *CurrencyService) GetRates(
	ctx context.Context,
	base string,
	quotes []string,
) ([]ExchangeRate, error) {
	return s.client.GetRates(ctx, base, quotes)
}

// GetCurrencies returns supported fiat currencies only.
func (s *CurrencyService) GetCurrencies(
	ctx context.Context,
) ([]Currency, error) {
	currencies, err := s.client.GetCurrencies(ctx)
	if err != nil {
		return nil, err
	}

	var result []Currency

	for _, currency := range currencies {
		if strings.EqualFold(currency.Type, "currency") {
			result = append(result, currency)
		}
	}

	return result, nil
}

// Convert converts an amount from one currency to another.
func (s *CurrencyService) Convert(
	ctx context.Context,
	request ConversionRequest,
) (ConversionResponse, error) {
	var result ConversionResponse

	amount, err := decimal.NewFromString(strings.TrimSpace(request.Amount))
	if err != nil {
		return result, fmt.Errorf("invalid amount: %w", err)
	}

	if !amount.IsPositive() {
		return result, fmt.Errorf("amount must be greater than zero")
	}

	base := strings.ToUpper(strings.TrimSpace(request.From))
	quote := strings.ToUpper(strings.TrimSpace(request.To))

	if base == "" || quote == "" {
		return result, fmt.Errorf("source and target currencies are required")
	}

	exchangeRate, err := s.client.GetRate(ctx, base, quote)
	if err != nil {
		return result, err
	}

	rate, err := decimal.NewFromString(exchangeRate.Rate.String())
	if err != nil {
		return result, fmt.Errorf("invalid exchange rate: %w", err)
	}

	if !rate.IsPositive() {
		return result, fmt.Errorf("exchange rate must be greater than zero")
	}

	convertedAmount := amount.Mul(rate)

	result = ConversionResponse{
		Amount:          amount.String(),
		Base:            exchangeRate.Base,
		Quote:           exchangeRate.Quote,
		Rate:            exchangeRate.Rate,
		ConvertedAmount: convertedAmount.String(),
		RateDate:        exchangeRate.Date,
		Source:          "Frankfurter API",
	}

	return result, nil
}

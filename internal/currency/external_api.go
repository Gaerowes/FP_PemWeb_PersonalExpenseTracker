package currency

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const frankfurterAPIBaseURL = "https://api.frankfurter.dev/v2"

// FrankfurterClient handles requests to the Frankfurter API.
type FrankfurterClient struct {
	httpClient *http.Client
	baseURL    string
}

// NewFrankfurterClient creates a new Frankfurter API client.
func NewFrankfurterClient() *FrankfurterClient {
	return &FrankfurterClient{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: frankfurterAPIBaseURL,
	}
}

// GetRate retrieves the exchange rate between two currencies.
func (c *FrankfurterClient) GetRate(
	ctx context.Context,
	base string,
	quote string,
) (ExchangeRate, error) {
	var result ExchangeRate

	base = strings.ToLower(strings.TrimSpace(base))
	quote = strings.ToLower(strings.TrimSpace(quote))

	if base == "" || quote == "" {
		return result, fmt.Errorf("base and quote currencies are required")
	}

	endpoint, err := url.JoinPath(c.baseURL, "rate", base, quote)
	if err != nil {
		return result, fmt.Errorf("build rate endpoint: %w", err)
	}

	if err := c.getJSON(ctx, endpoint, &result); err != nil {
		return result, err
	}

	return result, nil
}

// GetRates retrieves multiple exchange rates for one base currency.
func (c *FrankfurterClient) GetRates(
	ctx context.Context,
	base string,
	quotes []string,
) ([]ExchangeRate, error) {
	var result []ExchangeRate

	base = strings.ToLower(strings.TrimSpace(base))

	if base == "" {
		return nil, fmt.Errorf("base currency is required")
	}

	if len(quotes) == 0 {
		return nil, fmt.Errorf("at least one quote currency is required")
	}

	normalizedQuotes := make([]string, 0, len(quotes))

	for _, quote := range quotes {
		quote = strings.ToLower(strings.TrimSpace(quote))

		if quote == "" {
			return nil, fmt.Errorf("quote currency cannot be empty")
		}

		normalizedQuotes = append(normalizedQuotes, quote)
	}

	endpoint, err := url.JoinPath(c.baseURL, "rates")
	if err != nil {
		return nil, fmt.Errorf("build rates endpoint: %w", err)
	}

	params := url.Values{}
	params.Set("base", base)
	params.Set("quotes", strings.Join(normalizedQuotes, ","))

	endpoint += "?" + params.Encode()

	if err := c.getJSON(ctx, endpoint, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// GetCurrencies retrieves the currencies supported by Frankfurter.
func (c *FrankfurterClient) GetCurrencies(
	ctx context.Context,
) ([]Currency, error) {
	var result []Currency

	endpoint, err := url.JoinPath(c.baseURL, "currencies")
	if err != nil {
		return nil, fmt.Errorf("build currencies endpoint: %w", err)
	}

	if err := c.getJSON(ctx, endpoint, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// getJSON sends an HTTP GET request and decodes its JSON response.
func (c *FrankfurterClient) getJSON(
	ctx context.Context,
	endpoint string,
	result any,
) error {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("request Frankfurter API: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return fmt.Errorf("read API response: %w", err)
	}

	if response.StatusCode != http.StatusOK {
		var apiError struct {
			Message string `json:"message"`
		}

		if err := json.Unmarshal(body, &apiError); err == nil &&
			apiError.Message != "" {
			return fmt.Errorf(
				"Frankfurter API error (HTTP %d): %s",
				response.StatusCode,
				apiError.Message,
			)
		}

		return fmt.Errorf(
			"Frankfurter API returned HTTP %d: %s",
			response.StatusCode,
			strings.TrimSpace(string(body)),
		)
	}

	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("decode API response: %w", err)
	}

	return nil
}

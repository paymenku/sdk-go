package paymenku

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultBaseURL adalah base URL API Paymenku.
	DefaultBaseURL = "https://paymenku.com/api/v1"
	// Version adalah versi SDK.
	Version = "0.4.0"
)

// Client adalah klien API Paymenku.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	userAgent  string

	Transactions        *TransactionsService
	PaymentChannels     *PaymentChannelsService
	Fees                *FeesService
	PaymentInstructions *PaymentInstructionsService
	PaymentLinks        *PaymentLinksService
	Wallet              *WalletService
	QrisPay             *QrisPayService
}

// Option mengubah konfigurasi Client.
type Option func(*Client)

// WithBaseURL mengganti base URL (misalnya untuk pengujian).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithHTTPClient memakai http.Client milik pemanggil.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) { c.httpClient = client }
}

// WithTimeout mengatur timeout permintaan bila http.Client belum diberikan.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) { c.httpClient = &http.Client{Timeout: timeout} }
}

// WithUserAgent mengganti User-Agent.
func WithUserAgent(userAgent string) Option {
	return func(c *Client) { c.userAgent = userAgent }
}

// NewClient membuat klien dengan kunci API live atau sandbox.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("paymenku: API key wajib diisi")
	}

	client := &Client{
		apiKey:     apiKey,
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		userAgent:  "paymenku-go/" + Version,
	}

	for _, opt := range opts {
		opt(client)
	}

	if client.httpClient == nil {
		client.httpClient = &http.Client{Timeout: 30 * time.Second}
	}

	client.Transactions = &TransactionsService{client: client}
	client.PaymentChannels = &PaymentChannelsService{client: client}
	client.Fees = &FeesService{client: client}
	client.PaymentInstructions = &PaymentInstructionsService{client: client}
	client.PaymentLinks = &PaymentLinksService{client: client}
	client.Wallet = &WalletService{client: client}
	client.QrisPay = &QrisPayService{client: client}

	return client, nil
}

type requestConfig struct {
	idempotencyKey string
}

// RequestOption mengubah satu permintaan.
type RequestOption func(*requestConfig)

// WithIdempotencyKey mengirim header Idempotency-Key.
func WithIdempotencyKey(key string) RequestOption {
	return func(config *requestConfig) { config.idempotencyKey = key }
}

type envelope struct {
	Status     string              `json:"status"`
	Success    *bool               `json:"success"`
	Message    string              `json:"message"`
	Data       json.RawMessage     `json:"data"`
	Errors     map[string][]string `json:"errors"`
	ErrorCode  string              `json:"error_code"`
	Pagination Pagination          `json:"pagination"`
}

func (c *Client) do(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	body any,
	opts ...RequestOption,
) (*envelope, error) {
	var config requestConfig
	for _, opt := range opts {
		opt(&config)
	}

	endpoint := c.baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}

	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("paymenku: body tidak dapat diubah menjadi JSON: %w", err)
		}
		payload = bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(ctx, method, endpoint, payload)
	if err != nil {
		return nil, &NetworkError{Err: err}
	}

	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", c.userAgent)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if config.idempotencyKey != "" {
		request.Header.Set("Idempotency-Key", config.idempotencyKey)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, &NetworkError{Err: err}
	}
	defer response.Body.Close()

	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, &NetworkError{Err: err}
	}

	var parsed envelope
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return nil, &ResponseError{StatusCode: response.StatusCode, Body: raw}
		}
	}

	isError := response.StatusCode >= 400 ||
		parsed.Status == "error" ||
		(parsed.Success != nil && !*parsed.Success)
	if isError {
		message := parsed.Message
		if message == "" {
			message = http.StatusText(response.StatusCode)
		}
		return nil, &APIError{
			StatusCode: response.StatusCode,
			Message:    message,
			Errors:     parsed.Errors,
			ErrorCode:  parsed.ErrorCode,
			Body:       raw,
		}
	}

	return &parsed, nil
}

func decodeData[T any](env *envelope) (T, error) {
	var out T
	if len(env.Data) == 0 {
		return out, nil
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return out, fmt.Errorf("paymenku: data respons tidak valid: %w", err)
	}
	return out, nil
}

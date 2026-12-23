// Package domainreseller is the official Go client of the ArabyHost domain reseller API: check, register, transfer and
// renew domain names, point them with nameservers or DNS records, and manage the owner, the lock and WHOIS privacy.
// Prices and the balance are in Egyptian pounds or US dollars.
//
// The API is described at https://arabyhost.com/en/domain-reseller/docs/.
package domainreseller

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

// Version is the version of this client.
const Version = "1.1.0"

const (
	baseURL = "https://panel.arabyhost.com/api/partner/v1"
	// Purchases wait for the registry, which can take up to a minute.
	purchaseTimeout = 90 * time.Second
	callTimeout     = 30 * time.Second
	maxAnswer       = 8 << 20
)

// Client calls the API with one key. It is safe for use by several goroutines.
type Client struct {
	key      string
	base     string
	language string
	retries  int
	http     *http.Client
}

// Option changes how a Client works.
type Option func(*Client)

// WithHTTPClient uses your own HTTP client.
func WithHTTPClient(c *http.Client) Option { return func(o *Client) { o.http = c } }

// WithLanguage sets the language of the error messages: "en" (the default) or "ar".
func WithLanguage(language string) Option { return func(o *Client) { o.language = language } }

// WithRetries sets how many times a call without an answer is sent again. The default is 2.
func WithRetries(n int) Option { return func(o *Client) { o.retries = n } }

// New makes a client. The key comes from the Domain API page of your ArabyHost panel and starts with "ahdp_".
func New(key string, options ...Option) (*Client, error) {
	if !strings.HasPrefix(key, "ahdp_") {
		return nil, errors.New(`domainreseller: the key starts with "ahdp_", create one on the Domain API page of your ArabyHost panel`)
	}
	c := &Client{key: key, base: baseURL, language: "en", retries: 2, http: &http.Client{}}
	for _, option := range options {
		option(c)
	}

	return c, nil
}

// Error is a refusal of the API. Decide by Code ("insufficient_balance", "not_available", …), never by Message.
type Error struct {
	Code    string
	Message string
	Status  int
	// Details is the whole error as it came: price, balance, fields, retry_after, order…
	Details map[string]any
}

func (e *Error) Error() string {
	return fmt.Sprintf("domainreseller: %s (%s, HTTP %d)", e.Message, e.Code, e.Status)
}

// Code returns the code of an API error, or "" when err is something else, such as a lost connection.
func Code(err error) string {
	var refusal *Error
	if errors.As(err, &refusal) {
		return refusal.Code
	}

	return ""
}

type answer struct {
	Data  json.RawMessage `json:"data"`
	Meta  *PageInfo       `json:"meta"`
	Error json.RawMessage `json:"error"`
}

// call may send every request again when no answer came: reads and settings by nature, purchases by their request id.
func (c *Client) call(ctx context.Context, method, path string, query url.Values, body, into any, timeout time.Duration) (*PageInfo, error) {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return nil, fmt.Errorf("domainreseller: %w", err)
		}
	}
	address := c.base + path
	if len(query) > 0 {
		address += "?" + query.Encode()
	}

	var status int
	var text []byte
	var err error
	for attempt := 0; attempt <= c.retries; attempt++ {
		status, text, err = c.send(ctx, method, address, payload, timeout)
		if err == nil || ctx.Err() != nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("domainreseller: no answer: %w", err)
	}

	var got answer
	readable := json.Unmarshal(text, &got) == nil
	if status >= 200 && status < 300 && readable && len(got.Data) > 0 {
		if into != nil {
			if err := json.Unmarshal(got.Data, into); err != nil {
				return nil, fmt.Errorf("domainreseller: %w", err)
			}
		}

		return got.Meta, nil
	}

	refusal := &Error{Code: fmt.Sprintf("http_%d", status), Message: "the answer could not be read", Status: status}
	if readable && json.Unmarshal(got.Error, &refusal.Details) == nil {
		if code, ok := refusal.Details["code"].(string); ok {
			refusal.Code = code
		}
		if message, ok := refusal.Details["message"].(string); ok {
			refusal.Message = message
		}
	}

	return nil, refusal
}

func (c *Client) send(ctx context.Context, method, address string, payload []byte, timeout time.Duration) (int, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(payload))
	if err != nil {
		return 0, nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.key)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Accept-Language", c.language)
	request.Header.Set("User-Agent", "ArabyHost-Go/"+Version)
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.http.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	text, err := io.ReadAll(io.LimitReader(response.Body, maxAnswer))

	return response.StatusCode, text, err
}

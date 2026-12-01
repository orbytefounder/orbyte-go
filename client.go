package orbyte

import (
 "bytes"
 "context"
 "errors"
 "fmt"
 "io"
 "net/http"
 "sync"
 "time"
)

const DefaultBaseURL = " https://orbyte-api.onrender.com "

var (
 ErrRateLimited = errors.New("orbyte: rate limit exceeded (HTTP 429)")
 ErrBadRequest = errors.New("orbyte: invalid or blocked payload (HTTP 400)")
)

var bufPool = sync.Pool{
 New: func() any {
  return bytes.NewBuffer(make([]byte, 0, 1024))
 },
}

// Client is a zero-allocation Go client for the Orbyte AI & API Gateway.
type Client struct {
 baseURL string
 apiKey string
 httpClient *http.Client
}

// Option configures the Orbyte Client.
type Option func(*Client)

// WithBaseURL overrides the default Orbyte gateway endpoint.
func WithBaseURL(url string) Option {
 return func(c *Client) {
  if url != "" {
   c.baseURL = url
  }
 }
}

// WithHTTPClient sets a custom http.Client with connection pooling.
func WithHTTPClient(hc *http.Client) Option {
 return func(c *Client) {
  if hc != nil {
   c.httpClient = hc
  }
 }
}

// NewClient initializes a production-ready Orbyte SDK client.
func NewClient(apiKey string, opts ...Option) *Client {
 c := &Client{
  baseURL: DefaultBaseURL,
  apiKey: apiKey,
  httpClient: &http.Client{
   Timeout: 10 * time.Second,
   Transport: &http.Transport{
    MaxIdleConns: 100,
    MaxIdleConnsPerHost: 100,
    IdleConnTimeout: 90 * time.Second,
   },
  },
 }
 for _, opt := range opts {
  opt(c)
 }
 return c
}

// Route sends a payload through the Orbyte orchestration gateway using pooled buffers.
func (c *Client) Route(ctx context.Context, target string, payload []byte) ([]byte, error) {
 buf := bufPool.Get().(*bytes.Buffer)
 buf.Reset()
 defer bufPool.Put(buf)

 buf.Write(payload)

 req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/orchestrate", buf)
 if err != nil {
  return nil, err
 }

 req.Header.Set("Content-Type", "application/json")
 if c.apiKey != "" {
  req.Header.Set("Authorization", "Bearer "+c.apiKey)
 }
 if target != "" {
  req.Header.Set("X-Orbyte-Target", target)
 }

 resp, err := c.httpClient.Do(req)
 if err != nil {
  return nil, err
 }
 defer resp.Body.Close()

 switch resp.StatusCode {
 case http.StatusTooManyRequests:
  return nil, ErrRateLimited
 case http.StatusBadRequest:
  return nil, ErrBadRequest
 }

 if resp.StatusCode < 200 || resp.StatusCode >= 300 {
  return nil, fmt.Errorf("orbyte: unexpected status %d", resp.StatusCode)
 }

 return io.ReadAll(resp.Body)
}

// Health checks whether the Orbyte gateway node is reachable and healthy.
func (c *Client) Health(ctx context.Context) error {
 req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/", nil)
 if err != nil {
  return err
 }
 resp, err := c.httpClient.Do(req)
 if err != nil {
  return err
 }
 defer resp.Body.Close()

 if resp.StatusCode != http.StatusOK {
  return fmt.Errorf("orbyte: health check failed with status %d", resp.StatusCode)
 }
 return nil
}

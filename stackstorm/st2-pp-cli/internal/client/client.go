package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"st2-pp-cli/internal/config"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	DryRun     bool
	headers    map[string]string
}

type APIError struct {
	Method     string
	Path       string
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s %s returned HTTP %d: %s", e.Method, e.Path, e.StatusCode, e.Body)
}

func New(cfg *config.Config, timeout time.Duration) *Client {
	headers := map[string]string{}
	if name, value := cfg.AuthHeader(); name != "" && value != "" {
		headers[name] = value
	}
	return &Client{
		BaseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		HTTPClient: &http.Client{Timeout: timeout},
		headers:    headers,
	}
}

func (c *Client) Get(path string, params map[string]string) (json.RawMessage, error) {
	return c.do("GET", path, params, nil)
}

func (c *Client) Post(path string, body any) (json.RawMessage, error) {
	return c.do("POST", path, nil, body)
}

func (c *Client) do(method, path string, params map[string]string, body any) (json.RawMessage, error) {
	target := c.BaseURL + path
	parsed, err := url.Parse(target)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}
	q := parsed.Query()
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if params[k] != "" {
			q.Set(k, params[k])
		}
	}
	parsed.RawQuery = q.Encode()

	var bodyBytes []byte
	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
	}

	if c.DryRun {
		preview := map[string]any{
			"method":  method,
			"url":     parsed.String(),
			"headers": c.headers,
		}
		if len(bodyBytes) > 0 {
			preview["body"] = json.RawMessage(bodyBytes)
		}
		out, _ := json.Marshal(preview)
		return out, nil
	}

	var reader io.Reader
	if len(bodyBytes) > 0 {
		reader = bytes.NewReader(bodyBytes)
	}
	req, err := http.NewRequest(method, parsed.String(), reader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	if len(bodyBytes) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "st2-pp-cli")
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{Method: method, Path: path, StatusCode: resp.StatusCode, Body: string(respBody)}
	}
	if len(respBody) == 0 {
		respBody = []byte("{}")
	}
	return json.RawMessage(respBody), nil
}

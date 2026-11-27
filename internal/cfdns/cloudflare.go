package cfdns

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const apiBase = "https://api.cloudflare.com/client/v4"

type Client struct {
	token, zone, name string
	http              *http.Client

	mu     sync.Mutex
	lastIP string
}

func New(token, zone, name string) *Client {
	return &Client{token: token, zone: zone, name: name, http: &http.Client{Timeout: 15 * time.Second}}
}

type record struct {
	ID      string `json:"id"`
	Content string `json:"content"`
}

type apiResp struct {
	Success bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	Result json.RawMessage `json:"result"`
}

// Sync makes the A record equal to ip. It returns true if Cloudflare was changed.
// Unless force is set, it skips all API calls when ip is the same as last time.
func (c *Client) Sync(ctx context.Context, ip string, force bool) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !force && ip == c.lastIP {
		return false, nil
	}

	var recs []record
	q := url.Values{"type": {"A"}, "name": {c.name}}
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/zones/%s/dns_records?%s", c.zone, q.Encode()), nil, &recs); err != nil {
		return false, fmt.Errorf("list records: %w", err)
	}

	body := map[string]any{"type": "A", "name": c.name, "content": ip, "ttl": 120, "proxied": false}

	switch {
	case len(recs) == 0:
		if err := c.do(ctx, http.MethodPost, fmt.Sprintf("/zones/%s/dns_records", c.zone), body, nil); err != nil {
			return false, fmt.Errorf("create record: %w", err)
		}
	case recs[0].Content == ip:
		c.lastIP = ip
		return false, nil
	default:
		if err := c.do(ctx, http.MethodPut, fmt.Sprintf("/zones/%s/dns_records/%s", c.zone, recs[0].ID), body, nil); err != nil {
			return false, fmt.Errorf("update record: %w", err)
		}
	}
	c.lastIP = ip
	return true, nil
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var rdr *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req, err := http.NewRequestWithContext(ctx, method, apiBase+path, rdr)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var ar apiResp
	if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
		return fmt.Errorf("decode response (HTTP %d): %w", resp.StatusCode, err)
	}
	if !ar.Success {
		var msgs []string
		for _, e := range ar.Errors {
			msgs = append(msgs, fmt.Sprintf("%d: %s", e.Code, e.Message))
		}
		return fmt.Errorf("cloudflare error (HTTP %d): %s", resp.StatusCode, strings.Join(msgs, "; "))
	}
	if out != nil {
		return json.Unmarshal(ar.Result, out)
	}
	return nil
}

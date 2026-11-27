package netinfo

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

var endpoints = []string{
	"https://api.ipify.org",
	"https://ipv4.icanhazip.com",
}

var client = &http.Client{Timeout: 8 * time.Second}

// PublicIP returns the current public IPv4 address.
func PublicIP(ctx context.Context) (string, error) {
	var lastErr error
	for _, url := range endpoints {
		ip, err := fetch(ctx, url)
		if err == nil {
			return ip, nil
		}
		lastErr = err
	}
	return "", fmt.Errorf("could not determine public IP: %w", lastErr)
}

func fetch(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s returned %s", url, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 64))
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(b))
	ip := net.ParseIP(s)
	if ip == nil || ip.To4() == nil {
		return "", fmt.Errorf("%s returned an invalid IPv4 address %q", url, s)
	}
	return s, nil
}

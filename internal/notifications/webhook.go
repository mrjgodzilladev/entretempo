package notifications

// Experimental webhook sender. It is not wired to any third-party service and
// refuses private/link-local destinations unless explicitly allowed for local
// testing. The dial path re-checks the resolved address, so DNS rebinding
// cannot bypass the policy.

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// WebhookSender POSTs signed JSON to one URL.
type WebhookSender struct {
	url        *url.URL
	secret     []byte
	allowLocal bool
	client     *http.Client
}

// NewWebhookSender validates the URL and builds an SSRF-safe HTTP client.
// allowLocal must stay false outside tests: it permits loopback/private ranges
// but never link-local (cloud metadata).
func NewWebhookSender(rawURL, secret string, allowLocal bool) (*WebhookSender, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("webhook URL must be an absolute http(s) URL")
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			for _, ip := range ips {
				if !addressAllowed(ip.IP, allowLocal) {
					continue
				}
				return dialer.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
			}
			return nil, fmt.Errorf("webhook destination is not allowed")
		},
	}
	return &WebhookSender{
		url: u, secret: []byte(secret), allowLocal: allowLocal,
		client: &http.Client{
			Timeout:   10 * time.Second,
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func addressAllowed(ip net.IP, allowLocal bool) bool {
	if ip.IsUnspecified() || ip.IsMulticast() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() {
		return allowLocal
	}
	return true
}

// Send delivers one signed message.
func (w *WebhookSender) Send(ctx context.Context, m Mail) error {
	payload, err := json.Marshal(map[string]string{
		"to": m.To, "subject": m.Subject, "body": m.Body,
	})
	if err != nil {
		return err
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, w.secret)
	mac.Write([]byte(ts))
	mac.Write([]byte("."))
	mac.Write(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.url.String(), bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Entretempo-Timestamp", ts)
	req.Header.Set("X-Entretempo-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))

	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("webhook delivery: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook status %d", resp.StatusCode)
	}
	return nil
}

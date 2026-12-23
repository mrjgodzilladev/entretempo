package notifications

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestWebhookSenderSignsPayload(t *testing.T) {
	var got map[string]string
	var wantSig string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		ts := r.Header.Get("X-Entretempo-Timestamp")
		mac := hmac.New(sha256.New, []byte("secret"))
		mac.Write([]byte(ts))
		mac.Write([]byte("."))
		mac.Write(body)
		wantSig = "sha256=" + hex.EncodeToString(mac.Sum(nil))
		if r.Header.Get("X-Entretempo-Signature") != wantSig {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.Unmarshal(body, &got)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	s, err := NewWebhookSender(srv.URL, "secret", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Send(context.Background(), Mail{To: "a@example.test", Subject: "subject", Body: "body"}); err != nil {
		t.Fatalf("send: %v", err)
	}
	if got["to"] != "a@example.test" || got["subject"] != "subject" || got["body"] != "body" {
		t.Fatalf("payload = %v", got)
	}
	if wantSig == "" {
		t.Fatal("receiver was not called")
	}
}

func TestWebhookSenderBlocksPrivateDestinations(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	s, err := NewWebhookSender(srv.URL, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Send(context.Background(), Mail{}); err == nil {
		t.Fatal("loopback destination was allowed without an explicit opt-in")
	}
}

func TestWebhookSenderNeverAllowsLinkLocalMetadata(t *testing.T) {
	s, err := NewWebhookSender("http://169.254.169.254/latest/meta-data", "", true)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := s.Send(ctx, Mail{}); err == nil {
		t.Fatal("cloud metadata address was allowed")
	}
}

func TestWebhookSenderDoesNotFollowRedirectsAndRejectsNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/other" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.Redirect(w, r, "/other", http.StatusFound)
	}))
	defer srv.Close()
	s, err := NewWebhookSender(srv.URL, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Send(context.Background(), Mail{}); err == nil {
		t.Fatal("redirect was accepted")
	}
}

func TestNewWebhookSenderValidatesURL(t *testing.T) {
	for _, raw := range []string{"", "file:///etc/passwd", "ftp://example.test/x", "http://"} {
		if _, err := NewWebhookSender(raw, "", false); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
}

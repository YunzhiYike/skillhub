package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProviderRequests(t *testing.T) {
	for _, config := range Defaults() {
		t.Run(config.Provider, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-secret" || r.Method != http.MethodPost {
					t.Errorf("incorrect provider request")
				}
				var body struct {
					Model    string `json:"model"`
					Messages []struct {
						Role    string `json:"role"`
						Content string `json:"content"`
					} `json:"messages"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					return
				}
				if body.Model != config.Model || len(body.Messages) != 2 || body.Messages[0].Role != "system" || body.Messages[1].Content != "only this selection" {
					t.Errorf("incorrect completion body: %+v", body)
				}
				_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"optimized markdown"}}]}`))
			}))
			defer server.Close()
			config.BaseURL = server.URL + "/v1"
			got, err := Complete(context.Background(), config, "test-secret", "edit markdown", "only this selection")
			if err != nil || got != "optimized markdown" {
				t.Fatalf("%q, %v", got, err)
			}
		})
	}
}

func TestInvalidOrIncompleteResponsesAreRejected(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"bad-key", 401, `{"error":{"message":"echo test-secret"}}`},
		{"quota", 429, `{}`},
		{"server-error", 503, `{}`},
		{"invalid-json", 200, `not json`},
		{"empty", 200, `{"choices":[]}`},
		{"truncated", 200, `{"choices":[{"finish_reason":"length","message":{"content":"partial text"}}]}`},
		{"refusal", 200, `{"choices":[{"finish_reason":"stop","message":{"content":"","refusal":"no"}}]}`},
		{"blank", 200, `{"choices":[{"finish_reason":"stop","message":{"content":"  "}}]}`},
		{"redirect", 302, ``},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", "/redirected")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			c := Defaults()[0]
			c.BaseURL = server.URL
			if text, err := Complete(context.Background(), c, "test-secret", "edit", "original"); err == nil || text != "" || strings.Contains(err.Error(), "test-secret") {
				t.Fatalf("unsafe response: %q, %v", text, err)
			}
		})
	}
}

func TestRequestCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	}))
	defer server.Close()
	c := Defaults()[0]
	c.BaseURL = server.URL
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	if _, err := Complete(ctx, c, "test-secret", "edit", "original"); err == nil {
		t.Fatal("cancelled request succeeded")
	}
}

func TestInvalidConfiguration(t *testing.T) {
	for _, endpoint := range []string{"https://user:secret@example.org", "https://example.org?key=secret", "file:///private", "https://example.org/#fragment"} {
		c := Defaults()[0]
		c.BaseURL = endpoint
		if _, err := Validate(c); err == nil {
			t.Fatalf("accepted invalid endpoint %s", endpoint)
		}
	}
}

func TestHTTPAndHTTPSCustomEndpoints(t *testing.T) {
	for _, endpoint := range []string{"http://156.238.229.100:8080/v1", "http://gateway.example/v1", "http://localhost:8080/v1", "https://gateway.example/v1"} {
		c := Defaults()[0]
		c.BaseURL = endpoint
		if _, err := Validate(c); err != nil {
			t.Fatalf("valid custom endpoint rejected: %s, %v", endpoint, err)
		}
	}
}

package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRootHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	RootHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d; want %d", res.StatusCode, http.StatusOK)
	}
	if strings.TrimSpace(string(body)) != "Hello, World!" {
		t.Fatalf("body = %q; want %q", string(body), "Hello, World!")
	}
}

func TestPingHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rr := httptest.NewRecorder()
	PingHandler(rr, req)

	res := rr.Result()
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d; want %d", res.StatusCode, http.StatusOK)
	}
	if strings.TrimSpace(string(body)) != "pong" {
		t.Fatalf("body = %q; want %q", string(body), "pong")
	}
}

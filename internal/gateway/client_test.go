package gateway

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func client(t *testing.T, address string) *Client {
	t.Helper()
	made, err := New(Options{Address: address})
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// A gateway without any part in its config.
func empty() http.Handler {
	return http.HandlerFunc(func(answer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/api/me" {
			_, _ = answer.Write([]byte(`{"program": "1.0.0"}`))
			return
		}
		answer.WriteHeader(http.StatusNotFound)
		_, _ = answer.Write([]byte(`{"error": "there is no such thing"}`))
	})
}

func TestOnlyAGatewayCanSayThatAPartIsMissing(t *testing.T) {
	server := httptest.NewServer(empty())
	defer server.Close()
	_, err := client(t, server.URL+"/api").Read(context.Background(), "pools", "shop")
	if !errors.Is(err, ErrMissing) {
		t.Fatalf("a gateway without the pool: %v", err)
	}
	// The route has moved, or the address is of another server.
	_, err = client(t, server.URL+"/old").Read(context.Background(), "pools", "shop")
	if err == nil || errors.Is(err, ErrMissing) {
		t.Fatalf("Terraform would forget the pool: %v", err)
	}
}

func TestASocketNeedsNoProxy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "admin.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	made := client(t, "unix:"+path)
	transport, ok := made.http.Transport.(*http.Transport)
	if !ok || transport.Proxy != nil {
		t.Fatal("a proxy would be asked")
	}
	server := &http.Server{Handler: http.HandlerFunc(
		func(answer http.ResponseWriter, _ *http.Request) {
			_, _ = answer.Write([]byte(`{"program": "1.0.0"}`))
		})}
	go func() { _ = server.Serve(listener) }()
	defer func() { _ = server.Close() }()
	if program, err := made.Program(context.Background()); err != nil || program != "1.0.0" {
		t.Fatalf("%q, %v", program, err)
	}
}

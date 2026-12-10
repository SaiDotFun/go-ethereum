package rpc

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPObserver(t *testing.T) {
	server := NewServer()
	type observation struct {
		method string
		code   int
	}
	got := make(chan observation, 4)
	server.SetHTTPObserver(func(method string, code int, elapsed time.Duration) {
		got <- observation{method, code}
	})
	for _, body := range []string{
		`[{"jsonrpc":"2.0","method":"rpc_modules","id":1},{"jsonrpc":"2.0","method":"rpc_modules"},{"jsonrpc":"2.0","method":"missing_method","id":2}]`,
		`{`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		server.ServeHTTP(httptest.NewRecorder(), req)
	}
	want := []observation{{"rpc_modules", 0}, {"rpc_modules", 0}, {"missing_method", -32601}, {"", -32700}}
	for i, expected := range want {
		select {
		case actual := <-got:
			if actual != expected {
				t.Fatalf("observation %d: got %+v, want %+v", i, actual, expected)
			}
		default:
			t.Fatalf("missing observation %d", i)
		}
	}
}

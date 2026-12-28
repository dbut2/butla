package main

import (
	"net/http/httptest"
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRedirect(t *testing.T) {
	var example Config
	sanic(yaml.Unmarshal(must(os.ReadFile("config.example.yaml")), &example))
	noDefault := Config{"sho.rt": {"/x": "https://x.com"}}

	tests := []struct {
		name   string
		con    Config
		method string
		host   string
		target string
		want   string
	}{
		{"host path", example, "GET", "sho.rt", "/x", "https://x.com"},
		{"host path with trailing slash and query", example, "GET", "sho.rt", "/x/?utm=1", "https://x.com"},
		{"host default beats default path", example, "GET", "sho.rt", "/google", "https://example.net"},
		{"host with port", example, "GET", "sho.rt:8080", "/x", "https://x.com"},
		{"host in capitals", example, "GET", "SHO.RT", "/x", "https://x.com"},
		{"port in config", Config{"localhost:8080": {"/x": "https://x.com"}}, "GET", "localhost:8080", "/x", "https://x.com"},
		{"unknown host path", example, "GET", "other.com", "/google", "https://www.google.com"},
		{"unknown host default", example, "GET", "other.com", "/nope", "https://example.com"},
		{"host without default falls through", Config{"sho.rt": {}, "default": {"/x": "https://x.com"}}, "GET", "sho.rt", "/x", "https://x.com"},
		{"no match", noDefault, "GET", "sho.rt", "/nope", ""},
		{"unknown host no match", noDefault, "GET", "other.com", "/x", ""},
		{"connect", example, "CONNECT", "1.2.3.4:443", "1.2.3.4:443", "https://example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, tt.target, nil)
			r.Host = tt.host
			w := httptest.NewRecorder()
			tt.con.ServeHTTP(w, r)

			code := 307
			if tt.want == "" {
				code = 404
			}
			if got := w.Header().Get("Location"); w.Code != code || got != tt.want {
				t.Errorf("got %d %q, want %d %q", w.Code, got, code, tt.want)
			}
		})
	}
}

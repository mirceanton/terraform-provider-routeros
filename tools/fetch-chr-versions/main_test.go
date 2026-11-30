package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchVersion(t *testing.T) {
	for _, tc := range []struct {
		name, body, want string
		status           int
	}{
		{"stable release", `<rss><channel><item><title>RouterOS 7.25.2 (stable)</title></item></channel></rss>`, "7.25.2", 200},
		{"long-term release", `<rss><channel><item><title>RouterOS 7.24.7 (long-term)</title></item></channel></rss>`, "7.24.7", 200},
		{"empty feed", `<rss><channel/></rss>`, "", 200},
		{"unrecognized title", `<rss><channel><item><title>Service unavailable</title></item></channel></rss>`, "", 200},
		{"malformed XML", `<rss>`, "", 200},
		{"HTTP failure", `Service unavailable`, "", 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			got, err := fetchVersion(server.URL)
			if tc.want == "" {
				if err == nil {
					t.Fatalf("expected feed failure, got %q", got)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

package generator

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchList(t *testing.T) {
	complete := "// ===BEGIN PRIVATE DOMAINS===\nblogspot.com\n// ===END PRIVATE DOMAINS===\n"

	testCases := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{"complete list", http.StatusOK, complete, false},
		{"error status", http.StatusNotFound, complete, true},
		{"missing end marker", http.StatusOK, "// ===BEGIN PRIVATE DOMAINS===\nblogspot.com\n", true},
		{"empty body", http.StatusOK, "", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()

			got, err := fetchList(context.Background(), server.URL)
			if (err != nil) != tc.wantErr {
				t.Fatalf("fetchList() error = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && got != tc.body {
				t.Errorf("fetchList() = %q, want %q", got, tc.body)
			}
		})
	}
}

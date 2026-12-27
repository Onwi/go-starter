package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeStore implements only what these tests call.
type fakeStore struct{ Store }

func (fakeStore) CreateItem(_ context.Context, name string) (Item, error) {
	return Item{ID: 1, Name: name}, nil
}

func TestCreateItem(t *testing.T) {
	tests := []struct {
		name, body string
		want       int
	}{
		{"valid", `{"name":"book"}`, http.StatusCreated},
		{"empty name", `{"name":" "}`, http.StatusBadRequest},
		{"bad JSON", `{`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/items", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			New(fakeStore{}).ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

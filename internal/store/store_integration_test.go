//go:build integration

package store

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestItems(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("TEST_DATABASE_URL is not set; run `make integration-tests`")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	created, err := s.CreateItem(ctx, "book")
	if err != nil {
		t.Fatal(err)
	}
	items, err := s.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if it == created {
			return
		}
	}
	t.Fatalf("item %+v not found in %+v", created, items)
}

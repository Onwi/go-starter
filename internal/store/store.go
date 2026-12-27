// Package store implements api.Store with Ent and Postgres.
package store

import (
	"context"
	"database/sql"
	"fmt"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver

	"go-starter/ent"
	"go-starter/ent/item"
	"go-starter/internal/api"
)

type Store struct {
	db     *sql.DB
	client *ent.Client
}

var _ api.Store = (*Store)(nil)

// Open connects to Postgres and creates any missing tables.
func Open(ctx context.Context, url string) (*Store, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	// Auto-migration is handy while learning. For real data, switch to
	// versioned migrations.
	if err := client.Schema.Create(ctx); err != nil {
		client.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Store{db: db, client: client}, nil
}

func (s *Store) Close() error { return s.client.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func (s *Store) CreateItem(ctx context.Context, name string) (api.Item, error) {
	row, err := s.client.Item.Create().SetName(name).Save(ctx)
	if err != nil {
		return api.Item{}, err
	}
	return api.Item{ID: row.ID, Name: row.Name}, nil
}

func (s *Store) ListItems(ctx context.Context) ([]api.Item, error) {
	rows, err := s.client.Item.Query().Order(ent.Asc(item.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]api.Item, 0, len(rows))
	for _, row := range rows {
		out = append(out, api.Item{ID: row.ID, Name: row.Name})
	}
	return out, nil
}

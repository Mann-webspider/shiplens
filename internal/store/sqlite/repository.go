package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Mann-webspider/shiplens/internal/core/event"
	"github.com/Mann-webspider/shiplens/internal/core/project"
)

// Repository stores canonical events in SQLite.
type Repository struct{ db *sql.DB }

// NewRepository returns a Repository backed by an already-migrated database.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

const eventColumns = `id, source, source_id, type, project_id, environment,
	occurred_at, ingested_at, actor, commit_sha, version, status, duration_ms,
	attributes, raw_ref`

// SaveEvent stores one event. Re-saving a fact already stored is a no-op, not
// an error: the ID is a hash of the source fact, so a conflict means we have
// seen this exact fact before.
func (r *Repository) SaveEvent(ctx context.Context, e event.Event) error {
	attrs, err := json.Marshal(e.Attributes)
	if err != nil {
		return fmt.Errorf("marshal attributes of %s: %w", e.ID, err)
	}
	_, err = r.db.ExecContext(ctx, `INSERT INTO events (`+eventColumns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO NOTHING`,
		string(e.ID), string(e.Source), e.SourceID, string(e.Type),
		string(e.ProjectID), e.Environment,
		e.OccurredAt.UnixNano(), e.IngestedAt.UnixNano(),
		e.Actor, e.CommitSHA, e.Version, string(e.Status), e.DurationMS,
		string(attrs), e.RawRef)
	if err != nil {
		return fmt.Errorf("save event %s: %w", e.ID, err)
	}
	return nil
}

// Events returns every stored event, oldest first.
func (r *Repository) Events(ctx context.Context) ([]event.Event, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+eventColumns+` FROM events ORDER BY occurred_at, id`)
	if err != nil {
		return nil, fmt.Errorf("query events: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []event.Event
	for rows.Next() {
		var (
			e                      event.Event
			id, source, typ        string
			projectID, status      string
			occurredAt, ingestedAt int64
			attrs                  string
		)
		if err := rows.Scan(&id, &source, &e.SourceID, &typ, &projectID,
			&e.Environment, &occurredAt, &ingestedAt, &e.Actor, &e.CommitSHA,
			&e.Version, &status, &e.DurationMS, &attrs, &e.RawRef); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		e.ID = event.ID(id)
		e.Source = event.Source(source)
		e.Type = event.Type(typ)
		e.ProjectID = project.ID(projectID)
		e.Status = event.Status(status)
		e.OccurredAt = time.Unix(0, occurredAt).UTC()
		e.IngestedAt = time.Unix(0, ingestedAt).UTC()
		if err := json.Unmarshal([]byte(attrs), &e.Attributes); err != nil {
			return nil, fmt.Errorf("unmarshal attributes of %s: %w", e.ID, err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

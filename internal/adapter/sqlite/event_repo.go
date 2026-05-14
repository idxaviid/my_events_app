package sqlite

import (
	"context"
	"database/sql"
	"time"

	domainevent "rest-api-in-gin/internal/domain/event"
)

type EventRepo struct {
	db *sql.DB
}

func NewEventRepo(db *sql.DB) *EventRepo {
	return &EventRepo{db: db}
}

func (r *EventRepo) Insert(event *domainevent.Event) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "INSERT INTO events (owner_id, name, description, date, location) VALUES ($1, $2, $3, $4, $5) RETURNING id"
	return r.db.QueryRowContext(ctx, query, event.OwnerID, event.Name, event.Description, event.Date, event.Location).Scan(&event.ID)
}

func (r *EventRepo) GetAll() ([]*domainevent.Event, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := r.db.QueryContext(ctx, "SELECT id, owner_id, name, description, date, location FROM events")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*domainevent.Event
	for rows.Next() {
		var event domainevent.Event
		if err := rows.Scan(&event.ID, &event.OwnerID, &event.Name, &event.Description, &event.Date, &event.Location); err != nil {
			return nil, err
		}
		events = append(events, &event)
	}
	return events, rows.Err()
}

func (r *EventRepo) Get(id int) (*domainevent.Event, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var event domainevent.Event
	err := r.db.QueryRowContext(ctx,
		"SELECT id, owner_id, name, description, date, location FROM events WHERE id = $1", id).
		Scan(&event.ID, &event.OwnerID, &event.Name, &event.Description, &event.Date, &event.Location)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &event, nil
}

func (r *EventRepo) Update(event *domainevent.Event) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := r.db.ExecContext(ctx,
		"UPDATE events SET name = $1, description = $2, date = $3, location = $4 WHERE id = $5",
		event.Name, event.Description, event.Date, event.Location, event.ID)
	return err
}

func (r *EventRepo) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := r.db.ExecContext(ctx, "DELETE FROM events WHERE id = $1", id)
	return err
}

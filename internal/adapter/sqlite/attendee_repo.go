package sqlite

import (
	"context"
	"database/sql"
	"time"

	domainattendee "rest-api-in-gin/internal/domain/attendee"
	domainevent "rest-api-in-gin/internal/domain/event"
	domainuser "rest-api-in-gin/internal/domain/user"
)

type AttendeeRepo struct {
	db *sql.DB
}

func NewAttendeeRepo(db *sql.DB) *AttendeeRepo {
	return &AttendeeRepo{db: db}
}

func (r *AttendeeRepo) Insert(a *domainattendee.Attendee) (*domainattendee.Attendee, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := r.db.QueryRowContext(ctx,
		`INSERT INTO attendees (event_id, user_id) VALUES ($1, $2) RETURNING id`,
		a.EventID, a.UserID).Scan(&a.ID)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *AttendeeRepo) GetByEventAndUser(eventID, userID int) (*domainattendee.Attendee, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var a domainattendee.Attendee
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, event_id FROM attendees WHERE event_id = $1 AND user_id = $2`,
		eventID, userID).Scan(&a.ID, &a.UserID, &a.EventID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *AttendeeRepo) GetUsersByEvent(eventID int) ([]*domainuser.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT u.id, u.name, u.email
		FROM users u
		JOIN attendees a ON u.id = a.user_id
		WHERE a.event_id = $1
	`
	rows, err := r.db.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domainuser.User
	for rows.Next() {
		var user domainuser.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}
	return users, rows.Err()
}

func (r *AttendeeRepo) GetEventsByUser(userID int) ([]*domainevent.Event, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT e.id, e.owner_id, e.name, e.description, e.date, e.location
		FROM events e
		JOIN attendees a ON e.id = a.event_id
		WHERE a.user_id = $1
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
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

func (r *AttendeeRepo) Delete(userID, eventID int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := r.db.ExecContext(ctx,
		`DELETE FROM attendees WHERE user_id = $1 AND event_id = $2`, userID, eventID)
	return err
}

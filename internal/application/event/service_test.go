package event_test

import (
	"errors"
	"testing"

	"rest-api-in-gin/internal/application"
	appevent "rest-api-in-gin/internal/application/event"
	domainevent "rest-api-in-gin/internal/domain/event"
	"rest-api-in-gin/internal/testutil"
)

var errDB = errors.New("db error")

func TestGetAll(t *testing.T) {
	events := []*domainevent.Event{{ID: 1, Name: "Go meetup"}}

	tests := []struct {
		name      string
		repo      *testutil.MockEventRepo
		wantCount int
		wantErr   error
	}{
		{
			name: "returns events on success",
			repo: &testutil.MockEventRepo{
				GetAllFn: func() ([]*domainevent.Event, error) { return events, nil },
			},
			wantCount: 1,
		},
		{
			name: "propagates repo error",
			repo: &testutil.MockEventRepo{
				GetAllFn: func() ([]*domainevent.Event, error) { return nil, errDB },
			},
			wantErr: errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := appevent.NewService(tt.repo)
			got, err := svc.GetAll()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetAll() error = %v, wantErr %v", err, tt.wantErr)
			}
			if len(got) != tt.wantCount {
				t.Errorf("GetAll() len = %d, want %d", len(got), tt.wantCount)
			}
		})
	}
}

func TestGet(t *testing.T) {
	event := &domainevent.Event{ID: 1, Name: "Go meetup"}

	tests := []struct {
		name      string
		repo      *testutil.MockEventRepo
		id        int
		wantEvent *domainevent.Event
		wantErr   error
	}{
		{
			name: "returns event on success",
			repo: &testutil.MockEventRepo{
				GetFn: func(int) (*domainevent.Event, error) { return event, nil },
			},
			id:        1,
			wantEvent: event,
		},
		{
			name: "returns ErrNotFound when event does not exist",
			repo: &testutil.MockEventRepo{
				GetFn: func(int) (*domainevent.Event, error) { return nil, nil },
			},
			id:      99,
			wantErr: application.ErrNotFound,
		},
		{
			name: "propagates repo error",
			repo: &testutil.MockEventRepo{
				GetFn: func(int) (*domainevent.Event, error) { return nil, errDB },
			},
			id:      1,
			wantErr: errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := appevent.NewService(tt.repo)
			got, err := svc.Get(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.wantEvent {
				t.Errorf("Get() = %v, want %v", got, tt.wantEvent)
			}
		})
	}
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name    string
		repo    *testutil.MockEventRepo
		wantErr error
	}{
		{
			name: "creates event successfully",
			repo: &testutil.MockEventRepo{
				InsertFn: func(e *domainevent.Event) error { e.ID = 1; return nil },
			},
		},
		{
			name: "propagates repo error",
			repo: &testutil.MockEventRepo{
				InsertFn: func(*domainevent.Event) error { return errDB },
			},
			wantErr: errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := appevent.NewService(tt.repo)
			got, err := svc.Create(1, "Go meetup", "A Go event", "2026-01-01", "Barcelona")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got.OwnerID != 1 {
				t.Errorf("Create() OwnerID = %d, want 1", got.OwnerID)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	ownerID := 1
	existingEvent := &domainevent.Event{ID: 1, OwnerID: ownerID, Name: "Old name"}

	tests := []struct {
		name             string
		repo             *testutil.MockEventRepo
		eventID          int
		requestingUserID int
		wantErr          error
		wantName         string
	}{
		{
			name: "updates event successfully",
			repo: &testutil.MockEventRepo{
				GetFn:    func(int) (*domainevent.Event, error) { return existingEvent, nil },
				UpdateFn: func(*domainevent.Event) error { return nil },
			},
			eventID:          1,
			requestingUserID: ownerID,
			wantName:         "New name",
		},
		{
			name: "returns ErrNotFound when event does not exist",
			repo: &testutil.MockEventRepo{
				GetFn: func(int) (*domainevent.Event, error) { return nil, nil },
			},
			eventID:          99,
			requestingUserID: ownerID,
			wantErr:          application.ErrNotFound,
		},
		{
			name: "propagates repo Get error",
			repo: &testutil.MockEventRepo{
				GetFn: func(int) (*domainevent.Event, error) { return nil, errDB },
			},
			eventID:          1,
			requestingUserID: ownerID,
			wantErr:          errDB,
		},
		{
			name: "returns ErrForbidden for wrong owner",
			repo: &testutil.MockEventRepo{
				GetFn: func(int) (*domainevent.Event, error) { return existingEvent, nil },
			},
			eventID:          1,
			requestingUserID: 999,
			wantErr:          application.ErrForbidden,
		},
		{
			name: "propagates repo Update error",
			repo: &testutil.MockEventRepo{
				GetFn:    func(int) (*domainevent.Event, error) { return existingEvent, nil },
				UpdateFn: func(*domainevent.Event) error { return errDB },
			},
			eventID:          1,
			requestingUserID: ownerID,
			wantErr:          errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := appevent.NewService(tt.repo)
			got, err := svc.Update(tt.eventID, tt.requestingUserID, "New name", "New description here", "2026-02-01", "Madrid")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got.Name != "New name" {
				t.Errorf("Update() Name = %q, want %q", got.Name, "New name")
			}
		})
	}
}

func TestDelete(t *testing.T) {
	ownerID := 1
	existingEvent := &domainevent.Event{ID: 1, OwnerID: ownerID}

	tests := []struct {
		name             string
		repo             *testutil.MockEventRepo
		eventID          int
		requestingUserID int
		wantErr          error
	}{
		{
			name: "deletes event successfully",
			repo: &testutil.MockEventRepo{
				GetFn:    func(int) (*domainevent.Event, error) { return existingEvent, nil },
				DeleteFn: func(int) error { return nil },
			},
			eventID:          1,
			requestingUserID: ownerID,
		},
		{
			name: "returns ErrNotFound when event does not exist",
			repo: &testutil.MockEventRepo{
				GetFn: func(int) (*domainevent.Event, error) { return nil, nil },
			},
			eventID:          99,
			requestingUserID: ownerID,
			wantErr:          application.ErrNotFound,
		},
		{
			name: "propagates repo Get error",
			repo: &testutil.MockEventRepo{
				GetFn: func(int) (*domainevent.Event, error) { return nil, errDB },
			},
			eventID:          1,
			requestingUserID: ownerID,
			wantErr:          errDB,
		},
		{
			name: "returns ErrForbidden for wrong owner",
			repo: &testutil.MockEventRepo{
				GetFn: func(int) (*domainevent.Event, error) { return existingEvent, nil },
			},
			eventID:          1,
			requestingUserID: 999,
			wantErr:          application.ErrForbidden,
		},
		{
			name: "propagates repo Delete error",
			repo: &testutil.MockEventRepo{
				GetFn:    func(int) (*domainevent.Event, error) { return existingEvent, nil },
				DeleteFn: func(int) error { return errDB },
			},
			eventID:          1,
			requestingUserID: ownerID,
			wantErr:          errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := appevent.NewService(tt.repo)
			err := svc.Delete(tt.eventID, tt.requestingUserID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

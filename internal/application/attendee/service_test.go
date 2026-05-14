package attendee_test

import (
	"errors"
	"testing"

	"rest-api-in-gin/internal/application"
	appattendee "rest-api-in-gin/internal/application/attendee"
	domainattendee "rest-api-in-gin/internal/domain/attendee"
	domainevent "rest-api-in-gin/internal/domain/event"
	domainuser "rest-api-in-gin/internal/domain/user"
	"rest-api-in-gin/internal/testutil"
)

var errDB = errors.New("db error")

func newSvc(ar *testutil.MockAttendeeRepo, er *testutil.MockEventRepo, ur *testutil.MockUserRepo) *appattendee.Service {
	return appattendee.NewService(ar, er, ur)
}

func TestGetByEvent(t *testing.T) {
	users := []*domainuser.User{{ID: 1, Email: "a@b.com"}}

	tests := []struct {
		name      string
		repo      *testutil.MockAttendeeRepo
		wantCount int
		wantErr   error
	}{
		{
			name: "returns attendees on success",
			repo: &testutil.MockAttendeeRepo{
				GetUsersByEventFn: func(int) ([]*domainuser.User, error) { return users, nil },
			},
			wantCount: 1,
		},
		{
			name: "propagates repo error",
			repo: &testutil.MockAttendeeRepo{
				GetUsersByEventFn: func(int) ([]*domainuser.User, error) { return nil, errDB },
			},
			wantErr: errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newSvc(tt.repo, &testutil.MockEventRepo{}, &testutil.MockUserRepo{})
			got, err := svc.GetByEvent(1)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetByEvent() error = %v, wantErr %v", err, tt.wantErr)
			}
			if len(got) != tt.wantCount {
				t.Errorf("GetByEvent() len = %d, want %d", len(got), tt.wantCount)
			}
		})
	}
}

func TestGetEventsByUser(t *testing.T) {
	events := []*domainevent.Event{{ID: 1, Name: "Go meetup"}}

	tests := []struct {
		name      string
		repo      *testutil.MockAttendeeRepo
		wantCount int
		wantErr   error
	}{
		{
			name: "returns events on success",
			repo: &testutil.MockAttendeeRepo{
				GetEventsByUserFn: func(int) ([]*domainevent.Event, error) { return events, nil },
			},
			wantCount: 1,
		},
		{
			name: "propagates repo error",
			repo: &testutil.MockAttendeeRepo{
				GetEventsByUserFn: func(int) ([]*domainevent.Event, error) { return nil, errDB },
			},
			wantErr: errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newSvc(tt.repo, &testutil.MockEventRepo{}, &testutil.MockUserRepo{})
			got, err := svc.GetEventsByUser(1)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetEventsByUser() error = %v, wantErr %v", err, tt.wantErr)
			}
			if len(got) != tt.wantCount {
				t.Errorf("GetEventsByUser() len = %d, want %d", len(got), tt.wantCount)
			}
		})
	}
}

func TestAddAttendee(t *testing.T) {
	ownerID := 1
	event := &domainevent.Event{ID: 10, OwnerID: ownerID}
	user := &domainuser.User{ID: 2, Email: "b@b.com"}
	inserted := &domainattendee.Attendee{ID: 99, EventID: 10, UserID: 2}

	tests := []struct {
		name             string
		attendeeRepo     *testutil.MockAttendeeRepo
		eventRepo        *testutil.MockEventRepo
		userRepo         *testutil.MockUserRepo
		eventID          int
		userID           int
		requestingUserID int
		wantAttendee     *domainattendee.Attendee
		wantErr          error
	}{
		{
			name: "adds attendee successfully",
			attendeeRepo: &testutil.MockAttendeeRepo{
				GetByEventAndUserFn: func(int, int) (*domainattendee.Attendee, error) { return nil, nil },
				InsertFn:            func(*domainattendee.Attendee) (*domainattendee.Attendee, error) { return inserted, nil },
			},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return event, nil }},
			userRepo:         &testutil.MockUserRepo{GetFn: func(int) (*domainuser.User, error) { return user, nil }},
			eventID:          10,
			userID:           2,
			requestingUserID: ownerID,
			wantAttendee:     inserted,
		},
		{
			name:             "returns ErrNotFound when event does not exist",
			attendeeRepo:     &testutil.MockAttendeeRepo{},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return nil, nil }},
			userRepo:         &testutil.MockUserRepo{},
			eventID:          99,
			userID:           2,
			requestingUserID: ownerID,
			wantErr:          application.ErrNotFound,
		},
		{
			name:             "propagates event repo error",
			attendeeRepo:     &testutil.MockAttendeeRepo{},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return nil, errDB }},
			userRepo:         &testutil.MockUserRepo{},
			eventID:          10,
			userID:           2,
			requestingUserID: ownerID,
			wantErr:          errDB,
		},
		{
			name:             "returns ErrNotFound when user does not exist",
			attendeeRepo:     &testutil.MockAttendeeRepo{},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return event, nil }},
			userRepo:         &testutil.MockUserRepo{GetFn: func(int) (*domainuser.User, error) { return nil, nil }},
			eventID:          10,
			userID:           999,
			requestingUserID: ownerID,
			wantErr:          application.ErrNotFound,
		},
		{
			name:             "propagates user repo error",
			attendeeRepo:     &testutil.MockAttendeeRepo{},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return event, nil }},
			userRepo:         &testutil.MockUserRepo{GetFn: func(int) (*domainuser.User, error) { return nil, errDB }},
			eventID:          10,
			userID:           2,
			requestingUserID: ownerID,
			wantErr:          errDB,
		},
		{
			name:             "returns ErrForbidden for wrong owner",
			attendeeRepo:     &testutil.MockAttendeeRepo{},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return event, nil }},
			userRepo:         &testutil.MockUserRepo{GetFn: func(int) (*domainuser.User, error) { return user, nil }},
			eventID:          10,
			userID:           2,
			requestingUserID: 999,
			wantErr:          application.ErrForbidden,
		},
		{
			name: "returns ErrConflict when attendee already exists",
			attendeeRepo: &testutil.MockAttendeeRepo{
				GetByEventAndUserFn: func(int, int) (*domainattendee.Attendee, error) {
					return &domainattendee.Attendee{ID: 1}, nil
				},
			},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return event, nil }},
			userRepo:         &testutil.MockUserRepo{GetFn: func(int) (*domainuser.User, error) { return user, nil }},
			eventID:          10,
			userID:           2,
			requestingUserID: ownerID,
			wantErr:          application.ErrConflict,
		},
		{
			name: "propagates error checking existing attendee",
			attendeeRepo: &testutil.MockAttendeeRepo{
				GetByEventAndUserFn: func(int, int) (*domainattendee.Attendee, error) { return nil, errDB },
			},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return event, nil }},
			userRepo:         &testutil.MockUserRepo{GetFn: func(int) (*domainuser.User, error) { return user, nil }},
			eventID:          10,
			userID:           2,
			requestingUserID: ownerID,
			wantErr:          errDB,
		},
		{
			name: "propagates attendee insert error",
			attendeeRepo: &testutil.MockAttendeeRepo{
				GetByEventAndUserFn: func(int, int) (*domainattendee.Attendee, error) { return nil, nil },
				InsertFn:            func(*domainattendee.Attendee) (*domainattendee.Attendee, error) { return nil, errDB },
			},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return event, nil }},
			userRepo:         &testutil.MockUserRepo{GetFn: func(int) (*domainuser.User, error) { return user, nil }},
			eventID:          10,
			userID:           2,
			requestingUserID: ownerID,
			wantErr:          errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newSvc(tt.attendeeRepo, tt.eventRepo, tt.userRepo)
			got, err := svc.AddAttendee(tt.eventID, tt.userID, tt.requestingUserID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("AddAttendee() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.wantAttendee {
				t.Errorf("AddAttendee() = %v, want %v", got, tt.wantAttendee)
			}
		})
	}
}

func TestRemoveAttendee(t *testing.T) {
	ownerID := 1
	event := &domainevent.Event{ID: 10, OwnerID: ownerID}

	tests := []struct {
		name             string
		attendeeRepo     *testutil.MockAttendeeRepo
		eventRepo        *testutil.MockEventRepo
		eventID          int
		userID           int
		requestingUserID int
		wantErr          error
	}{
		{
			name: "removes attendee successfully",
			attendeeRepo: &testutil.MockAttendeeRepo{
				DeleteFn: func(int, int) error { return nil },
			},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return event, nil }},
			eventID:          10,
			userID:           2,
			requestingUserID: ownerID,
		},
		{
			name:             "returns ErrNotFound when event does not exist",
			attendeeRepo:     &testutil.MockAttendeeRepo{},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return nil, nil }},
			eventID:          99,
			userID:           2,
			requestingUserID: ownerID,
			wantErr:          application.ErrNotFound,
		},
		{
			name:             "propagates event repo error",
			attendeeRepo:     &testutil.MockAttendeeRepo{},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return nil, errDB }},
			eventID:          10,
			userID:           2,
			requestingUserID: ownerID,
			wantErr:          errDB,
		},
		{
			name:             "returns ErrForbidden for wrong owner",
			attendeeRepo:     &testutil.MockAttendeeRepo{},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return event, nil }},
			eventID:          10,
			userID:           2,
			requestingUserID: 999,
			wantErr:          application.ErrForbidden,
		},
		{
			name: "propagates attendee delete error",
			attendeeRepo: &testutil.MockAttendeeRepo{
				DeleteFn: func(int, int) error { return errDB },
			},
			eventRepo:        &testutil.MockEventRepo{GetFn: func(int) (*domainevent.Event, error) { return event, nil }},
			eventID:          10,
			userID:           2,
			requestingUserID: ownerID,
			wantErr:          errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newSvc(tt.attendeeRepo, tt.eventRepo, &testutil.MockUserRepo{})
			err := svc.RemoveAttendee(tt.eventID, tt.userID, tt.requestingUserID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("RemoveAttendee() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

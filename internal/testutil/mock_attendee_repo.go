package testutil

import (
	domainattendee "rest-api-in-gin/internal/domain/attendee"
	domainevent "rest-api-in-gin/internal/domain/event"
	domainuser "rest-api-in-gin/internal/domain/user"
)

type MockAttendeeRepo struct {
	InsertFn              func(*domainattendee.Attendee) (*domainattendee.Attendee, error)
	GetByEventAndUserFn   func(eventID, userID int) (*domainattendee.Attendee, error)
	GetUsersByEventFn     func(eventID int) ([]*domainuser.User, error)
	GetEventsByUserFn     func(userID int) ([]*domainevent.Event, error)
	DeleteFn              func(userID, eventID int) error
}

func (m *MockAttendeeRepo) Insert(a *domainattendee.Attendee) (*domainattendee.Attendee, error) {
	if m.InsertFn == nil {
		panic("MockAttendeeRepo.Insert called but InsertFn not set")
	}
	return m.InsertFn(a)
}

func (m *MockAttendeeRepo) GetByEventAndUser(eventID, userID int) (*domainattendee.Attendee, error) {
	if m.GetByEventAndUserFn == nil {
		panic("MockAttendeeRepo.GetByEventAndUser called but GetByEventAndUserFn not set")
	}
	return m.GetByEventAndUserFn(eventID, userID)
}

func (m *MockAttendeeRepo) GetUsersByEvent(eventID int) ([]*domainuser.User, error) {
	if m.GetUsersByEventFn == nil {
		panic("MockAttendeeRepo.GetUsersByEvent called but GetUsersByEventFn not set")
	}
	return m.GetUsersByEventFn(eventID)
}

func (m *MockAttendeeRepo) GetEventsByUser(userID int) ([]*domainevent.Event, error) {
	if m.GetEventsByUserFn == nil {
		panic("MockAttendeeRepo.GetEventsByUser called but GetEventsByUserFn not set")
	}
	return m.GetEventsByUserFn(userID)
}

func (m *MockAttendeeRepo) Delete(userID, eventID int) error {
	if m.DeleteFn == nil {
		panic("MockAttendeeRepo.Delete called but DeleteFn not set")
	}
	return m.DeleteFn(userID, eventID)
}

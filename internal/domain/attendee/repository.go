package attendee

import (
	"rest-api-in-gin/internal/domain/event"
	"rest-api-in-gin/internal/domain/user"
)

type Repository interface {
	Insert(a *Attendee) (*Attendee, error)
	GetByEventAndUser(eventID, userID int) (*Attendee, error)
	GetUsersByEvent(eventID int) ([]*user.User, error)
	GetEventsByUser(userID int) ([]*event.Event, error)
	Delete(userID, eventID int) error
}

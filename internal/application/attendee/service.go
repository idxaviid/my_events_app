package attendee

import (
	"rest-api-in-gin/internal/application"
	domainattendee "rest-api-in-gin/internal/domain/attendee"
	domainevent "rest-api-in-gin/internal/domain/event"
	domainuser "rest-api-in-gin/internal/domain/user"
)

type Service struct {
	repo      domainattendee.Repository
	eventRepo domainevent.Repository
	userRepo  domainuser.Repository
}

func NewService(repo domainattendee.Repository, eventRepo domainevent.Repository, userRepo domainuser.Repository) *Service {
	return &Service{repo: repo, eventRepo: eventRepo, userRepo: userRepo}
}

func (s *Service) GetByEvent(eventID int) ([]*domainuser.User, error) {
	return s.repo.GetUsersByEvent(eventID)
}

func (s *Service) GetEventsByUser(userID int) ([]*domainevent.Event, error) {
	return s.repo.GetEventsByUser(userID)
}

func (s *Service) AddAttendee(eventID, userID, requestingUserID int) (*domainattendee.Attendee, error) {
	event, err := s.eventRepo.Get(eventID)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, application.ErrNotFound
	}

	userToAdd, err := s.userRepo.Get(userID)
	if err != nil {
		return nil, err
	}
	if userToAdd == nil {
		return nil, application.ErrNotFound
	}

	if event.OwnerID != requestingUserID {
		return nil, application.ErrForbidden
	}

	existing, err := s.repo.GetByEventAndUser(eventID, userID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, application.ErrConflict
	}

	return s.repo.Insert(&domainattendee.Attendee{EventID: eventID, UserID: userID})
}

func (s *Service) RemoveAttendee(eventID, userID, requestingUserID int) error {
	event, err := s.eventRepo.Get(eventID)
	if err != nil {
		return err
	}
	if event == nil {
		return application.ErrNotFound
	}
	if event.OwnerID != requestingUserID {
		return application.ErrForbidden
	}
	return s.repo.Delete(userID, eventID)
}

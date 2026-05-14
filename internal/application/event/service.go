package event

import (
	"rest-api-in-gin/internal/application"
	domainevent "rest-api-in-gin/internal/domain/event"
)

type Service struct {
	repo domainevent.Repository
}

func NewService(repo domainevent.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAll() ([]*domainevent.Event, error) {
	return s.repo.GetAll()
}

func (s *Service) Get(id int) (*domainevent.Event, error) {
	event, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, application.ErrNotFound
	}
	return event, nil
}

func (s *Service) Create(ownerID int, name, description, date, location string) (*domainevent.Event, error) {
	event := &domainevent.Event{
		OwnerID:     ownerID,
		Name:        name,
		Description: description,
		Date:        date,
		Location:    location,
	}
	if err := s.repo.Insert(event); err != nil {
		return nil, err
	}
	return event, nil
}

func (s *Service) Update(id, requestingUserID int, name, description, date, location string) (*domainevent.Event, error) {
	event, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if event.OwnerID != requestingUserID {
		return nil, application.ErrForbidden
	}
	event.Name = name
	event.Description = description
	event.Date = date
	event.Location = location
	if err := s.repo.Update(event); err != nil {
		return nil, err
	}
	return event, nil
}

func (s *Service) Delete(id, requestingUserID int) error {
	event, err := s.Get(id)
	if err != nil {
		return err
	}
	if event.OwnerID != requestingUserID {
		return application.ErrForbidden
	}
	return s.repo.Delete(id)
}

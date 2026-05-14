package user

import (
	"rest-api-in-gin/internal/application"
	domainuser "rest-api-in-gin/internal/domain/user"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo     domainuser.Repository
	hashPass func([]byte, int) ([]byte, error)
}

// Option configura el Service.
type Option func(*Service)

// WithHashFunc inyecta una función de hash alternativa (útil en tests).
func WithHashFunc(fn func([]byte, int) ([]byte, error)) Option {
	return func(s *Service) { s.hashPass = fn }
}

func NewService(repo domainuser.Repository, opts ...Option) *Service {
	svc := &Service{
		repo:     repo,
		hashPass: bcrypt.GenerateFromPassword,
	}
	for _, o := range opts {
		o(svc)
	}
	return svc
}

func (s *Service) GetAll() ([]*domainuser.User, error) {
	return s.repo.GetAll()
}

func (s *Service) Get(id int) (*domainuser.User, error) {
	user, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, application.ErrNotFound
	}
	return user, nil
}

func (s *Service) GetByEmail(email string) (*domainuser.User, error) {
	user, err := s.repo.GetByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, application.ErrNotFound
	}
	return user, nil
}

func (s *Service) Register(email, password, name string) (*domainuser.User, error) {
	hashed, err := s.hashPass([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &domainuser.User{
		Email:    email,
		Password: string(hashed),
		Name:     name,
	}
	if err := s.repo.Insert(user); err != nil {
		return nil, err
	}
	return user, nil
}

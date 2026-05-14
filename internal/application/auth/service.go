package auth

import (
	"rest-api-in-gin/internal/application"
	appuser "rest-api-in-gin/internal/application/user"
	"time"

	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

type TokenResponse struct {
	Token  string `json:"token"`
	UserID int    `json:"userId"`
}

type Service struct {
	userService *appuser.Service
	jwtSecret   string
	signToken   func(*jwt.Token, interface{}) (string, error)
}

// Option configura el Service.
type Option func(*Service)

// WithTokenSigner inyecta una función de firma de token alternativa (útil en tests).
func WithTokenSigner(fn func(*jwt.Token, interface{}) (string, error)) Option {
	return func(s *Service) { s.signToken = fn }
}

func NewService(userService *appuser.Service, jwtSecret string, opts ...Option) *Service {
	svc := &Service{
		userService: userService,
		jwtSecret:   jwtSecret,
		signToken:   (*jwt.Token).SignedString,
	}
	for _, o := range opts {
		o(svc)
	}
	return svc
}

func (s *Service) Login(email, password string) (*TokenResponse, error) {
	user, err := s.userService.GetByEmail(email)
	if err != nil {
		return nil, application.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, application.ErrUnauthorized
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId": user.ID,
		"exp":    time.Now().Add(72 * time.Hour).Unix(),
	})

	tokenString, err := s.signToken(token, []byte(s.jwtSecret))
	if err != nil {
		return nil, err
	}

	return &TokenResponse{Token: tokenString, UserID: user.ID}, nil
}

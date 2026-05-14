package auth_test

import (
	"errors"
	"testing"

	"rest-api-in-gin/internal/application"
	appauth "rest-api-in-gin/internal/application/auth"
	appuser "rest-api-in-gin/internal/application/user"
	domainuser "rest-api-in-gin/internal/domain/user"
	"rest-api-in-gin/internal/testutil"

	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

func newAuthSvc(repo *testutil.MockUserRepo, opts ...appauth.Option) *appauth.Service {
	userSvc := appuser.NewService(repo)
	return appauth.NewService(userSvc, "test-secret", opts...)
}

func validHash(t *testing.T, password string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt.GenerateFromPassword: %v", err)
	}
	return string(h)
}

func TestLogin(t *testing.T) {
	const correctPassword = "validpass123"
	signErr := errors.New("sign error")

	tests := []struct {
		name     string
		repo     *testutil.MockUserRepo
		opts     []appauth.Option
		email    string
		password string
		wantErr  error
		wantID   int
	}{
		{
			name: "returns token on valid credentials",
			repo: &testutil.MockUserRepo{
				GetByEmailFn: func(email string) (*domainuser.User, error) {
					return &domainuser.User{ID: 1, Email: email, Password: validHash(t, correctPassword)}, nil
				},
			},
			email:    "a@b.com",
			password: correctPassword,
			wantID:   1,
		},
		{
			name: "returns ErrUnauthorized when user not found",
			repo: &testutil.MockUserRepo{
				GetByEmailFn: func(string) (*domainuser.User, error) { return nil, nil },
			},
			email:    "ghost@b.com",
			password: correctPassword,
			wantErr:  application.ErrUnauthorized,
		},
		{
			name: "returns ErrUnauthorized on user repo error",
			repo: &testutil.MockUserRepo{
				GetByEmailFn: func(string) (*domainuser.User, error) { return nil, errors.New("db error") },
			},
			email:    "a@b.com",
			password: correctPassword,
			wantErr:  application.ErrUnauthorized,
		},
		{
			name: "returns ErrUnauthorized for wrong password",
			repo: &testutil.MockUserRepo{
				GetByEmailFn: func(email string) (*domainuser.User, error) {
					return &domainuser.User{ID: 1, Email: email, Password: validHash(t, "differentpass")}, nil
				},
			},
			email:    "a@b.com",
			password: "wrongpassword",
			wantErr:  application.ErrUnauthorized,
		},
		{
			name: "propagates token sign error",
			repo: &testutil.MockUserRepo{
				GetByEmailFn: func(email string) (*domainuser.User, error) {
					return &domainuser.User{ID: 1, Email: email, Password: validHash(t, correctPassword)}, nil
				},
			},
			opts: []appauth.Option{
				appauth.WithTokenSigner(func(*jwt.Token, interface{}) (string, error) {
					return "", signErr
				}),
			},
			email:    "a@b.com",
			password: correctPassword,
			wantErr:  signErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newAuthSvc(tt.repo, tt.opts...)
			resp, err := svc.Login(tt.email, tt.password)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Login() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil {
				if resp == nil {
					t.Fatal("Login() returned nil response on success")
				}
				if resp.Token == "" {
					t.Error("Login() returned empty token")
				}
				if resp.UserID != tt.wantID {
					t.Errorf("Login() UserID = %d, want %d", resp.UserID, tt.wantID)
				}
			}
		})
	}
}

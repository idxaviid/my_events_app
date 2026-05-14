package user_test

import (
	"errors"
	"testing"

	"rest-api-in-gin/internal/application"
	appuser "rest-api-in-gin/internal/application/user"
	domainuser "rest-api-in-gin/internal/domain/user"
	"rest-api-in-gin/internal/testutil"
)

var errDB = errors.New("db error")

func TestGetAll(t *testing.T) {
	users := []*domainuser.User{{ID: 1, Email: "a@b.com", Name: "Alice"}}

	tests := []struct {
		name      string
		repo      *testutil.MockUserRepo
		wantCount int
		wantErr   error
	}{
		{
			name: "returns users on success",
			repo: &testutil.MockUserRepo{
				GetAllFn: func() ([]*domainuser.User, error) { return users, nil },
			},
			wantCount: 1,
		},
		{
			name: "propagates repo error",
			repo: &testutil.MockUserRepo{
				GetAllFn: func() ([]*domainuser.User, error) { return nil, errDB },
			},
			wantErr: errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := appuser.NewService(tt.repo)
			got, err := svc.GetAll()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetAll() error = %v, wantErr %v", err, tt.wantErr)
			}
			if len(got) != tt.wantCount {
				t.Errorf("GetAll() returned %d users, want %d", len(got), tt.wantCount)
			}
		})
	}
}

func TestGet(t *testing.T) {
	user := &domainuser.User{ID: 1, Email: "a@b.com"}

	tests := []struct {
		name     string
		repo     *testutil.MockUserRepo
		id       int
		wantUser *domainuser.User
		wantErr  error
	}{
		{
			name: "returns user on success",
			repo: &testutil.MockUserRepo{
				GetFn: func(int) (*domainuser.User, error) { return user, nil },
			},
			id:       1,
			wantUser: user,
		},
		{
			name: "returns ErrNotFound when user does not exist",
			repo: &testutil.MockUserRepo{
				GetFn: func(int) (*domainuser.User, error) { return nil, nil },
			},
			id:      99,
			wantErr: application.ErrNotFound,
		},
		{
			name: "propagates repo error",
			repo: &testutil.MockUserRepo{
				GetFn: func(int) (*domainuser.User, error) { return nil, errDB },
			},
			id:      1,
			wantErr: errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := appuser.NewService(tt.repo)
			got, err := svc.Get(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.wantUser {
				t.Errorf("Get() = %v, want %v", got, tt.wantUser)
			}
		})
	}
}

func TestGetByEmail(t *testing.T) {
	user := &domainuser.User{ID: 1, Email: "a@b.com"}

	tests := []struct {
		name     string
		repo     *testutil.MockUserRepo
		email    string
		wantUser *domainuser.User
		wantErr  error
	}{
		{
			name: "returns user on success",
			repo: &testutil.MockUserRepo{
				GetByEmailFn: func(string) (*domainuser.User, error) { return user, nil },
			},
			email:    "a@b.com",
			wantUser: user,
		},
		{
			name: "returns ErrNotFound when user does not exist",
			repo: &testutil.MockUserRepo{
				GetByEmailFn: func(string) (*domainuser.User, error) { return nil, nil },
			},
			email:   "nope@b.com",
			wantErr: application.ErrNotFound,
		},
		{
			name: "propagates repo error",
			repo: &testutil.MockUserRepo{
				GetByEmailFn: func(string) (*domainuser.User, error) { return nil, errDB },
			},
			email:   "a@b.com",
			wantErr: errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := appuser.NewService(tt.repo)
			got, err := svc.GetByEmail(tt.email)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetByEmail() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.wantUser {
				t.Errorf("GetByEmail() = %v, want %v", got, tt.wantUser)
			}
		})
	}
}

func TestRegister(t *testing.T) {
	hashErr := errors.New("hash error")

	tests := []struct {
		name     string
		repo     *testutil.MockUserRepo
		hashFunc func([]byte, int) ([]byte, error)
		email    string
		wantErr  error
		wantName string
	}{
		{
			name: "creates user with hashed password",
			repo: &testutil.MockUserRepo{
				InsertFn: func(u *domainuser.User) error { u.ID = 1; return nil },
			},
			email:    "a@b.com",
			wantName: "Alice",
		},
		{
			name: "propagates hash error",
			repo: &testutil.MockUserRepo{},
			hashFunc: func([]byte, int) ([]byte, error) {
				return nil, hashErr
			},
			email:   "a@b.com",
			wantErr: hashErr,
		},
		{
			name: "propagates insert error",
			repo: &testutil.MockUserRepo{
				InsertFn: func(*domainuser.User) error { return errDB },
			},
			email:   "a@b.com",
			wantErr: errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := []appuser.Option{}
			if tt.hashFunc != nil {
				opts = append(opts, appuser.WithHashFunc(tt.hashFunc))
			}
			svc := appuser.NewService(tt.repo, opts...)

			got, err := svc.Register(tt.email, "password123", "Alice")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Register() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got.Name != "Alice" {
				t.Errorf("Register() Name = %q, want %q", got.Name, "Alice")
			}
		})
	}
}

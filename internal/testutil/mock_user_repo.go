package testutil

import domainuser "rest-api-in-gin/internal/domain/user"

type MockUserRepo struct {
	InsertFn     func(*domainuser.User) error
	GetFn        func(int) (*domainuser.User, error)
	GetByEmailFn func(string) (*domainuser.User, error)
	GetAllFn     func() ([]*domainuser.User, error)
}

func (m *MockUserRepo) Insert(u *domainuser.User) error {
	if m.InsertFn == nil {
		panic("MockUserRepo.Insert called but InsertFn not set")
	}
	return m.InsertFn(u)
}

func (m *MockUserRepo) Get(id int) (*domainuser.User, error) {
	if m.GetFn == nil {
		panic("MockUserRepo.Get called but GetFn not set")
	}
	return m.GetFn(id)
}

func (m *MockUserRepo) GetByEmail(email string) (*domainuser.User, error) {
	if m.GetByEmailFn == nil {
		panic("MockUserRepo.GetByEmail called but GetByEmailFn not set")
	}
	return m.GetByEmailFn(email)
}

func (m *MockUserRepo) GetAll() ([]*domainuser.User, error) {
	if m.GetAllFn == nil {
		panic("MockUserRepo.GetAll called but GetAllFn not set")
	}
	return m.GetAllFn()
}

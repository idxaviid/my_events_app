package testutil

import domainevent "rest-api-in-gin/internal/domain/event"

type MockEventRepo struct {
	InsertFn func(*domainevent.Event) error
	GetFn    func(int) (*domainevent.Event, error)
	GetAllFn func() ([]*domainevent.Event, error)
	UpdateFn func(*domainevent.Event) error
	DeleteFn func(int) error
}

func (m *MockEventRepo) Insert(e *domainevent.Event) error {
	if m.InsertFn == nil {
		panic("MockEventRepo.Insert called but InsertFn not set")
	}
	return m.InsertFn(e)
}

func (m *MockEventRepo) Get(id int) (*domainevent.Event, error) {
	if m.GetFn == nil {
		panic("MockEventRepo.Get called but GetFn not set")
	}
	return m.GetFn(id)
}

func (m *MockEventRepo) GetAll() ([]*domainevent.Event, error) {
	if m.GetAllFn == nil {
		panic("MockEventRepo.GetAll called but GetAllFn not set")
	}
	return m.GetAllFn()
}

func (m *MockEventRepo) Update(e *domainevent.Event) error {
	if m.UpdateFn == nil {
		panic("MockEventRepo.Update called but UpdateFn not set")
	}
	return m.UpdateFn(e)
}

func (m *MockEventRepo) Delete(id int) error {
	if m.DeleteFn == nil {
		panic("MockEventRepo.Delete called but DeleteFn not set")
	}
	return m.DeleteFn(id)
}

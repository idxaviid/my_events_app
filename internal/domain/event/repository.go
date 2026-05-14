package event

type Repository interface {
	Insert(event *Event) error
	Get(id int) (*Event, error)
	GetAll() ([]*Event, error)
	Update(event *Event) error
	Delete(id int) error
}

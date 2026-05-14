package user

type Repository interface {
	Insert(user *User) error
	Get(id int) (*User, error)
	GetByEmail(email string) (*User, error)
	GetAll() ([]*User, error)
}

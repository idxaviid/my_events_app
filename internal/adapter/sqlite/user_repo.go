package sqlite

import (
	"context"
	"database/sql"
	"time"

	domainuser "rest-api-in-gin/internal/domain/user"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Insert(user *domainuser.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	stmt := `INSERT INTO users (email, password, name) VALUES ($1, $2, $3) RETURNING id`
	return r.db.QueryRowContext(ctx, stmt, user.Email, user.Password, user.Name).Scan(&user.ID)
}

func (r *UserRepo) getUser(query string, args ...interface{}) (*domainuser.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var user domainuser.User
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&user.ID, &user.Email, &user.Name, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) Get(id int) (*domainuser.User, error) {
	return r.getUser(`SELECT id, email, name, password FROM users WHERE id = $1`, id)
}

func (r *UserRepo) GetByEmail(email string) (*domainuser.User, error) {
	return r.getUser(`SELECT id, email, name, password FROM users WHERE email = $1`, email)
}

func (r *UserRepo) GetAll() ([]*domainuser.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := r.db.QueryContext(ctx, "SELECT id, email, name, password FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domainuser.User
	for rows.Next() {
		var user domainuser.User
		if err := rows.Scan(&user.ID, &user.Email, &user.Name, &user.Password); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}
	return users, rows.Err()
}

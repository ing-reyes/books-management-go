package store

import (
	"books/internal/model"
	"database/sql"
	"errors"
)

type UserStore interface {
	GetAll() ([]*model.User, error)
	GetByID(id int) (*model.User, error)
	GetByEmail(email string) (*model.User, error)
	Create(user *model.User) (*model.User, error)
	Update(id int, user *model.User) (*model.User, error)
	Delete(id int) error
}

type userStore struct {
	db *sql.DB
}

func NewUser(db *sql.DB) UserStore {
	return &userStore{db: db}
}

func (s *userStore) GetAll() ([]*model.User, error) {
	q := `SELECT * FROM users`
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		u := model.User{}
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Password); err != nil {
			return nil, err
		}

		users = append(users, &u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (s *userStore) GetByID(id int) (*model.User, error) {
	q := `SELECT * FROM users WHERE id = ?`
	user := model.User{}

	err := s.db.QueryRow(q, id).Scan(&user.ID, &user.Username, &user.Email, &user.Password)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *userStore) GetByEmail(email string) (*model.User, error) {
	q := `SELECT * FROM users WHERE email = ?`
	user := model.User{}

	err := s.db.QueryRow(q, email).Scan(&user.ID, &user.Username, &user.Email, &user.Password)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *userStore) Create(user *model.User) (*model.User, error) {
	var exists int
	err := s.db.QueryRow(`SELECT 1 FROM users WHERE email = ?`, user.Email).Scan(&exists)
	if err == nil {
		return nil, errors.New("Correo no disponible")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	q := `INSERT INTO users (username, email, password) VALUES (?, ?, ?)`
	resp, err := s.db.Exec(q, user.Username, user.Email, user.Password)
	if err != nil {
		return nil, err
	}

	id, err := resp.LastInsertId()
	if err != nil {
		return nil, err
	}

	user.ID = int(id)

	return user, nil
}

func (s *userStore) Update(id int, user *model.User) (*model.User, error) {
	var exists int
	err := s.db.QueryRow(`SELECT 1 FROM users WHERE email = ? AND id <> ?`, user.Email, id).Scan(&exists)
	if err == nil {
		return nil, errors.New("Correo no disponible")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	q := `UPDATE users SET username = ?, email = ?, password = ? WHERE id = ?`

	_, err = s.db.Exec(q, user.Username, user.Email, user.Password, id)
	if err != nil {
		return nil, err
	}

	user.ID = int(id)

	return user, nil
}

func (s *userStore) Delete(id int) error {
	q := `DELETE FROM users WHERE id = ?`

	_, err := s.db.Exec(q, id)
	if err != nil {
		return err
	}

	return nil
}

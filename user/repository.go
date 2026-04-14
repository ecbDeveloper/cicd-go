package user

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
)

var ErrUserNotFound = errors.New("User Not Found")

type PostgresRepository struct {
	DBConn *sql.DB
}

func NewUserRepository(dbConn *sql.DB) UserRepository {
	return &PostgresRepository{
		DBConn: dbConn,
	}
}

func (r *PostgresRepository) GetAll() ([]User, error) {
	var users []User

	rows, err := r.DBConn.Query("SELECT name, email FROM users;")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch users from db: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("failed to close rows: %v", err)
		}
	}()

	for rows.Next() {
		var user User
		if err := rows.Scan(&user.Name, &user.Email); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("err founded on rows: %w", err)
	}

	return users, nil
}

func (r *PostgresRepository) GetByID(id int) (*User, error) {
	var user User

	err := r.DBConn.QueryRow("SELECT id, name, email FROM users WHERE id = $1;", id).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to fetch user %d from db: %w", id, err)
	}
	return &user, nil
}

func (r *PostgresRepository) Create(u User) (*User, error) {
	var user User

	err := r.DBConn.QueryRow(
		"INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id, name, email;",
		u.Name, u.Email,
	).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	return &user, nil
}

func (r *PostgresRepository) Update(id int, u User) (*User, error) {
	var user User

	err := r.DBConn.QueryRow(
		"UPDATE users SET name = $1, email = $2 WHERE id = $3 RETURNING id, name, email;",
		u.Name, u.Email, id,
	).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to update user %d: %w", id, err)
	}
	return &user, nil
}

func (r *PostgresRepository) Delete(id int) error {
	res, err := r.DBConn.Exec("DELETE FROM users WHERE id = $1;", id)
	if err != nil {
		return fmt.Errorf("failed to delete user %d: %w", id, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}

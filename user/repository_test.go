package user

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/lib/pq"
)

func setupDB(t *testing.T) *sql.DB {
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		t.Skip("Skipping PostgresRepository tests because TEST_DB_URL is not set")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("Failed to open db: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			email VARCHAR(255) NOT NULL
		);
	`)
	if err != nil {
		t.Fatalf("Failed to setup test table: %v", err)
	}

	if _, err := db.Exec("TRUNCATE TABLE users;"); err != nil {
		t.Error("failed to exec users table clear")
	}

	return db
}

func TestPostgresRepository_CreateAndGet(t *testing.T) {
	db := setupDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close db: %v", err)
		}
	}()

	repo := NewUserRepository(db)

	u := User{Name: "DB Tester", Email: "db@test.com"}

	createdUser, err := repo.Create(u)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}
	if createdUser.ID == 0 {
		t.Error("Expected valid ID, got 0")
	}

	fetchedUser, err := repo.GetByID(createdUser.ID)
	if err != nil {
		t.Fatalf("Failed to get user by id: %v", err)
	}
	if fetchedUser.Name != "DB Tester" {
		t.Errorf("Expected name %s, got %s", "DB Tester", fetchedUser.Name)
	}
}

func TestPostgresRepository_UpdateAndDelete(t *testing.T) {
	db := setupDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close db: %v", err)
		}
	}()

	repo := NewUserRepository(db)

	u := User{Name: "To Update", Email: "toupdate@test.com"}
	created, _ := repo.Create(u)

	u.Name = "Updated Name"
	updated, err := repo.Update(created.ID, u)
	if err != nil {
		t.Fatalf("Failed to update: %v", err)
	}
	if updated.Name != "Updated Name" {
		t.Errorf("Expected updated name 'Updated Name', got '%s'", updated.Name)
	}

	err = repo.Delete(created.ID)
	if err != nil {
		t.Fatalf("Failed to delete user: %v", err)
	}

	_, err = repo.GetByID(created.ID)
	if err != ErrUserNotFound {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

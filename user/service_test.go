package user

import (
	"errors"
	"testing"
)

type mockUserRepository struct {
	users []User
	err   error
}

func (m *mockUserRepository) GetAll() ([]User, error) {
	return m.users, m.err
}

func (m *mockUserRepository) GetByID(id int) (*User, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, u := range m.users {
		if u.ID == id {
			return &u, nil
		}
	}
	return nil, ErrUserNotFound
}

func (m *mockUserRepository) Create(u User) (*User, error) {
	if m.err != nil {
		return nil, m.err
	}
	u.ID = len(m.users) + 1
	m.users = append(m.users, u)
	return &u, nil
}

func (m *mockUserRepository) Update(id int, u User) (*User, error) {
	if m.err != nil {
		return nil, m.err
	}
	for i, user := range m.users {
		if user.ID == id {
			m.users[i].Name = u.Name
			m.users[i].Email = u.Email
			updatedUser := m.users[i]
			return &updatedUser, nil
		}
	}
	return nil, ErrUserNotFound
}

func (m *mockUserRepository) Delete(id int) error {
	if m.err != nil {
		return m.err
	}
	for i, user := range m.users {
		if user.ID == id {
			m.users = append(m.users[:i], m.users[i+1:]...)
			return nil
		}
	}
	return ErrUserNotFound
}

func TestUserService_GetUser(t *testing.T) {
	mockRepo := &mockUserRepository{
		users: []User{{ID: 1, Name: "Tester", Email: "test@test.com"}},
	}
	service := NewUserService(mockRepo)

	tests := []struct {
		name    string
		id      int
		wantVal *User
		wantErr error
	}{
		{"Found", 1, &User{ID: 1, Name: "Tester", Email: "test@test.com"}, nil},
		{"Not Found", 2, nil, ErrUserNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.GetUser(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("GetUser() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != nil && tt.wantVal != nil {
				if got.ID != tt.wantVal.ID || got.Name != tt.wantVal.Name || got.Email != tt.wantVal.Email {
					t.Errorf("GetUser() = %v, want %v", got, tt.wantVal)
				}
			} else if got != tt.wantVal {
				t.Errorf("GetUser() = %v, want %v", got, tt.wantVal)
			}
		})
	}
}

func TestUserService_CreateUser(t *testing.T) {
	mockRepo := &mockUserRepository{}
	service := NewUserService(mockRepo)

	u := User{Name: "New User", Email: "new@test.com"}
	got, err := service.CreateUser(u)

	if err != nil {
		t.Fatalf("CreateUser() unexpected error: %v", err)
	}
	if got.ID == 0 || got.Name != u.Name || got.Email != u.Email {
		t.Errorf("CreateUser() = %v, want correctly populated user", got)
	}
}

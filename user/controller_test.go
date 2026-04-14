package user

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUserController_GetUser(t *testing.T) {
	mockRepo := &mockUserRepository{
		users: []User{{ID: 1, Name: "Controller Test", Email: "c@test.com"}},
	}
	service := NewUserService(mockRepo)
	controller := NewUserController(service)

	t.Run("Success", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/users/1", nil)
		rr := httptest.NewRecorder()

		controller.GetUser(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var u User
		if err := json.NewDecoder(rr.Body).Decode(&u); err != nil {
			t.Fatalf("could not decode response body: %v", err)
		}
		if u.ID != 1 || u.Name != "Controller Test" {
			t.Errorf("handler returned unexpected body: got %+v", u)
		}
	})

	t.Run("NotFound", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/users/999", nil)
		rr := httptest.NewRecorder()

		controller.GetUser(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})
}

func TestUserController_CreateUser(t *testing.T) {
	mockRepo := &mockUserRepository{}
	service := NewUserService(mockRepo)
	controller := NewUserController(service)

	t.Run("Create Success", func(t *testing.T) {
		reqBody := []byte(`{"name":"New Controller User", "email":"new_c@test.com"}`)
		req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(reqBody))
		rr := httptest.NewRecorder()

		controller.CreateUser(rr, req)

		if status := rr.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		var u User
		if err := json.NewDecoder(rr.Body).Decode(&u); err != nil {
			t.Errorf("failed to decode request body: %v", err)
		}

		if u.ID == 0 || u.Name != "New Controller User" {
			t.Errorf("handler returned unexpected body: got %+v", u)
		}
	})
}

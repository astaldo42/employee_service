package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/astaldo42/employee_service/internal/models"
)

type fakeStore struct {
	items []models.Employee
}

func (f *fakeStore) CreateEmployee(ctx context.Context, e models.Employee) (models.Employee, error) {
	e.ID = int64(len(f.items) + 1)
	f.items = append(f.items, e)
	return e, nil
}

func (f *fakeStore) ListEmployees(ctx context.Context) ([]models.Employee, error) {
	return f.items, nil
}

func TestCreateAndListEmployees(t *testing.T) {
	fs := &fakeStore{}
	h := NewRouter(fs)

	// Create
	body, _ := json.Marshal(map[string]string{"full_name": "John Doe", "phone": "+123", "city": "NY"})
	req := httptest.NewRequest(http.MethodPost, "/employees/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", res.Code)
	}

	// List
	res2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/employees/", nil)
	h.ServeHTTP(res2, req2)
	if res2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", res2.Code)
	}
	var got []models.Employee
	if err := json.Unmarshal(res2.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(got) != 1 || got[0].FullName != "John Doe" {
		t.Fatalf("unexpected list: %+v", got)
	}
}

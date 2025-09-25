package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/lib/pq"

	"github.com/astaldo42/employee_service/internal/models"
)

func TestRepositoryCRUD(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`DROP TABLE IF EXISTS employees`); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE employees (id SERIAL PRIMARY KEY, full_name TEXT NOT NULL, phone TEXT NOT NULL, city TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	repo := NewEmployeeRepository(db)
	created, err := repo.CreateEmployee(context.Background(), models.Employee{FullName: "Alice", Phone: "+1", City: "LA"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("expected id set")
	}

	list, err := repo.ListEmployees(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].FullName != "Alice" {
		t.Fatalf("unexpected list: %+v", list)
	}
}

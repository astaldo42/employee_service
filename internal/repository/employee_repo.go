package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/astaldo42/employee_service/internal/models"
)

type EmployeeStore interface {
	CreateEmployee(ctx context.Context, e models.Employee) (models.Employee, error)
	ListEmployees(ctx context.Context) ([]models.Employee, error)
}

type EmployeeRepository struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) *EmployeeRepository {
	return &EmployeeRepository{db: db}
}

func (r *EmployeeRepository) CreateEmployee(ctx context.Context, e models.Employee) (models.Employee, error) {
	if e.FullName == "" || e.Phone == "" || e.City == "" {
		return models.Employee{}, errors.New("missing required fields")
	}
	var id int64
	var createdAt time.Time
	query := `INSERT INTO employees (full_name, phone, city) VALUES ($1, $2, $3) RETURNING id, created_at`
	if err := r.db.QueryRowContext(ctx, query, e.FullName, e.Phone, e.City).Scan(&id, &createdAt); err != nil {
		return models.Employee{}, err
	}
	e.ID = id
	e.CreatedAt = createdAt
	return e, nil
}

func (r *EmployeeRepository) ListEmployees(ctx context.Context) ([]models.Employee, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, full_name, phone, city, created_at FROM employees ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Employee
	for rows.Next() {
		var e models.Employee
		if err := rows.Scan(&e.ID, &e.FullName, &e.Phone, &e.City, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

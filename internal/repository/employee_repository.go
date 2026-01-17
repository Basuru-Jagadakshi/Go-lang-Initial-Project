// internal/repository/employee_repository.go
package repository

import (
    "employee-backend-go/internal/model"
    "gorm.io/gorm"
)

type EmployeeRepository interface {
    Create(emp *model.Employee) error
    GetAll() ([]model.Employee, error)
    GetByID(id int64) (*model.Employee, error)
    Update(emp *model.Employee) error
    Delete(id int64) error
}

type employeeRepository struct {
    db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
    return &employeeRepository{db: db}
}

func (r *employeeRepository) Create(emp *model.Employee) error {
    return r.db.Create(emp).Error
}

func (r *employeeRepository) GetAll() ([]model.Employee, error) {
    var employees []model.Employee
    err := r.db.Find(&employees).Error
    return employees, err
}

func (r *employeeRepository) GetByID(id int64) (*model.Employee, error) {
    var emp model.Employee
    err := r.db.First(&emp, id).Error
    if err != nil {
        return nil, err
    }
    return &emp, nil
}

func (r *employeeRepository) Update(emp *model.Employee) error {
    return r.db.Save(emp).Error
}

func (r *employeeRepository) Delete(id int64) error {
    return r.db.Delete(&model.Employee{}, id).Error
}

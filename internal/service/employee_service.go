package service

import (
    "employee-backend-go/internal/model"
    "employee-backend-go/internal/repository"
)

type EmployeeService interface {
    Create(emp *model.Employee) error
    GetAll() ([]model.Employee, error)
    GetByID(id int64) (*model.Employee, error)
    Update(emp *model.Employee) error
    Delete(id int64) error
}

type employeeService struct {
    repo repository.EmployeeRepository
}

func NewEmployeeService(repo repository.EmployeeRepository) EmployeeService {
    return &employeeService{repo: repo}
}

func (s *employeeService) Create(emp *model.Employee) error {
    return s.repo.Create(emp)
}

func (s *employeeService) GetAll() ([]model.Employee, error) {
    return s.repo.GetAll()
}

func (s *employeeService) GetByID(id int64) (*model.Employee, error) {
    return s.repo.GetByID(id)
}

func (s *employeeService) Update(emp *model.Employee) error {
    return s.repo.Update(emp)
}

func (s *employeeService) Delete(id int64) error {
    return s.repo.Delete(id)
}

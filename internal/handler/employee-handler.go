package handler

import (
    "encoding/json"
    "net/http"
    "strconv"

    "employee-backend-go/internal/model"
    "employee-backend-go/internal/service"
    "github.com/gorilla/mux"
)

type EmployeeHandler struct {
    service service.EmployeeService
}

func NewEmployeeHandler(s service.EmployeeService) *EmployeeHandler {
    return &EmployeeHandler{service: s}
}

func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
    var emp model.Employee
    if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    if err := h.service.Create(&emp); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(emp)
}

func (h *EmployeeHandler) GetAll(w http.ResponseWriter, r *http.Request) {
    employees, err := h.service.GetAll()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(employees)
}

func (h *EmployeeHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    idStr := mux.Vars(r)["id"]
    id, _ := strconv.ParseInt(idStr, 10, 64)
    emp, err := h.service.GetByID(id)
    if err != nil {
        http.Error(w, err.Error(), http.StatusNotFound)
        return
    }
    json.NewEncoder(w).Encode(emp)
}

func (h *EmployeeHandler) Update(w http.ResponseWriter, r *http.Request) {
    idStr := mux.Vars(r)["id"]
    id, _ := strconv.ParseInt(idStr, 10, 64)

    var emp model.Employee
    if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    emp.ID = id

    if err := h.service.Update(&emp); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(emp)
}

func (h *EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request) {
    idStr := mux.Vars(r)["id"]
    id, _ := strconv.ParseInt(idStr, 10, 64)

    if err := h.service.Delete(id); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}

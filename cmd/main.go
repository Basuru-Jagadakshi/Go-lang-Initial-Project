// cmd/main.go
package main

import (
    "employee-backend-go/internal/handler"
    "employee-backend-go/internal/repository"
    "employee-backend-go/internal/service"
	"employee-backend-go/internal/model"
    "log"
    "net/http"

    "github.com/gorilla/mux"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

func main() {
    dsn := "root:password@tcp(127.0.0.1:3306)/employeedb?charset=utf8mb4&parseTime=True&loc=Local"
    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("Failed to connect to DB:", err)
    }

    // Auto migrate the table
    db.AutoMigrate(&model.Employee{}) // or &model.Employee{}

    // Setup layers
    repo := repository.NewEmployeeRepository(db)
    svc := service.NewEmployeeService(repo)
    h := handler.NewEmployeeHandler(svc)

    // Router
    r := mux.NewRouter()
    r.HandleFunc("/employees", h.Create).Methods("POST")
    r.HandleFunc("/employees", h.GetAll).Methods("GET")
    r.HandleFunc("/employees/{id}", h.GetByID).Methods("GET")
    r.HandleFunc("/employees/{id}", h.Update).Methods("PUT")
    r.HandleFunc("/employees/{id}", h.Delete).Methods("DELETE")

    log.Println("Server started at :8080")
    http.ListenAndServe(":8080", r)
}

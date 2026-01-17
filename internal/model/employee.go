package model

type Employee struct{
	ID         int64  `json:"id" gorm:"primaryKey;autoIncrement"`
    Name       string `json:"name"`
    Email      string `json:"email"`
    Phone      string `json:"phone"`
    Department string `json:"department"`
}
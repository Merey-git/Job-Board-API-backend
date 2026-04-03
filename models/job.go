package models

type Job struct {
	ID         uint     `json:"id" gorm:"primaryKey"`
	Title      string   `json:"title"`
	Salary     float64  `json:"salary"`
	CompanyID  uint     `json:"company_id"`
	Company    Company  `json:"company" gorm:"foreignKey:CompanyID"`
	CategoryID uint     `json:"category_id"`
	Category   Category `json:"category" gorm:"foreignKey:CategoryID"`
}

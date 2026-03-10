package models

import (
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email    string `gorm:"unique;not null" json:"email"`
	Password string `gorm:"not null" json:"-"` // El "-" oculta el campo en respuestas JSON

	Projects []Project `gorm:"foreignKey:OwnerID" json:"owned_projects"`
	Shared   []Project `gorm:"many2many:project_members;" json:"shared_projects"`
}

// Hook de GORM: Se ejecuta antes de crear el usuario en la DB
func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

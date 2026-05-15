package models

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

type Employee struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	DepartmentID uint       `gorm:"not null;index" json:"department_id"`
	FullName     string     `gorm:"type:varchar(200);not null" json:"full_name"`
	Position     string     `gorm:"type:varchar(200);not null" json:"position"`
	HiredAt      *time.Time `gorm:"type:date" json:"hired_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"-"`

	Department Department `gorm:"foreignKey:DepartmentID;references:ID" json:"-"`
}

func (e *Employee) BeforeCreate(tx *gorm.DB) error {
	if e.FullName == "" || e.Position == "" {
		return gorm.ErrInvalidData
	}
	e.FullName = trimString(e.FullName, 200)
	e.Position = trimString(e.Position, 200)
	return nil
}

func (e *Employee) BeforeUpdate(tx *gorm.DB) error {
	if e.FullName != "" {
		e.FullName = trimString(e.FullName, 200)
	}
	if e.Position != "" {
		e.Position = trimString(e.Position, 200)
	}
	return nil
}

func trimString(s string, maxLen int) string {
	trimmed := strings.TrimSpace(s)
	if len(trimmed) > maxLen {
		return trimmed[:maxLen]
	}
	return trimmed
}

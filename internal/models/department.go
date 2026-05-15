package models

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

type Department struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Name      string    `gorm:"type:varchar(200);not null; index:idx_name_per_parent" json:"name"`
	ParentID  *uint     `gorm:"index" json:"parent_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`

	Parent    *Department  `gorm:"foreignkey:ParentID;references:ID" json:"-"`
	Children  []Department `gorm:"foreignkey:ParentID" json:"children,omitempty"`
	Employees []Employee   `gorm:"foreignkey:DepartmentID" json:"employees,omitempty"`
}

func (d *Department) BeforeCreate(tx *gorm.DB) error {
	if d.Name == "" {
		return gorm.ErrInvalidData
	}
	d.Name = trimAndValidateName(d.Name)
	return nil
}

func (d *Department) BeforeUpdate(tx *gorm.DB) error {
	if d.Name != "" {
		d.Name = trimAndValidateName(d.Name)
	}
	return nil
}

func trimAndValidateName(name string) string {
	trimmed := strings.TrimSpace(name)
	if len(trimmed) > 200 {
		return trimmed[:200]
	}
	return trimmed
}

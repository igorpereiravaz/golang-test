package domain

import (
	"errors"

	"github.com/google/uuid"
)

type CollaboratorRequest struct {
	Name         string    `json:"name" binding:"required"`
	CPF          string    `json:"cpf" binding:"required"`
	RG           *string   `json:"rg,omitempty"`
	DepartmentID uuid.UUID `json:"department_id" binding:"required"`
}

type CollaboratorResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	CPF          string    `json:"cpf"`
	RG           string    `json:"rg"`
	DepartmentID uuid.UUID `json:"department_id"`
	ManagerName  string    `json:"manager_name"`
}

type CollaboratorFilter struct {
	Name         string
	Cpf          string
	Rg           string
	DepartmentID uuid.UUID
	Page         int
	PageSize     int
}

var ErrDuplicateKey = errors.New("cpf or rg already exists")
var ErrCollaboratorNotFound = errors.New("collaborator not found")
var ErrSystemWithoutTempManager = errors.New("system without temp manager configured")

type Collaborator struct {
	ID           uuid.UUID   `gorm:"type:uuid;primaryKey" json:"id"`
	Name         string      `gorm:"not null" json:"name" validate:"required"`
	CPF          string      `gorm:"type:varchar(11);unique;not null" json:"cpf" validate:"len=11,required"`
	RG           *string     `gorm:"type:varchar(15);unique" json:"rg,omitempty" validate:"omitempty,min=5,max=15"`
	DepartmentID uuid.UUID   `gorm:"type:uuid;not null" json:"department_id" validate:"required"`
	Department   *Department `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
}

func (Collaborator) TableName() string {
	return "collaborator"
}

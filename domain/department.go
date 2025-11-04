package domain

import (
	"errors"

	"github.com/google/uuid"
)

type Department struct {
	ID                 uuid.UUID     `gorm:"type:uuid;primaryKey" json:"id"`
	Name               string        `gorm:"not null" json:"name"`
	ManagerID          *uuid.UUID    `gorm:"type:uuid" json:"manager_id,omitempty"`
	Manager            *Collaborator `gorm:"foreignKey:ManagerID" json:"manager,omitempty"`
	ParentDepartmentID *uuid.UUID    `gorm:"type:uuid" json:"parent_department_id,omitempty"`
	ParentDepartment   *Department   `gorm:"foreignKey:ParentDepartmentID" json:"parent_department,omitempty"`
	SubDepartments     []Department  `gorm:"foreignKey:ParentDepartmentID" json:"subdepartments,omitempty"`
}

type DepartmentRequest struct {
	Name               string     `json:"name" binding:"required"`
	ManagerID          *uuid.UUID `json:"manager_id,omitempty"`
	ParentDepartmentID *uuid.UUID `json:"parent_department_id,omitempty"`
}

type DepartmentFilter struct {
	Name               string `json:"name,omitempty"`
	ManagerName        string `json:"manager_name,omitempty"`
	ParentDepartmentID string `json:"parent_department_id,omitempty"`
	Page               int    `json:"page,omitempty"`
	PageSize           int    `json:"page_size,omitempty"`
}

var ErrHierarchyCycle = errors.New("department hierarchy cycle detected")
var ErrDepartmentNotFound = errors.New("department not found")
var ErrCollaboratorNotDepartmentMember = errors.New("collaborator is not a member of the department")
var ErrDepartmentWithCollaborators = errors.New("cannot delete department with collaborators")
var ErrDepartmentWithParents = errors.New("cannot delete department with subdepartments")

func (Department) TableName() string {
	return "department"
}

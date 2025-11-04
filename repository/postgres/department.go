package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/igorpereiravaz/golang-test/domain"
	"gorm.io/gorm"
)

type DepartmentRepository interface {
	Create(ctx context.Context, department *domain.Department) error
	GetByID(ctx context.Context, id string) (*domain.Department, error)
	GetByManagerID(ctx context.Context, managerID uuid.UUID) (*domain.Department, error)
	Update(ctx context.Context, department *domain.Department) error
	Delete(ctx context.Context, id string) error
	SetTempManager(ctx context.Context, tempManagerID uuid.UUID, departmentID uuid.UUID) (*domain.Department, error)
}

type DepartmentRepositoryImpl struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) *DepartmentRepositoryImpl {
	return &DepartmentRepositoryImpl{db: db}
}

func (r *DepartmentRepositoryImpl) Create(ctx context.Context, department *domain.Department) error {
	return r.db.Create(department).Error
}

func (r *DepartmentRepositoryImpl) GetByID(ctx context.Context, id uuid.UUID) (*domain.Department, error) {
	var department domain.Department
	if err := r.db.Preload("Manager").First(&department, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &department, nil
}

func (r *DepartmentRepositoryImpl) GetDepartmentTree(ctx context.Context, rootID uuid.UUID) ([]domain.Department, error) {
	var departments []domain.Department
	err := r.db.Raw(`
        WITH RECURSIVE department_tree AS (
            SELECT id, name, manager_id, parent_department_id
            FROM department
            WHERE id = ?
            UNION ALL
            SELECT d.id, d.name, d.manager_id, d.parent_department_id
            FROM department d
            INNER JOIN department_tree dt ON d.parent_department_id = dt.id
        )
        SELECT * FROM department_tree
    `, rootID).Scan(&departments).Error
	return departments, err
}

func (r *DepartmentRepositoryImpl) GetByManagerID(ctx context.Context, managerID uuid.UUID) ([]domain.Department, error) {
	var departments []domain.Department
	if err := r.db.Find(&departments, "manager_id = ?", managerID).Error; err != nil {
		return nil, err
	}
	return departments, nil
}
func (r *DepartmentRepositoryImpl) Update(department *domain.Department) error {
	return r.db.Save(department).Error
}

func (r *DepartmentRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&domain.Department{}, "id = ?", id).Error
}

func (r *DepartmentRepositoryImpl) ListDepartments(ctx context.Context, filter *domain.DepartmentFilter) ([]domain.Department, error) {
	var departments []domain.Department
	query := r.db.Model(&domain.Department{})
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}
	if filter.ManagerName != "" {
		query = query.Where("manager_id IN (SELECT id FROM collaborator WHERE name ILIKE ?)", "%"+filter.ManagerName+"%")
	}
	if filter.ParentDepartmentID != "" {
		query = query.Where("parent_department_id = ?", filter.ParentDepartmentID)
	}
	if filter.Page > 0 && filter.PageSize > 0 {
		query = query.Offset((filter.Page - 1) * filter.PageSize).Limit(filter.PageSize)
	}
	if err := query.Preload("Manager").Find(&departments).Error; err != nil {
		return nil, err
	}
	return departments, nil
}

func (r *DepartmentRepositoryImpl) SetTempManager(ctx context.Context, tempManagerID uuid.UUID, departmentID uuid.UUID) (*domain.Department, error) {
	var department domain.Department
	if err := r.db.First(&department, "id = ?", departmentID).Error; err != nil {
		return nil, err
	}

	department.ManagerID = &tempManagerID
	if err := r.db.Save(&department).Error; err != nil {
		return nil, err
	}
	return &department, nil
}

package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/igorpereiravaz/golang-test/config"
	"github.com/igorpereiravaz/golang-test/domain"
	"gorm.io/gorm"
)

var tempManagerID = config.GetString("TEMP_MANAGER_ID")
var parsedTempManagerID, _ = uuid.Parse(tempManagerID)

type CollaboratorRepository interface {
	Create(ctx context.Context, collaborator *domain.Collaborator) error
	GetByID(ctx context.Context, id string) (*domain.Collaborator, error)
	Update(ctx context.Context, collaborator *domain.Collaborator) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter domain.CollaboratorFilter) ([]domain.Collaborator, int64, error)
	GetQuantityOfCollaborators(ctx context.Context, departmentID uuid.UUID) (int64, error)
}

type CollaboratorRepositoryImpl struct {
	db *gorm.DB
}

func NewCollaboratorRepository(db *gorm.DB) *CollaboratorRepositoryImpl {
	return &CollaboratorRepositoryImpl{db: db}
}

func (r *CollaboratorRepositoryImpl) Create(ctx context.Context, collaborator *domain.Collaborator) error {
	return r.db.Create(collaborator).Error
}

func (r *CollaboratorRepositoryImpl) GetByID(ctx context.Context, id uuid.UUID) (*domain.Collaborator, error) {
	var collaborator domain.Collaborator
	err := r.db.
		Preload("Department").
		Preload("Department.Manager").
		First(&collaborator, "id = ?", id).
		Where("id != ?", parsedTempManagerID).Error
	if err != nil {
		return nil, err
	}
	return &collaborator, nil
}

func (r *CollaboratorRepositoryImpl) GetManagerFromCollaboratorByDepartmentId(ctx context.Context, departmentID uuid.UUID) (domain.Collaborator, error) {
	var manager domain.Collaborator
	if err := r.db.Joins("JOIN department ON collaborator.id = department.manager_id").
		Where("department.id = ?", departmentID).
		Where("id != ?", parsedTempManagerID).
		First(&manager).Error; err != nil {
		return domain.Collaborator{}, err
	}
	return manager, nil
}

func (r *CollaboratorRepositoryImpl) Update(ctx context.Context, collaborator *domain.Collaborator) error {
	return r.db.Save(collaborator).Error
}

func (r *CollaboratorRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.Delete(&domain.Collaborator{}, "id = ?", id).Error
}

func (r *CollaboratorRepositoryImpl) List(ctx context.Context, filter domain.CollaboratorFilter) ([]domain.Collaborator, int64, error) {
	var collaborators []domain.Collaborator
	var total int64

	query := r.db.Model(&domain.Collaborator{}).
		Where("id != ?", parsedTempManagerID)

	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}
	if filter.Cpf != "" {
		query = query.Where("cpf = ?", filter.Cpf)
	}
	if filter.Rg != "" {
		query = query.Where("rg = ?", filter.Rg)
	}
	if filter.DepartmentID != (uuid.Nil) {
		query = query.Where("department_id = ?", filter.DepartmentID)
	}

	query.Count(&total)

	if filter.PageSize > 0 {
		offset := (filter.Page - 1) * filter.PageSize
		query = query.Offset(offset).Limit(filter.PageSize)
	}

	err := query.Preload("Department").Find(&collaborators).Error
	return collaborators, total, err
}

func (r *CollaboratorRepositoryImpl) GetQuantityOfCollaborators(ctx context.Context, departmentID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&domain.Collaborator{}).
		Where("department_id = ?", departmentID).
		Where("id != ?", parsedTempManagerID).
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

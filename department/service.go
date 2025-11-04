package department

import (
	"errors"

	"context"

	"github.com/google/uuid"
	"github.com/igorpereiravaz/golang-test/config"
	"github.com/igorpereiravaz/golang-test/domain"
	"github.com/igorpereiravaz/golang-test/pkg/logger"
	"github.com/igorpereiravaz/golang-test/repository/postgres"
	"gorm.io/gorm"
)

type DepartmentService interface {
	CreateDepartment(ctx context.Context, department *domain.Department) (uuid.UUID, error)
	GetDepartmentByID(ctx context.Context, id uuid.UUID) (*domain.Department, []domain.Department, error)
	UpdateDepartment(ctx context.Context, department *domain.Department) error
	DeleteDepartment(ctx context.Context, id uuid.UUID) error
	ListDepartments(ctx context.Context, filter *domain.DepartmentFilter) ([]domain.Department, error)
	HasHierarchyCycle(ctx context.Context, departmentID uuid.UUID, parentID *uuid.UUID) (bool, error)
}

type service struct {
	collaboratorRepository postgres.CollaboratorRepositoryImpl
	departmentRepository   postgres.DepartmentRepositoryImpl
}

func NewDepartmentService(collaboratorRepo postgres.CollaboratorRepositoryImpl, departmentRepo postgres.DepartmentRepositoryImpl) DepartmentService {
	return &service{
		collaboratorRepository: collaboratorRepo,
		departmentRepository:   departmentRepo,
	}
}

func (s *service) CreateDepartment(ctx context.Context, department *domain.Department) (uuid.UUID, error) {
	tempMangerId := config.GetString("TEMP_MANAGER_ID")
	parsedTempManagerID, err := uuid.Parse(tempMangerId)
	if err != nil {
		logger.Logger.Errorf("Error parsing TEMP_MANAGER_ID: %v", err)
		return uuid.Nil, err
	}

	department.ID = uuid.New()

	if department.ParentDepartmentID != nil && department.ID == *department.ParentDepartmentID {
		return uuid.Nil, domain.ErrHierarchyCycle
	}

	if department.ParentDepartmentID != nil {
		_, err := s.departmentRepository.GetByID(ctx, *department.ParentDepartmentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				logger.Logger.Errorf("Error fetching department by ID: %v", err)
				return uuid.Nil, domain.ErrDepartmentNotFound
			}
			logger.Logger.Errorf("Error fetching department by ID: %v", err)
			return uuid.Nil, err
		}
		return uuid.Nil, domain.ErrHierarchyCycle
	}

	logger.Logger.Infof("Setting fallback temp manager for new department ID: %v", department.ID)
	err = s.departmentRepository.Create(ctx, &domain.Department{
		ID:                 department.ID,
		Name:               department.Name,
		ManagerID:          &parsedTempManagerID,
		ParentDepartmentID: department.ParentDepartmentID,
	})
	if err != nil {
		logger.Logger.Errorf("Error creating department: %v", err)
		return uuid.Nil, err
	}

	return department.ID, nil

}

func (s *service) GetDepartmentByID(ctx context.Context, id uuid.UUID) (*domain.Department, []domain.Department, error) {
	tempManagerID := config.GetString("TEMP_MANAGER_ID")
	parsedTempManagerID, _ := uuid.Parse(tempManagerID)

	dept, err := s.departmentRepository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Logger.Errorf("Error fetching department by ID: %v", err)
			return nil, nil, domain.ErrDepartmentNotFound
		}
		logger.Logger.Errorf("Error fetching department by ID: %v", err)
		return nil, nil, err
	}

	if dept.ManagerID != nil && *dept.ManagerID == parsedTempManagerID {
		dept.Manager = nil
	}

	tree, err := s.departmentRepository.GetDepartmentTree(ctx, id)
	if err != nil {
		logger.Logger.Errorf("Error fetching department tree: %v", err)
		return nil, nil, err
	}

	var subdepartments []domain.Department
	for _, d := range tree {
		if d.ID != id {
			subdepartments = append(subdepartments, d)
		}
	}

	return dept, subdepartments, nil
}

func (s *service) UpdateDepartment(ctx context.Context, department *domain.Department) error {
	_, err := s.departmentRepository.GetByID(ctx, department.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Logger.Errorf("Error fetching department by ID: %v", err)
			return domain.ErrDepartmentNotFound
		}
		logger.Logger.Errorf("Error fetching department by ID: %v", err)
		return err
	}

	if department.ManagerID != nil {
		collab, err := s.collaboratorRepository.GetByID(ctx, *department.ManagerID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				logger.Logger.Errorf("Error fetching collaborator by ID: %v", err)
				return domain.ErrCollaboratorNotFound
			}
			logger.Logger.Errorf("Error fetching collaborator by ID: %v", err)
			return err
		}
		if collab.DepartmentID != department.ID {
			logger.Logger.Errorf("Collaborator is not a member of the department")
			return domain.ErrCollaboratorNotDepartmentMember
		}
	}

	if department.ParentDepartmentID != nil {
		parentDept, err := s.departmentRepository.GetByID(ctx, *department.ParentDepartmentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				logger.Logger.Errorf("Error fetching parent department by ID: %v", err)
				return domain.ErrDepartmentNotFound
			}
			return err
		}
		if parentDept.ID == department.ID {
			return domain.ErrHierarchyCycle
		}
		hasCycle, err := s.HasHierarchyCycle(ctx, department.ID, department.ParentDepartmentID)
		if err != nil {
			logger.Logger.Errorf("Error checking for hierarchy cycle: %v", err)
			return err
		}
		if hasCycle {
			return domain.ErrHierarchyCycle
		}
	}

	err = s.departmentRepository.Update(department)
	if err != nil {
		logger.Logger.Errorf("Error updating department: %v", err)
		return err
	}
	return nil
}

func (s *service) DeleteDepartment(ctx context.Context, id uuid.UUID) error {
	_, err := s.departmentRepository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Logger.Errorf("Error fetching department by ID: %v", err)
			return domain.ErrDepartmentNotFound
		}
		logger.Logger.Errorf("Error fetching department by ID: %v", err)
		return err
	}

	quantityCollaboratorByDepartment, err := s.collaboratorRepository.GetQuantityOfCollaborators(ctx, id)
	if err != nil {
		logger.Logger.Errorf("Error fetching quantity of collaborators by department ID: %v", err)
		return err
	}

	if quantityCollaboratorByDepartment > 0 {
		return domain.ErrDepartmentWithCollaborators
	}
	subdepartments, err := s.departmentRepository.GetDepartmentTree(ctx, id)
	if err != nil {
		logger.Logger.Errorf("Error fetching department tree: %v", err)
		return err
	}
	if len(subdepartments) > 1 {
		return domain.ErrDepartmentWithParents
	}

	err = s.departmentRepository.Delete(id)
	if err != nil {
		logger.Logger.Errorf("Error deleting department: %v", err)
		return err
	}

	return nil
}

func (s *service) ListDepartments(ctx context.Context, filter *domain.DepartmentFilter) ([]domain.Department, error) {
	departments, err := s.departmentRepository.ListDepartments(ctx, filter)
	if err != nil {
		logger.Logger.Errorf("Error listing departments: %v", err)
		return nil, err
	}
	return departments, nil
}

func (s *service) HasHierarchyCycle(ctx context.Context, departmentID uuid.UUID, parentID *uuid.UUID) (bool, error) {
	currentID := parentID
	for currentID != nil {
		if *currentID == departmentID {
			return true, nil
		}
		dept, err := s.departmentRepository.GetByID(ctx, *currentID)
		if err != nil {
			logger.Logger.Errorf("Error fetching department by ID: %v", err)
			return false, err
		}
		currentID = dept.ParentDepartmentID
	}
	return false, nil
}

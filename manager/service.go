package manager

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/igorpereiravaz/golang-test/domain"
	"github.com/igorpereiravaz/golang-test/pkg/logger"
	"github.com/igorpereiravaz/golang-test/repository/postgres"
	"gorm.io/gorm"
)

type ManagerService interface {
	GetCollaboratorsByManagerID(ctx context.Context, managerID uuid.UUID) ([]domain.Collaborator, error)
}

type service struct {
	collaboratorRepository postgres.CollaboratorRepositoryImpl
	departmentRepository   postgres.DepartmentRepositoryImpl
}

func NewManagerService(collaboratorRepository postgres.CollaboratorRepositoryImpl, departmentRepository postgres.DepartmentRepositoryImpl) ManagerService {
	return &service{
		collaboratorRepository: collaboratorRepository,
		departmentRepository:   departmentRepository,
	}
}

func (s *service) GetCollaboratorsByManagerID(ctx context.Context, managerID uuid.UUID) ([]domain.Collaborator, error) {
	_, err := s.collaboratorRepository.GetByID(ctx, managerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Logger.Errorf("Error fetching collaborator by ID: %v", err)
			return nil, domain.ErrCollaboratorNotFound
		}
		return nil, err
	}

	managerDepartments, err := s.departmentRepository.GetByManagerID(ctx, managerID)
	if err != nil {
		logger.Logger.Errorf("Error fetching departments by manager ID: %v", err)
		return nil, err
	}

	var collaborators []domain.Collaborator
	visitedDepartments := make(map[uuid.UUID]bool)

	for _, dept := range managerDepartments {
		tree, err := s.departmentRepository.GetDepartmentTree(ctx, dept.ID)
		if err != nil {
			logger.Logger.Errorf("Error fetching department tree: %v", err)
			return nil, err
		}
		for _, subDept := range tree {
			if visitedDepartments[subDept.ID] {
				continue
			}
			visitedDepartments[subDept.ID] = true

			collabs, _, err := s.collaboratorRepository.List(ctx, domain.CollaboratorFilter{
				DepartmentID: subDept.ID,
			})
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				logger.Logger.Errorf("Error fetching collaborators by department ID: %v", err)
				return nil, err
			}
			collaborators = append(collaborators, collabs...)
		}
	}
	return collaborators, nil
}

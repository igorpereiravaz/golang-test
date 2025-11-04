package collaborator

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/igorpereiravaz/golang-test/config"
	"github.com/igorpereiravaz/golang-test/domain"
	"github.com/igorpereiravaz/golang-test/pkg/logger"
	"github.com/igorpereiravaz/golang-test/repository/postgres"
	"gorm.io/gorm"
)

type CollaboratorService interface {
	CreateCollaborator(ctx context.Context, collaborator domain.Collaborator) (uuid.UUID, error)
	GetCollaboratorByID(ctx context.Context, id uuid.UUID) (domain.Collaborator, error)
	UpdateCollaborator(ctx context.Context, collaborator domain.Collaborator) error
	DeleteCollaborator(ctx context.Context, id uuid.UUID) error
	ListCollaborators(ctx context.Context, filter domain.CollaboratorFilter) ([]domain.Collaborator, int64, error)
}

type service struct {
	collaboratorRepository postgres.CollaboratorRepositoryImpl
	departmentRepository   postgres.DepartmentRepositoryImpl
}

func NewCollaboratorService(collaboratorRepo postgres.CollaboratorRepositoryImpl, departmentRepo postgres.DepartmentRepositoryImpl) CollaboratorService {
	return &service{
		collaboratorRepository: collaboratorRepo,
		departmentRepository:   departmentRepo,
	}
}

func (s *service) CreateCollaborator(ctx context.Context, collaborator domain.Collaborator) (uuid.UUID, error) {

	_, err := s.departmentRepository.GetByID(ctx, collaborator.DepartmentID)
	if err != nil {
		logger.Logger.Errorf("Error fetching department by ID: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return uuid.Nil, domain.ErrDepartmentNotFound
		}
		return uuid.Nil, err
	}

	collaborator.ID = uuid.New()
	err = s.collaboratorRepository.Create(ctx, &collaborator)

	if err != nil {
		logger.Logger.Errorf("Error creating collaborator: %v", err)
		if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(err.Error(), "duplicate key") {
			return uuid.Nil, domain.ErrDuplicateKey
		}
		return uuid.Nil, err
	}
	return collaborator.ID, nil
}

func (s *service) GetCollaboratorByID(ctx context.Context, id uuid.UUID) (domain.Collaborator, error) {
	tempManagerID := config.GetString("TEMP_MANAGER_ID")
	parsedTempManagerID, _ := uuid.Parse(tempManagerID)

	collab, err := s.collaboratorRepository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Logger.Errorf("Error fetching collaborator by ID: %v", err)
			return domain.Collaborator{}, domain.ErrCollaboratorNotFound
		}
		logger.Logger.Errorf("Error fetching collaborator by ID: %v", err)
		return domain.Collaborator{}, err
	}

	if *collab.Department.ManagerID == parsedTempManagerID {
		collab.Department.Manager = &domain.Collaborator{}
	}

	return *collab, nil
}

func (s *service) UpdateCollaborator(ctx context.Context, collaborator domain.Collaborator) error {
	_, err := s.collaboratorRepository.GetByID(ctx, collaborator.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Logger.Errorf("Error fetching collaborator by ID: %v", err)
			return domain.ErrCollaboratorNotFound
		}
		logger.Logger.Errorf("Error fetching collaborator by ID: %v", err)
		return err
	}

	_, err = s.departmentRepository.GetByID(ctx, collaborator.DepartmentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Logger.Errorf("Error fetching department by ID: %v", err)
			return domain.ErrDepartmentNotFound
		}
		logger.Logger.Errorf("Error fetching department by ID: %v", err)
		return err
	}

	err = s.collaboratorRepository.Update(ctx, &collaborator)
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(err.Error(), "duplicate key") {
			logger.Logger.Errorf("Error updating collaborator: %v", err)
			return domain.ErrDuplicateKey
		}
		logger.Logger.Errorf("Error updating collaborator: %v", err)
		return err
	}
	return nil
}

func (s *service) DeleteCollaborator(ctx context.Context, id uuid.UUID) error {
	_, err := s.collaboratorRepository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Logger.Errorf("Error fetching collaborator by ID: %v", err)
			return domain.ErrCollaboratorNotFound
		}
		logger.Logger.Errorf("Error fetching collaborator by ID: %v", err)
		return err
	}
	logger.Logger.Infof("Setting fallback temp manager for collaborator ID: %v", id)
	err = s.setFallBackTempManagerOnDelete(ctx, id)
	if err != nil {
		logger.Logger.Errorf("Error setting fallback temp manager on delete: %v", err)
		return err
	}

	err = s.collaboratorRepository.Delete(ctx, id)
	if err != nil {
		logger.Logger.Errorf("Error deleting collaborator: %v", err)
		return err
	}

	return nil
}

func (s *service) setFallBackTempManagerOnDelete(ctx context.Context, collaboratorID uuid.UUID) error {
	tempManagerId := config.GetString("TEMP_MANAGER_ID")
	parsedTempManagerID, err := uuid.Parse(tempManagerId)
	if err != nil {
		logger.Logger.Errorf("Error parsing TEMP_MANAGER_ID: %v", err)
		return domain.ErrSystemWithoutTempManager
	}

	departmentManagerByCollaborator, err := s.departmentRepository.GetByManagerID(ctx, collaboratorID)
	if err != nil {
		logger.Logger.Errorf("Error fetching departments by manager ID: %v", err)
		return err
	}

	if len(departmentManagerByCollaborator) > 0 {
		for _, dept := range departmentManagerByCollaborator {
			_, err = s.departmentRepository.SetTempManager(ctx, dept.ID, parsedTempManagerID)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *service) ListCollaborators(ctx context.Context, filter domain.CollaboratorFilter) ([]domain.Collaborator, int64, error) {
	collaborators, total, err := s.collaboratorRepository.List(ctx, filter)
	if err != nil {
		logger.Logger.Errorf("Error listing collaborators: %v", err)
		return nil, 0, err
	}
	return collaborators, total, nil
}

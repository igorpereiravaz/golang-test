package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/igorpereiravaz/golang-test/collaborator"
	"github.com/igorpereiravaz/golang-test/department"
	"github.com/igorpereiravaz/golang-test/domain"
	"github.com/igorpereiravaz/golang-test/utils"
)

type CollaboratorHandler struct {
	collaboratorService collaborator.CollaboratorService
	departmentService   department.DepartmentService
}

func NewCollaboratorHandler(collaboratorService collaborator.CollaboratorService, departmentService department.DepartmentService) *CollaboratorHandler {
	return &CollaboratorHandler{
		collaboratorService: collaboratorService,
		departmentService:   departmentService,
	}
}

// CreateCollaboratorHandler godoc
// @Summary Create a new collaborator
// @Description Create a new collaborator with the provided information
// @Tags collaborators
// @Accept json
// @Produce json
// @Param collaborator body domain.CollaboratorRequest true "Collaborator to create"
// @Success 201 {object} map[string]string "Collaborator created successfully"
// @Failure 400 {object} map[string]string "Invalid request payload"
// @Failure 404 {object} map[string]string "Department not found"
// @Failure 409 {object} map[string]string "CPF or RG already exists"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /collaborators [post]
func (h *CollaboratorHandler) CreateCollaboratorHandler(c *gin.Context) {
	ctx := c.Request.Context()
	var validate = validator.New()

	var req domain.Collaborator
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := validate.Struct(req); err != nil {
		c.JSON(422, gin.H{"error": err.Error()})
		return
	}

	if !utils.IsValidCPF(req.CPF) {
		c.JSON(422, gin.H{"error": "Key: 'Collaborator.CPF' Error:Invalid CPF"})
		return
	}

	_, err := h.collaboratorService.CreateCollaborator(ctx, req)
	if err != nil {
		if err == domain.ErrDuplicateKey {
			c.JSON(409, gin.H{"error": "Key: 'Collaborator.CPF' Error: CPF or RG already exists"})
			return
		}
		if err == domain.ErrDepartmentNotFound {
			c.JSON(404, gin.H{"error": "Key: 'Collaborator.DepartmentID' Error: Department not found"})
			return
		}
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(201, gin.H{"message": "Collaborator created successfully"})
}

// GetCollaboratorHandler godoc
// @Summary Get collaborator by ID
// @Description Retrieve a collaborator's details by their ID
// @Tags collaborators
// @Accept json
// @Produce json
// @Param id path string true "Collaborator ID"
// @Success 200 {object} domain.CollaboratorResponse "Collaborator details"
// @Failure 400 {object} map[string]string "Invalid ID format"
// @Failure 404 {object} map[string]string "Collaborator not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /collaborators/{id} [get]
func (h *CollaboratorHandler) GetCollaboratorHandler(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")

	collab := domain.Collaborator{}

	parsedID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid ID format"})
		return
	}

	collab, err = h.collaboratorService.GetCollaboratorByID(ctx, parsedID)
	if err != nil {
		if err == domain.ErrCollaboratorNotFound {
			c.JSON(404, gin.H{"error": "Key: 'Collaborator.ID' Error: Collaborator not found"})
			return
		}
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}

	collabWithManager := domain.CollaboratorResponse{
		ID:           collab.ID,
		Name:         collab.Name,
		CPF:          collab.CPF,
		RG:           *collab.RG,
		DepartmentID: collab.DepartmentID,
		ManagerName:  collab.Department.Manager.Name,
	}

	c.JSON(200, collabWithManager)
}

// UpdateCollaboratorHandler godoc
// @Summary Update collaborator details
// @Description Update the details of an existing collaborator
// @Tags collaborators
// @Accept json
// @Produce json
// @Param id path string true "Collaborator ID"
// @Param collaborator body domain.CollaboratorRequest true "Updated collaborator information"
// @Success 200 {object} map[string]string "Collaborator updated successfully"
// @Failure 400 {object} map[string]string "Invalid request payload or ID format"
// @Failure 404 {object} map[string]string "Collaborator or Department not found"
// @Failure 409 {object} map[string]string "CPF or RG already exists"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /collaborators/{id} [put]
func (h *CollaboratorHandler) UpdateCollaboratorHandler(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")

	var validate = validator.New()
	var req domain.Collaborator
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := validate.Struct(req); err != nil {
		c.JSON(422, gin.H{"error": err.Error()})
		return
	}
	parsedID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid ID format"})
		return
	}
	req.ID = parsedID

	if !utils.IsValidCPF(req.CPF) {
		c.JSON(422, gin.H{"error": "Key: 'Collaborator.CPF' Error:Invalid CPF"})
		return
	}

	err = h.collaboratorService.UpdateCollaborator(ctx, req)
	if err != nil {
		if err == domain.ErrCollaboratorNotFound {
			c.JSON(404, gin.H{"error": "Key: 'Collaborator.ID' Error: Collaborator not found"})
			return
		}
		if err == domain.ErrDepartmentNotFound {
			c.JSON(404, gin.H{"error": "Key: 'Collaborator.DepartmentID' Error: Department not found"})
			return
		}
		if err == domain.ErrDuplicateKey {
			c.JSON(409, gin.H{"error": "Key: 'Collaborator.CPF' Error: CPF or RG already exists"})
			return
		}
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(200, gin.H{"message": "Collaborator updated successfully"})
}

// DeleteCollaboratorHandler godoc
// @Summary Delete a collaborator
// @Description Delete a collaborator by their ID
// @Tags collaborators
// @Accept json
// @Produce json
// @Param id path string true "Collaborator ID"
// @Success 200 {object} map[string]string "Collaborator deleted successfully"
// @Failure 400 {object} map[string]string "Invalid ID format"
// @Failure 404 {object} map[string]string "Collaborator not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /collaborators/{id} [delete]
func (h *CollaboratorHandler) DeleteCollaboratorHandler(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid ID format"})
		return
	}

	err = h.collaboratorService.DeleteCollaborator(ctx, parsedID)
	if err != nil {
		if err == domain.ErrCollaboratorNotFound {
			c.JSON(404, gin.H{"error": "Key: 'Collaborator.ID' Error: Collaborator not found"})
			return
		}
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(200, gin.H{"message": "Collaborator deleted successfully"})
}

// ListCollaboratorsHandler godoc
// @Summary List collaborators with filtering and pagination
// @Description Retrieve a list of collaborators based on filter criteria and pagination settings
// @Tags collaborators
// @Accept json
// @Produce json
// @Param filter body domain.CollaboratorFilter true "Filter criteria and pagination settings"
// @Success 200 {object} map[string]interface{} "List of collaborators and total count"
// @Failure 400 {object} map[string]string "Invalid request payload"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /collaborators/list [post]
func (h *CollaboratorHandler) ListCollaboratorsHandler(c *gin.Context) {
	ctx := c.Request.Context()
	var filter domain.CollaboratorFilter
	if err := c.ShouldBindJSON(&filter); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	collaborators, total, err := h.collaboratorService.ListCollaborators(ctx, filter)
	if err != nil {
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(200, gin.H{
		"total":         total,
		"collaborators": collaborators,
	})
}

package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/igorpereiravaz/golang-test/department"
	"github.com/igorpereiravaz/golang-test/domain"
)

type DepartmentHandler struct {
	departmentService department.DepartmentService
}

func NewDepartmentHandler(departmentService department.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{
		departmentService: departmentService,
	}
}

// CreateDepartmentHandler godoc
// @Summary Create a new department
// @Description Create a new department with the provided details
// @Tags departments
// @Accept json
// @Produce json
// @Param department body domain.DepartmentRequest true "Department to create"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 422 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /departments [post]
func (h *DepartmentHandler) CreateDepartmentHandler(c *gin.Context) {
	ctx := c.Request.Context()
	var validate = validator.New()

	var req domain.Department
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := validate.Struct(req); err != nil {
		c.JSON(422, gin.H{"error": err.Error()})
		return
	}

	_, err := h.departmentService.CreateDepartment(ctx, &req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "Department created successfully"})
}

// GetDepartmentHandler godoc
// @Summary Get department by ID
// @Description Retrieve a department by its ID
// @Tags departments
// @Accept json
// @Produce json
// @Param id path string true "Department ID"
// @Success 200 {object} domain.Department
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /departments/{id} [get]
func (h *DepartmentHandler) GetDepartmentHandler(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid department ID"})
		return
	}

	dept, tree, err := h.departmentService.GetDepartmentByID(ctx, parsedID)
	if err != nil {
		if err == domain.ErrDepartmentNotFound {
			c.JSON(404, gin.H{"error": "Department not found"})
			return
		}
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, domain.Department{
		ID:                 dept.ID,
		Name:               dept.Name,
		Manager:            dept.Manager,
		ParentDepartmentID: dept.ParentDepartmentID,
		SubDepartments:     tree,
	})
}

// UpdateDepartmentHandler godoc
// @Summary Update an existing department
// @Description Update the details of an existing department
// @Tags departments
// @Accept json
// @Produce json
// @Param id path string true "Department ID"
// @Param department body domain.DepartmentRequest true "Department details to update"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 422 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /departments/{id} [put]
func (h *DepartmentHandler) UpdateDepartmentHandler(c *gin.Context) {
	ctx := c.Request.Context()
	var validate = validator.New()

	id := c.Param("id")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid department ID"})
		return
	}

	var req domain.Department
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	req.ID = parsedID
	if err := validate.Struct(req); err != nil {
		c.JSON(422, gin.H{"error": err.Error()})
		return
	}

	err = h.departmentService.UpdateDepartment(ctx, &req)
	if err != nil {
		if err == domain.ErrHierarchyCycle {
			c.JSON(422, gin.H{"error": "Hierarchy cycle detected"})
			return
		}
		if err == domain.ErrDepartmentNotFound {
			c.JSON(404, gin.H{"error": "Department not found"})
			return
		}
		if err == domain.ErrCollaboratorNotDepartmentMember {
			c.JSON(422, gin.H{"error": "Manager must be a member of the department"})
			return
		}
		if err == domain.ErrCollaboratorNotFound {
			c.JSON(422, gin.H{"error": "Manager collaborator not found"})
			return
		}
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Department updated successfully"})
}

// DeleteDepartmentHandler godoc
// @Summary Delete a department
// @Description Delete a department by its ID
// @Tags departments
// @Accept json
// @Produce json
// @Param id path string true "Department ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
func (h *DepartmentHandler) DeleteDepartmentHandler(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid department ID"})
		return
	}

	err = h.departmentService.DeleteDepartment(ctx, parsedID)
	if err != nil {
		if err == domain.ErrDepartmentNotFound {
			c.JSON(404, gin.H{"error": "Department not found"})
			return
		}
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Department deleted successfully"})
}

// ListDepartmentsHandler godoc
// @Summary List departments
// @Description List departments based on provided filters
// @Tags departments
// @Accept json
// @Produce json
// @Param filter body domain.DepartmentFilter true "Department filter criteria"
// @Success 200 {array} domain.Department
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /departments/list [post]
func (h *DepartmentHandler) ListDepartmentsHandler(c *gin.Context) {
	ctx := c.Request.Context()
	var req domain.DepartmentFilter
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	departments, err := h.departmentService.ListDepartments(ctx, &req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, departments)
}

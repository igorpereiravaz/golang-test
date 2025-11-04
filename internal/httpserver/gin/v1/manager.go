package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/igorpereiravaz/golang-test/manager"
)

type ManagerHandler struct {
	managerService manager.ManagerService
}

func NewManagerHandler(managerService manager.ManagerService) *ManagerHandler {
	return &ManagerHandler{
		managerService: managerService,
	}
}

// GetManagerCollaboratorsHandler godoc
// @Summary Get collaborators under a specific manager
// @Description Retrieve all collaborators managed by the specified manager
// @Tags managers
// @Accept json
// @Produce json
// @Param id path string true "Manager ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /managers/{id}/collaborators [get]
func (h *ManagerHandler) GetManagerCollaboratorsHandler(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid manager ID"})
		return
	}

	collaborators, err := h.managerService.GetCollaboratorsByManagerID(ctx, parsedID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve collaborators"})
		return
	}
	c.JSON(200, gin.H{"collaborators": collaborators})
}

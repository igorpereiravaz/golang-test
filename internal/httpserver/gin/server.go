package gin

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/igorpereiravaz/golang-test/collaborator"
	"github.com/igorpereiravaz/golang-test/config"
	"github.com/igorpereiravaz/golang-test/department"
	docs "github.com/igorpereiravaz/golang-test/docs"
	v1 "github.com/igorpereiravaz/golang-test/internal/httpserver/gin/v1"
	"github.com/igorpereiravaz/golang-test/manager"
	"github.com/igorpereiravaz/golang-test/repository/postgres"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	ginprometheus "github.com/zsais/go-gin-prometheus"
)

type GinServer struct {
	app *gin.Engine
}

func New() *GinServer {
	app := gin.Default()

	//inicializar o logger depois

	p := ginprometheus.NewPrometheus("gin")
	p.Use(app)

	s := &GinServer{
		app: app,
	}
	s.setupRoutes()

	return s
}

func (h *GinServer) Start(ctx context.Context) error {
	err := h.app.Run(":" + config.GetString("HTTP_PORT"))
	if err != nil {
		return err
	}

	return nil
}

func (h *GinServer) Stop(ctx context.Context) error {
	return nil
}

func (h *GinServer) setupRoutes() {
	db, err := postgres.InitConnection()
	if err != nil {
		panic(err)
	}

	collabRepo := postgres.NewCollaboratorRepository(db.DB)
	deptRepo := postgres.NewDepartmentRepository(db.DB)

	collaboratorService := collaborator.NewCollaboratorService(*collabRepo, *deptRepo)
	departmentService := department.NewDepartmentService(*collabRepo, *deptRepo)
	managerService := manager.NewManagerService(*collabRepo, *deptRepo)

	v1Collaborator := v1.NewCollaboratorHandler(collaboratorService, departmentService)
	v1Department := v1.NewDepartmentHandler(departmentService)
	v1Manager := v1.NewManagerHandler(managerService)

	h.app.GET("/health", HealthHandler)

	//h.app.GET("/metrics", gin.WrapH(promhttp.Handler()))

	h.app.GET("/docs", func(c *gin.Context) {
		c.Redirect(301, "/docs/index.html")
	})
	h.app.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	docs.SwaggerInfo.BasePath = "/api/v1"

	api := h.app.Group("/api/v1")
	{
		api.POST("/collaborator", v1Collaborator.CreateCollaboratorHandler)
		api.GET("/collaborator/:id", v1Collaborator.GetCollaboratorHandler)
		api.PUT("/collaborator/:id", v1Collaborator.UpdateCollaboratorHandler)
		api.DELETE("/collaborator/:id", v1Collaborator.DeleteCollaboratorHandler)
		api.POST("/collaborator/list", v1Collaborator.ListCollaboratorsHandler)

		api.POST("/department", v1Department.CreateDepartmentHandler)
		api.GET("/department/:id", v1Department.GetDepartmentHandler)
		api.PUT("/department/:id", v1Department.UpdateDepartmentHandler)
		api.DELETE("/department/:id", v1Department.DeleteDepartmentHandler)
		api.POST("/department/list", v1Department.ListDepartmentsHandler)

		api.GET("/manager/:id/collaborators", v1Manager.GetManagerCollaboratorsHandler)
	}

}

func HealthHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "OK"})
}

func configureSwagger(r *gin.Engine) {
	// Swagger configuration would go here
}

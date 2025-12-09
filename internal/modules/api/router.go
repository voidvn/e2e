package api

import (
	"net/http"
	connectionRepo "s4s-backend/internal/modules/connection/repository"
	"time"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"s4s-backend/internal/config"
	"s4s-backend/internal/modules/api/handlers"
	"s4s-backend/internal/modules/api/middleware"
	authHandlers "s4s-backend/internal/modules/auth/handlers"
	authRepo "s4s-backend/internal/modules/auth/repository"
	authServices "s4s-backend/internal/modules/auth/services"
	connectionHandlers "s4s-backend/internal/modules/connection/handlers"
	connectionServices "s4s-backend/internal/modules/connection/services"
	workflowRepo "s4s-backend/internal/modules/workflow/repository"
	workflowServices "s4s-backend/internal/modules/workflow/services"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB, cfg *config.Config) {
	// Initialize repositories
	userRepository := authRepo.NewUserRepository(db)
	workflowRepository := workflowRepo.NewWorkflowRepository(db)
	executionRepository := workflowRepo.NewExecutionRepository(db)
	templateRepository := workflowRepo.NewTemplateRepository(db)
	connectionRepository := connectionRepo.NewConnectionRepository(db)

	// Initialize services
	authService := authServices.NewAuthService(
		userRepository,
		nil, // subscription repo not needed for demo
		nil, // notification repo not needed for demo
		cfg.JWT.Secret,
	)
	userService := authServices.NewUserService(userRepository)
	workflowService := workflowServices.NewWorkflowService(
		workflowRepository,
		executionRepository,
		nil, // subscription service not needed for demo
	)
	templateService := workflowServices.NewTemplateService(templateRepository)
	executionService := workflowServices.NewExecutionService(executionRepository)
	connectionService := connectionServices.NewConnectionService(connectionRepository)

	// Initialize handlers
	authHandler := authHandlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	workflowHandler := handlers.NewWorkflowHandler(workflowService)
	executionHandler := handlers.NewExecutionHandler(executionService)
	templateHandler := handlers.NewTemplateHandler(templateService)
	connectionHandler := connectionHandlers.NewConnectionHandler(connectionService)

	// Apply global middleware
	r.Use(
		middleware.CORSMiddleware(),
		requestid.New(),
		middleware.RequestLogger(),
		//middleware.Recovery(),
	)

	// API routes
	api := r.Group("/api/v1")
	{
		// Health check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status": "ok",
				//"version": cfg.Version,
				"time": time.Now().UTC().Format(time.RFC3339),
			})
		})

		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			//auth.POST("/refresh", authHandler.RefreshToken)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			// User routes
			users := protected.Group("/users")
			{
				users.GET("/me", userHandler.GetCurrentUser)
				users.PUT("/me", userHandler.UpdateCurrentUser)
			}

			// Workflow routes
			workflows := protected.Group("/workflows")
			{
				workflows.GET("", workflowHandler.ListWorkflows)
				workflows.POST("", workflowHandler.CreateWorkflow)
				workflows.PUT("/:id", workflowHandler.UpdateWorkflow)
				workflows.GET("/:id", workflowHandler.GetWorkflow)
				workflows.POST("/:id/run", workflowHandler.RunWorkflow)
			}

			// Execution routes
			executions := protected.Group("/executions")
			{
				executions.GET("/workflow/:workflowId", executionHandler.ListExecutions)
				executions.GET("/:id", executionHandler.GetExecution)
			}

			// Template routes
			templates := protected.Group("/templates")
			{
				templates.GET("", templateHandler.ListTemplates)
				templates.POST("", templateHandler.CreateTemplate)
				templates.GET("/:id", templateHandler.GetTemplate)
				templates.PUT("/:id", templateHandler.UpdateTemplate)
				templates.DELETE("/:id", templateHandler.DeleteTemplate)
			}

			// Connection routes
			connections := protected.Group("/connections")
			{
				connections.GET("", connectionHandler.ListConnections)
				connections.POST("", connectionHandler.CreateConnection)
				connections.GET("/:id", connectionHandler.GetConnection)
				connections.PUT("/:id", connectionHandler.UpdateConnection)
				connections.DELETE("/:id", connectionHandler.DeleteConnection)
			}
		}
	}

	// 404 handler
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    http.StatusNotFound,
			"message": "The requested resource was not found",
		})
	})
}

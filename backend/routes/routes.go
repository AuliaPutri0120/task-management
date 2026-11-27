package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"task-management/internal/handler"
	"task-management/internal/middleware"
	"task-management/internal/repository"
	"task-management/internal/service"
)

func Setup(r *gin.Engine, db *sql.DB, jwtSecret string) {
	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	taskRepo := repository.NewTaskRepository(db)

	authService := service.NewAuthService(userRepo, jwtSecret)
	categoryService := service.NewCategoryService(categoryRepo)
	taskService := service.NewTaskService(taskRepo, categoryRepo)
	dashboardService := service.NewDashboardService(taskRepo)
	adminUserService := service.NewAdminUserService(userRepo, taskRepo)
	adminTaskService := service.NewAdminTaskService(taskRepo)
	adminDashboardService := service.NewAdminDashboardService(userRepo, taskRepo)

	authHandler := handler.NewAuthHandler(authService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	taskHandler := handler.NewTaskHandler(taskService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)
	adminUserHandler := handler.NewAdminUserHandler(adminUserService)
	adminTaskHandler := handler.NewAdminTaskHandler(adminTaskService)
	adminDashboardHandler := handler.NewAdminDashboardHandler(adminDashboardService)

	api := r.Group("/api/v1")

	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)

	protected := api.Group("", middleware.AuthJWT(userRepo, jwtSecret))
	protected.GET("/auth/me", authHandler.Me)

	user := protected.Group("", middleware.RequireRole("USER"))
	user.GET("/dashboard", dashboardHandler.Get)

	user.GET("/categories", categoryHandler.List)
	user.GET("/categories/:id", categoryHandler.Get)
	user.POST("/categories", categoryHandler.Create)
	user.PUT("/categories/:id", categoryHandler.Update)
	user.DELETE("/categories/:id", categoryHandler.Delete)

	user.GET("/tasks", taskHandler.List)
	user.GET("/tasks/:id", taskHandler.Get)
	user.POST("/tasks", taskHandler.Create)
	user.PUT("/tasks/:id", taskHandler.Update)
	user.DELETE("/tasks/:id", taskHandler.Delete)

	admin := protected.Group("/admin", middleware.RequireRole("ADMIN"))
	admin.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "halo admin"})
	})
	admin.GET("/dashboard", adminDashboardHandler.Get)

	admin.GET("/users", adminUserHandler.List)
	admin.GET("/users/:id", adminUserHandler.Get)
	admin.PATCH("/users/:id/role", adminUserHandler.UpdateRole)
	admin.PATCH("/users/:id/status", adminUserHandler.UpdateStatus)

	admin.GET("/tasks", adminTaskHandler.List)
	admin.GET("/tasks/:id", adminTaskHandler.Get)
	admin.DELETE("/tasks/:id", adminTaskHandler.Delete)
}

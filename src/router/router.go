package router

import (
	"app/src/config"
	"app/src/service"
	"app/src/validation"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Routes(app *fiber.App, db *gorm.DB) {
	validate := validation.Validator()

	healthCheckService := service.NewHealthCheckService(db)
	emailService := service.NewEmailService()
	userService := service.NewUserService(db, validate)
	tokenService := service.NewTokenService(db, validate, userService)
	authService := service.NewAuthService(db, validate, userService, tokenService)
	userSearchQueriesService := service.NewUserSearchQueriesService(db, validate)
	userSearchQueriesTemplateService := service.NewUserSearchQueriesTemplateService(db, validate) // <-- tambah ini

	v1 := app.Group("/v1")

	HealthCheckRoutes(v1, healthCheckService)
	AuthRoutes(v1, authService, userService, tokenService, emailService)
	UserRoutes(v1, userService, tokenService)
	NewsRoutes(v1, service.NewNewsService(db))
	UserSearchQueriesRoutes(v1, userService, userSearchQueriesService)
	MediaRoutes(v1, userService, service.NewMediaService(db))
	UserSearchQueriesTemplateRoutes(v1, userService, userSearchQueriesTemplateService) // <-- dan ini

	// TODO: add another routes here...

	if !config.IsProd {
		DocsRoutes(v1)
	}
}

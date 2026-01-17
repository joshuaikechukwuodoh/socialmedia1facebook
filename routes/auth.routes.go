package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/joshuaikechukwuodoh/fiber-social-api/controllers"
	"github.com/joshuaikechukwuodoh/fiber-social-api/lib"
)

func AuthRoutes(app *fiber.App) {
	app.Post("/api/register", controllers.Register)
	app.Post("/api/login", lib.AuthRateLimiter(), controllers.Login)
	app.Post("/api/forgot-password", lib.AuthRateLimiter(), controllers.ForgotPassword)
	app.Post("/api/reset-password", lib.AuthRateLimiter(), controllers.ResetPassword)
}

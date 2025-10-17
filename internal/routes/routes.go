package routes

import (
    "github.com/gofiber/fiber/v2"
    "gorm.io/gorm"

    "lite/internal/handlers"
)

// Register mendaftarkan semua rute admin dan API.
func Register(app *fiber.App, db *gorm.DB) {
    handlers.RegisterAdminRoutes(app, db)
    handlers.RegisterAPIRoutes(app, db)
}
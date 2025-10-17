package server

import (
    "log"
    "os"
    "os/signal"
    "syscall"

    "github.com/gofiber/fiber/v2"
    "gorm.io/gorm"

    "lite/config"
    "lite/internal/middlewares"
    "lite/internal/routes"
)

// Start memulai server Fiber dan mendaftarkan seluruh routes.
func Start(cfg config.Config, db *gorm.DB) {
    app := fiber.New()
    middlewares.Register(app)
    app.Static("/static", "./web/static")

    routes.Register(app, db)

    // Jalankan server pada goroutine agar bisa graceful shutdown
    go func() {
        if err := app.Listen(":" + cfg.Port); err != nil {
            log.Printf("Server listen error: %v", err)
        }
    }()
    log.Printf("Server running: http://localhost:%s/admin/login", cfg.Port)
    log.Printf("Server running: http://localhost:%s/admin/dashboard", cfg.Port)

    // Tangkap sinyal OS untuk shutdown
    stop := make(chan os.Signal, 1)
    signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
    <-stop
    log.Printf("Shutting down server...")

    if err := app.Shutdown(); err != nil {
        log.Printf("Error during server shutdown: %v", err)
    }
    // Tutup koneksi DB
    if sqlDB, err := db.DB(); err == nil {
        _ = sqlDB.Close()
    }
}
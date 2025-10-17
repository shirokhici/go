package database

import (
    "log"

    "github.com/glebarez/sqlite"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"

    "lite/config"
    "lite/internal/models"
)

// Init menginisialisasi koneksi database menggunakan MySQL, fallback ke SQLite bila gagal.
func Init(cfg config.Config) *gorm.DB {
    db, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{})
    if err != nil {
        log.Printf("MySQL connection failed: %v\nFalling back to SQLite...", err)
        db, err = gorm.Open(sqlite.Open("data.db"), &gorm.Config{})
        if err != nil {
            log.Fatalf("Failed to connect database: %v", err)
        }
    }

    if err := db.AutoMigrate(
        &models.Source{}, &models.Marketing{}, &models.Validation{},
        &models.Homepage{}, &models.InstallLog{}, &models.Extension{},
        &models.RedirectApp{}, &models.MajorAd{}, &models.MinorAd{},
        &models.AdNetworkSetting{}, &models.APIToken{},
    ); err != nil {
        log.Fatalf("AutoMigrate error: %v", err)
    }

    return db
}
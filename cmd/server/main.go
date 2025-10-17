package main

import (
    "lite/config"
    "lite/internal/database"
    "lite/internal/server"
)

// Entry point: inisialisasi config, database, lalu jalankan server.
func main() {
    cfg := config.Load()
    db := database.Init(cfg)
    server.Start(cfg, db)
}
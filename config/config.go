package config

import (
    "os"
)

// Config menyimpan konfigurasi aplikasi.
type Config struct {
    Port string
    DSN  string
}

// Load membaca environment variables dan mengisi nilai default bila kosong.
func Load() Config {
    port := os.Getenv("PORT")
    if port == "" {
        port = "3000"
    }
    dsn := os.Getenv("DSN")
    if dsn == "" {
        dsn = "root:password@tcp(127.0.0.1:3306)/mydb?charset=utf8mb4&parseTime=True&loc=Local"
    }
    return Config{Port: port, DSN: dsn}
}
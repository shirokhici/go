package handlers

import (
    "os"
    "strings"
    "time"
    jwt "github.com/golang-jwt/jwt/v5"
    "github.com/gofiber/fiber/v2"
    "gorm.io/gorm"

    "lite/internal/models"
    "lite/internal/services"
)

// RegisterAPIRoutes mendaftarkan endpoint API publik.
func RegisterAPIRoutes(app *fiber.App, db *gorm.DB) {
    // Public: list all active API tokens (token, expires)
    app.Get("/api/public/token", func(c *fiber.Ctx) error {
        var rows []models.APIToken
        if err := db.Order("expires_at asc").Find(&rows).Error; err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "error": "db error"})
        }
        type PublicTokenDTO struct {
            Token   string    `json:"token"`
            Expires time.Time `json:"expires"`
        }
        now := time.Now()
        out := make([]PublicTokenDTO, 0, len(rows))
        for _, r := range rows {
            // Only expose non-expired tokens
            if r.ExpiresAt.IsZero() || now.Before(r.ExpiresAt) {
                out = append(out, PublicTokenDTO{Token: r.Token, Expires: r.ExpiresAt})
            }
        }
        return c.Status(fiber.StatusOK).JSON(out)
    })

    app.Post("/api/v1/app/core", func(c *fiber.Ctx) error {
        // --- JWT auth ---
        auth := c.Get("Authorization")
        if !strings.HasPrefix(auth, "Bearer ") { return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"status":"error","error":"missing bearer token"}) }
        tokenStr := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
        secret := os.Getenv("JWT_SECRET"); if secret == "" { secret = "modul-secret" }
        tok, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok { return nil, fiber.ErrUnauthorized }
            return []byte(secret), nil
        })
        if err != nil || !tok.Valid { return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"status":"error","error":"invalid token"}) }
        var rec models.APIToken
        if err := db.Where("token = ?", tokenStr).First(&rec).Error; err != nil { return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"status":"error","error":"token revoked"}) }
        if time.Now().After(rec.ExpiresAt) { return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"status":"error","error":"token expired"}) }

        type Req struct { Referrer string `json:"referrer"` }
        var req Req
        if err := c.BodyParser(&req); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "status": "error",
                "error":  "invalid request body",
            })
        }
        svc := services.NewAppService(db)
        resp, err := svc.BuildCoreResponse(req.Referrer)
        if err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "error": err.Error()})
        }
        return c.Status(fiber.StatusOK).JSON(resp)
    })
}
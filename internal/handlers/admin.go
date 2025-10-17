package handlers

import (
    "os"
    "time"
    "strconv"
    "strings"
    "github.com/gofiber/fiber/v2"
    "gorm.io/gorm"

    "lite/internal/templates"
    "lite/internal/repositories"
    "lite/internal/services"
)

// sanitize normalizes user-provided text by trimming spaces and removing backticks
func sanitize(s string) string {
    if s == "" { return "" }
    s = strings.ReplaceAll(s, "`", "")
    return strings.TrimSpace(s)
}

func renderAdmin(c *fiber.Ctx, svc *services.AdminService, menu, title string) error {
    s := svc.GetAdSettings()

    organicCount, referralCount, totalCount := svc.GetDashboardCounts()

    c.Type("html", "utf-8")
    tpl := templates.AdminTemplate()
    data := fiber.Map{
        "PageTitle":     title,
        "ActiveMenu":    menu,
        "OrganicCount":  organicCount,
        "ReferralCount": referralCount,
        "TotalCount":    totalCount,
        "Settings":      s,
    }

    switch menu {
    case "dashboard":
        data["Logs"] = svc.GetRecentLogs(10)
    case "homepage":
        prim, sec := svc.GetHomepageLists()
        data["PrimaryList"] = prim
        data["SecondaryList"] = sec
    case "whitelist":
        data["WhitelistRows"] = svc.GetWhitelistRows()
    case "extension":
        data["Extensions"] = svc.GetExtensions()
    case "settings":
        data["RedirectApps"] = svc.GetRedirectApps()
        data["Tokens"] = svc.GetTokens()
    case "advertisers":
        majors, minors := svc.GetAdvertisers()
        data["MajorAds"] = majors
        data["MinorAds"] = minors
    }

    if err := tpl.Execute(c.Response().BodyWriter(), data); err != nil {
        return c.Status(fiber.StatusInternalServerError).SendString("template error: " + err.Error())
    }
    return nil
}

// Simple cookie-based auth helpers
func isAuthed(c *fiber.Ctx) bool {
    return c.Cookies("admin_auth") == "ok"
}

func requireAuth(h fiber.Handler) fiber.Handler {
    return func(c *fiber.Ctx) error {
        if !isAuthed(c) {
            return c.Redirect("/admin/login")
        }
        return h(c)
    }
}

func renderLogin(c *fiber.Ctx, err string) error {
    c.Type("html", "utf-8")
    tpl := templates.LoginTemplate()
    data := fiber.Map{"PageTitle": "Login", "Error": err}
    if e := tpl.Execute(c.Response().BodyWriter(), data); e != nil {
        return c.Status(fiber.StatusInternalServerError).SendString("template error: " + e.Error())
    }
    return nil
}

func RegisterAdminRoutes(app *fiber.App, db *gorm.DB) {
    repo := repositories.NewGormAdminRepository(db)
    svc := services.NewAdminService(repo)
    // Root redirect depending on auth
    app.Get("/", func(c *fiber.Ctx) error {
        if isAuthed(c) { return c.Redirect("/admin/dashboard") }
        return c.Redirect("/admin/login")
    })
    // Login routes
    app.Get("/admin/login", func(c *fiber.Ctx) error {
        if isAuthed(c) { return c.Redirect("/admin/dashboard") }
        return renderLogin(c, "")
    })
    app.Post("/admin/login", func(c *fiber.Ctx) error {
        user := sanitize(c.FormValue("user"))
        pass := sanitize(c.FormValue("password"))
        expectedUser := os.Getenv("ADMIN_USER"); if expectedUser == "" { expectedUser = "admin" }
        expectedPass := os.Getenv("ADMIN_PASS"); if expectedPass == "" { expectedPass = "admin@2025" }
        if user == expectedUser && pass == expectedPass {
            c.Cookie(&fiber.Cookie{
                Name:     "admin_auth",
                Value:    "ok",
                Path:     "/",
                HTTPOnly: true,
                Secure:   c.Protocol() == "https",
                SameSite: fiber.CookieSameSiteLaxMode,
                Expires:  time.Now().Add(7 * 24 * time.Hour),
            })
            return c.Redirect("/admin/dashboard")
        }
        return renderLogin(c, "Username atau password salah")
    })
    app.Get("/admin/logout", func(c *fiber.Ctx) error {
        c.Cookie(&fiber.Cookie{
            Name:    "admin_auth",
            Value:   "",
            Path:    "/",
            Expires: time.Now().Add(-1 * time.Hour),
        })
        return c.Redirect("/admin/login")
    })
    // Protected admin pages
    app.Get("/admin/dashboard", requireAuth(func(c *fiber.Ctx) error { return renderAdmin(c, svc, "dashboard", "Dashboard") }))
    app.Post("/admin/dashboard/clear", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.ClearInstallLogs(); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/dashboard")
    }))
    app.Get("/admin/homepage", requireAuth(func(c *fiber.Ctx) error { return renderAdmin(c, svc, "homepage", "Homepage") }))
    app.Get("/admin/whitelist", requireAuth(func(c *fiber.Ctx) error { return renderAdmin(c, svc, "whitelist", "Whitelist") }))
    app.Get("/admin/extension", requireAuth(func(c *fiber.Ctx) error { return renderAdmin(c, svc, "extension", "Extension") }))
    app.Get("/admin/settings", requireAuth(func(c *fiber.Ctx) error { return renderAdmin(c, svc, "settings", "Settings") }))
    app.Get("/admin/advertisers", requireAuth(func(c *fiber.Ctx) error { return renderAdmin(c, svc, "advertisers", "Advertisers") }))

    app.Post("/admin/advertisers/settings/toggle", requireAuth(func(c *fiber.Ctx) error {
        key := sanitize(c.FormValue("key"))
        v := sanitize(c.FormValue("value")) == "1"
        if err := svc.ToggleAdSetting(key, v); err != nil {
            if err.Error() == "invalid key" {
                return c.Status(fiber.StatusBadRequest).SendString("invalid key")
            }
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/advertisers")
    }))

    app.Post("/admin/advertisers/settings/interval/save", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.SaveInterstitialInterval(sanitize(c.FormValue("interval"))); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/advertisers")
    }))

    // Homepage CRUD
    app.Post("/admin/homepage/create", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.CreateHomepage(
            sanitize(c.FormValue("category")),
            sanitize(c.FormValue("title")),
            sanitize(c.FormValue("icon")),
            sanitize(c.FormValue("url")),
        ); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/homepage")
    }))
    app.Post("/admin/homepage/delete", requireAuth(func(c *fiber.Ctx) error {
        id := sanitize(c.FormValue("id"))
        if id != "" {
            if err := svc.DeleteHomepage(id); err != nil {
                return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
            }
        }
        return c.Redirect("/admin/homepage")
    }))
    app.Post("/admin/homepage/edit", requireAuth(func(c *fiber.Ctx) error {
        id := sanitize(c.FormValue("id"))
        title := sanitize(c.FormValue("title"))
        icon := sanitize(c.FormValue("icon"))
        urlVal := sanitize(c.FormValue("url"))
        if id == "" {
            return c.Redirect("/admin/homepage")
        }
        if err := svc.UpdateHomepage(id, title, icon, urlVal); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/homepage")
    }))
    app.Post("/admin/homepage/clear", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.ClearHomepages(); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/homepage")
    }))

    // Whitelist add (mendukung input sekaligus untuk source, marketing, validation)
    app.Post("/admin/whitelist/add", requireAuth(func(c *fiber.Ctx) error {
        src := sanitize(c.FormValue("source"))
        mkt := sanitize(c.FormValue("marketing"))
        val := sanitize(c.FormValue("validation"))
        kind := sanitize(c.FormValue("kind"))
        name := sanitize(c.FormValue("name"))

        if src == "" && mkt == "" && val == "" && name == "" {
            return c.Redirect("/admin/whitelist")
        }
        if src != "" || mkt != "" || val != "" {
            _ = svc.AddWhitelistBulk(src, mkt, val)
        }
        if kind != "" && name != "" {
            _ = svc.AddWhitelist(kind, name)
        }
        return c.Redirect("/admin/whitelist")
    }))

    // Whitelist clear all
    app.Post("/admin/whitelist/clear", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.ClearWhitelist(); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/whitelist")
    }))

    // Whitelist edit/delete per jenis
    

    // Extension CRUD
    app.Post("/admin/extension/create", requireAuth(func(c *fiber.Ctx) error {
        name := sanitize(c.FormValue("name"))
        extID := sanitize(c.FormValue("ext_id"))
        urlVal := sanitize(c.FormValue("url"))
        if name == "" || extID == "" {
            return c.Redirect("/admin/extension")
        }
        if err := svc.CreateExtension(name, extID, urlVal); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/extension")
    }))
    app.Post("/admin/extension/delete", requireAuth(func(c *fiber.Ctx) error {
        id := sanitize(c.FormValue("id"))
        if id != "" {
            if err := svc.DeleteExtension(id); err != nil {
                return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
            }
        }
        return c.Redirect("/admin/extension")
    }))
    app.Post("/admin/extension/edit", requireAuth(func(c *fiber.Ctx) error {
        id := sanitize(c.FormValue("id"))
        if id == "" { return c.Redirect("/admin/extension") }
        if err := svc.UpdateExtension(id, sanitize(c.FormValue("name")), sanitize(c.FormValue("ext_id")), sanitize(c.FormValue("url"))); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/extension")
    }))
    app.Post("/admin/extension/clear", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.ClearExtensions(); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/extension")
    }))

    // Redirect Apps CRUD (Settings)
    app.Post("/admin/settings/redirect/create", requireAuth(func(c *fiber.Ctx) error {
        pkg := sanitize(c.FormValue("package_name"))
        redir := sanitize(c.FormValue("redirect_url"))
        status := sanitize(c.FormValue("status"))
        if pkg == "" || redir == "" {
            return c.Redirect("/admin/settings")
        }
        if status == "" { status = "enabled" }
        if err := svc.CreateRedirectApp(pkg, redir, status); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/settings")
    }))
    app.Post("/admin/settings/redirect/delete", requireAuth(func(c *fiber.Ctx) error {
        id := sanitize(c.FormValue("id"))
        if id != "" {
            if err := svc.DeleteRedirectApp(id); err != nil {
                return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
            }
        }
        return c.Redirect("/admin/settings")
    }))
    app.Post("/admin/settings/redirect/edit", requireAuth(func(c *fiber.Ctx) error {
        id := sanitize(c.FormValue("id"))
        if id == "" { return c.Redirect("/admin/settings") }
        if err := svc.UpdateRedirectApp(id, sanitize(c.FormValue("package_name")), sanitize(c.FormValue("redirect_url")), sanitize(c.FormValue("status"))); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/settings")
    }))
    app.Post("/admin/settings/redirect/clear", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.ClearRedirectApps(); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/settings")
    }))

    // Version (Settings)
    app.Post("/admin/settings/version", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.SaveVersion(sanitize(c.FormValue("version"))); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/settings")
    }))

    // API Tokens (Settings)
    app.Post("/admin/settings/token/generate", requireAuth(func(c *fiber.Ctx) error {
        secret := os.Getenv("JWT_SECRET"); if secret == "" { secret = "modul-secret" }

        // Baca TTL dari form (hari). Bila kosong/invalid, fallback ke ENV atau default 365.
        ttlDays := 365
        ttlStr := sanitize(c.FormValue("ttl_days"))
        if ttlStr != "" {
            if v, err := strconv.Atoi(ttlStr); err == nil && v > 0 { ttlDays = v }
        } else {
            if s := os.Getenv("JWT_TTL_DAYS"); s != "" { if v, err := strconv.Atoi(s); err == nil && v > 0 { ttlDays = v } }
        }

        if _, err := svc.GenerateToken(secret, ttlDays); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("generate token error: " + err.Error())
        }
        return c.Redirect("/admin/settings")
    }))
    app.Post("/admin/settings/token/delete", requireAuth(func(c *fiber.Ctx) error {
        id := sanitize(c.FormValue("id"))
        if id != "" {
            if err := svc.DeleteToken(id); err != nil {
                return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
            }
        }
        return c.Redirect("/admin/settings")
    }))

    // Advertisers CRUD
    app.Post("/admin/advertisers/major/create", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.CreateMajorAd(
            sanitize(c.FormValue("admob_publisher_id")),
            sanitize(c.FormValue("banner_unit_id")),
            sanitize(c.FormValue("interstitial_unit_id")),
            sanitize(c.FormValue("native_unit_id")),
            sanitize(c.FormValue("app_open_unit_id")),
        ); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/advertisers")
    }))
    app.Post("/admin/advertisers/major/edit", requireAuth(func(c *fiber.Ctx) error {
        id := sanitize(c.FormValue("id"))
        if id == "" { return c.Redirect("/admin/advertisers") }
        if err := svc.UpdateMajorAd(
            id,
            sanitize(c.FormValue("admob_publisher_id")),
            sanitize(c.FormValue("banner_unit_id")),
            sanitize(c.FormValue("interstitial_unit_id")),
            sanitize(c.FormValue("native_unit_id")),
            sanitize(c.FormValue("app_open_unit_id")),
        ); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/advertisers")
    }))
    app.Post("/admin/advertisers/major/delete", requireAuth(func(c *fiber.Ctx) error {
        id := sanitize(c.FormValue("id"))
        if id != "" {
            if err := svc.DeleteMajorAd(id); err != nil {
                return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
            }
        }
        return c.Redirect("/admin/advertisers")
    }))
    app.Post("/admin/advertisers/major/clear", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.ClearMajorAds(); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/advertisers")
    }))
    app.Post("/admin/advertisers/minor/create", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.CreateMinorAd(
            sanitize(c.FormValue("ad_manager_banner_ad_unit_id")),
            sanitize(c.FormValue("ad_manager_interstitial_ad_unit_id")),
            sanitize(c.FormValue("ad_manager_native_ad_unit_id")),
            sanitize(c.FormValue("ad_manager_app_open_ad_unit_id")),
        ); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/advertisers")
    }))
    app.Post("/admin/advertisers/minor/edit", requireAuth(func(c *fiber.Ctx) error {
        id := sanitize(c.FormValue("id"))
        if id == "" { return c.Redirect("/admin/advertisers") }
        if err := svc.UpdateMinorAd(
            id,
            sanitize(c.FormValue("ad_manager_banner_ad_unit_id")),
            sanitize(c.FormValue("ad_manager_interstitial_ad_unit_id")),
            sanitize(c.FormValue("ad_manager_native_ad_unit_id")),
            sanitize(c.FormValue("ad_manager_app_open_ad_unit_id")),
        ); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/advertisers")
    }))
    app.Post("/admin/advertisers/minor/delete", requireAuth(func(c *fiber.Ctx) error {
        id := sanitize(c.FormValue("id"))
        if id != "" {
            if err := svc.DeleteMinorAd(id); err != nil {
                return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
            }
        }
        return c.Redirect("/admin/advertisers")
    }))
    app.Post("/admin/advertisers/minor/clear", requireAuth(func(c *fiber.Ctx) error {
        if err := svc.ClearMinorAds(); err != nil {
            return c.Status(fiber.StatusInternalServerError).SendString("db error: " + err.Error())
        }
        return c.Redirect("/admin/advertisers")
    }))
}
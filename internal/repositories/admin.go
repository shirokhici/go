package repositories

import (
    "gorm.io/gorm"

    "lite/internal/models"
)

// AdminRepository mendefinisikan operasi data yang dibutuhkan oleh AdminService.
type AdminRepository interface {
    // Settings
    GetAdNetworkSetting() models.AdNetworkSetting
    UpdateAdSetting(column string, value any) error
    UpdateInterstitialInterval(iv int) error
    UpdateVersion(v int) error

    // Install logs
    CountInstallLogsByType(t string) (int64, error)
    CountTotalInstallLogs() (int64, error)
    GetRecentInstallLogs(limit int) ([]models.InstallLog, error)
    ClearInstallLogs() error

    // Homepage
    GetAllHomepages() ([]models.Homepage, error)
    CreateHomepage(h models.Homepage) error
    DeleteHomepageByID(id string) error
    ClearHomepages() error
    UpdateHomepageByID(id string, fields map[string]any) error

    // Whitelist
    GetSources() ([]models.Source, error)
    GetMarketings() ([]models.Marketing, error)
    GetValidations() ([]models.Validation, error)
    FirstOrCreateSource(name string) error
    FirstOrCreateMarketing(name string) error
    FirstOrCreateValidation(name string) error
    ClearWhitelist() error

    // Extensions
    GetExtensions() ([]models.Extension, error)
    CreateExtension(e models.Extension) error
    UpdateExtensionByID(id string, fields map[string]any) error
    DeleteExtensionByID(id string) error
    ClearExtensions() error

    // Redirect apps
    GetRedirectApps() ([]models.RedirectApp, error)
    CreateRedirectApp(r models.RedirectApp) error
    UpdateRedirectAppByID(id string, fields map[string]any) error
    DeleteRedirectAppByID(id string) error
    ClearRedirectApps() error

    // API Tokens
    GetTokens() ([]models.APIToken, error)
    CreateToken(t models.APIToken) error
    DeleteTokenByID(id string) error

    // Advertisers
    GetMajorAds() ([]models.MajorAd, error)
    GetMinorAds() ([]models.MinorAd, error)
    CreateMajorAd(m models.MajorAd) error
    DeleteMajorAdByID(id string) error
    ClearMajorAds() error
    UpdateMajorAdByID(id string, fields map[string]any) error
    CreateMinorAd(n models.MinorAd) error
    DeleteMinorAdByID(id string) error
    ClearMinorAds() error
    UpdateMinorAdByID(id string, fields map[string]any) error
}

// GormAdminRepository adalah implementasi AdminRepository menggunakan GORM.
type GormAdminRepository struct {
    db *gorm.DB
}

func NewGormAdminRepository(db *gorm.DB) *GormAdminRepository { return &GormAdminRepository{db: db} }

// Settings
func (r *GormAdminRepository) GetAdNetworkSetting() models.AdNetworkSetting {
    var s models.AdNetworkSetting
    r.db.FirstOrCreate(&s, models.AdNetworkSetting{ID: 1})
    return s
}
func (r *GormAdminRepository) UpdateAdSetting(column string, value any) error {
    return r.db.Model(&models.AdNetworkSetting{}).Where("id = ?", 1).Update(column, value).Error
}
func (r *GormAdminRepository) UpdateInterstitialInterval(iv int) error {
    return r.db.Model(&models.AdNetworkSetting{}).Where("id = ?", 1).Update("interstitial_link_interval", iv).Error
}

func (r *GormAdminRepository) UpdateVersion(v int) error {
    return r.db.Model(&models.AdNetworkSetting{}).Where("id = ?", 1).Update("version", v).Error
}
// Install logs
func (r *GormAdminRepository) CountInstallLogsByType(t string) (int64, error) {
    var c int64
    err := r.db.Model(&models.InstallLog{}).Where("type = ?", t).Count(&c).Error
    return c, err
}
func (r *GormAdminRepository) CountTotalInstallLogs() (int64, error) {
    var c int64
    err := r.db.Model(&models.InstallLog{}).Count(&c).Error
    return c, err
}
func (r *GormAdminRepository) GetRecentInstallLogs(limit int) ([]models.InstallLog, error) {
    var logs []models.InstallLog
    err := r.db.Order("created_at desc").Limit(limit).Find(&logs).Error
    return logs, err
}
func (r *GormAdminRepository) ClearInstallLogs() error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        return tx.Where("1 = 1").Delete(&models.InstallLog{}).Error
    })
}

// Homepage
func (r *GormAdminRepository) GetAllHomepages() ([]models.Homepage, error) {
    var hps []models.Homepage
    // Urutkan berdasarkan waktu pembuatan agar urutan mengikuti waktu input pertama
    err := r.db.Order("created_at asc").Find(&hps).Error
    return hps, err
}
func (r *GormAdminRepository) CreateHomepage(h models.Homepage) error { return r.db.Create(&h).Error }
func (r *GormAdminRepository) DeleteHomepageByID(id string) error { return r.db.Delete(&models.Homepage{}, id).Error }
func (r *GormAdminRepository) ClearHomepages() error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        return tx.Where("1 = 1").Delete(&models.Homepage{}).Error
    })
}
func (r *GormAdminRepository) UpdateHomepageByID(id string, fields map[string]any) error {
    return r.db.Model(&models.Homepage{}).Where("id = ?", id).Updates(fields).Error
}

// Whitelist
func (r *GormAdminRepository) GetSources() ([]models.Source, error) {
    var xs []models.Source
    err := r.db.Order("id desc").Find(&xs).Error
    return xs, err
}
func (r *GormAdminRepository) GetMarketings() ([]models.Marketing, error) {
    var xs []models.Marketing
    err := r.db.Order("id desc").Find(&xs).Error
    return xs, err
}
func (r *GormAdminRepository) GetValidations() ([]models.Validation, error) {
    var xs []models.Validation
    err := r.db.Order("id desc").Find(&xs).Error
    return xs, err
}
func (r *GormAdminRepository) FirstOrCreateSource(name string) error {
    return r.db.FirstOrCreate(&models.Source{}, models.Source{Name: name}).Error
}
func (r *GormAdminRepository) FirstOrCreateMarketing(name string) error {
    return r.db.FirstOrCreate(&models.Marketing{}, models.Marketing{Name: name}).Error
}
func (r *GormAdminRepository) FirstOrCreateValidation(name string) error {
    return r.db.FirstOrCreate(&models.Validation{}, models.Validation{Name: name}).Error
}
func (r *GormAdminRepository) ClearWhitelist() error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        if err := tx.Where("1 = 1").Delete(&models.Source{}).Error; err != nil { return err }
        if err := tx.Where("1 = 1").Delete(&models.Marketing{}).Error; err != nil { return err }
        if err := tx.Where("1 = 1").Delete(&models.Validation{}).Error; err != nil { return err }
        return nil
    })
}

// Extensions
func (r *GormAdminRepository) GetExtensions() ([]models.Extension, error) {
    var exts []models.Extension
    err := r.db.Order("id desc").Find(&exts).Error
    return exts, err
}
func (r *GormAdminRepository) CreateExtension(e models.Extension) error { return r.db.Create(&e).Error }
func (r *GormAdminRepository) UpdateExtensionByID(id string, fields map[string]any) error {
    return r.db.Model(&models.Extension{}).Where("id = ?", id).Updates(fields).Error
}
func (r *GormAdminRepository) DeleteExtensionByID(id string) error { return r.db.Delete(&models.Extension{}, id).Error }
func (r *GormAdminRepository) ClearExtensions() error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        return tx.Where("1 = 1").Delete(&models.Extension{}).Error
    })
}

// Redirect apps
func (r *GormAdminRepository) GetRedirectApps() ([]models.RedirectApp, error) {
    var ras []models.RedirectApp
    err := r.db.Order("id desc").Find(&ras).Error
    return ras, err
}
func (r *GormAdminRepository) CreateRedirectApp(rp models.RedirectApp) error { return r.db.Create(&rp).Error }
func (r *GormAdminRepository) UpdateRedirectAppByID(id string, fields map[string]any) error {
    return r.db.Model(&models.RedirectApp{}).Where("id = ?", id).Updates(fields).Error
}
func (r *GormAdminRepository) DeleteRedirectAppByID(id string) error { return r.db.Delete(&models.RedirectApp{}, id).Error }
func (r *GormAdminRepository) ClearRedirectApps() error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        return tx.Where("1 = 1").Delete(&models.RedirectApp{}).Error
    })
}

// Advertisers
func (r *GormAdminRepository) GetMajorAds() ([]models.MajorAd, error) {
    var xs []models.MajorAd
    err := r.db.Order("id desc").Find(&xs).Error
    return xs, err
}
func (r *GormAdminRepository) GetMinorAds() ([]models.MinorAd, error) {
    var xs []models.MinorAd
    err := r.db.Order("id desc").Find(&xs).Error
    return xs, err
}
func (r *GormAdminRepository) UpdateMajorAdByID(id string, fields map[string]any) error {
    return r.db.Model(&models.MajorAd{}).Where("id = ?", id).Updates(fields).Error
}
func (r *GormAdminRepository) UpdateMinorAdByID(id string, fields map[string]any) error {
    return r.db.Model(&models.MinorAd{}).Where("id = ?", id).Updates(fields).Error
}

// Advertisers mutations
func (r *GormAdminRepository) CreateMajorAd(m models.MajorAd) error { return r.db.Create(&m).Error }
func (r *GormAdminRepository) DeleteMajorAdByID(id string) error { return r.db.Delete(&models.MajorAd{}, id).Error }
func (r *GormAdminRepository) ClearMajorAds() error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        return tx.Where("1 = 1").Delete(&models.MajorAd{}).Error
    })
}
func (r *GormAdminRepository) CreateMinorAd(n models.MinorAd) error { return r.db.Create(&n).Error }
func (r *GormAdminRepository) DeleteMinorAdByID(id string) error { return r.db.Delete(&models.MinorAd{}, id).Error }
func (r *GormAdminRepository) ClearMinorAds() error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        return tx.Where("1 = 1").Delete(&models.MinorAd{}).Error
    })
}

// API Tokens
func (r *GormAdminRepository) GetTokens() ([]models.APIToken, error) {
    var xs []models.APIToken
    err := r.db.Order("id desc").Find(&xs).Error
    return xs, err
}
func (r *GormAdminRepository) CreateToken(t models.APIToken) error { return r.db.Create(&t).Error }
func (r *GormAdminRepository) DeleteTokenByID(id string) error { return r.db.Delete(&models.APIToken{}, id).Error }
package models

import "time"

type Source struct {
    ID        uint      `gorm:"primaryKey"`
    Name      string    `gorm:"uniqueIndex;size:191"`
    CreatedAt time.Time
}

type Marketing struct {
    ID        uint      `gorm:"primaryKey"`
    Name      string    `gorm:"uniqueIndex;size:191"`
    CreatedAt time.Time
}

type Validation struct {
    ID        uint      `gorm:"primaryKey"`
    Name      string    `gorm:"uniqueIndex;size:191"`
    CreatedAt time.Time
}

// Homepage sesuai kode.go: memiliki Icon dan URL, plus Category
type Homepage struct {
    ID        uint      `gorm:"primaryKey"`
    Category  string    `gorm:"size:64"` // primary | secondary
    Title     string    `gorm:"size:255"`
    Icon      string    `gorm:"size:512"`
    URL       string    `gorm:"size:1024"`
    CreatedAt time.Time
}

type InstallLog struct {
    ID         uint      `gorm:"primaryKey"`
    Referrer   string    `gorm:"size:2048"`
    Source     string    `gorm:"size:191"`
    Marketing  string    `gorm:"size:191"`
    Validation string    `gorm:"size:191"`
    Type       string    `gorm:"size:64"` // organic | referral
    CreatedAt  time.Time
}

// Extension sesuai kode.go
type Extension struct {
    ID        uint      `gorm:"primaryKey"`
    Name      string    `gorm:"size:191";not null`
    ExtID     string    `gorm:"size:255;uniqueIndex;not null"`
    URL       string    `gorm:"size:1024"`
    CreatedAt time.Time
}

// RuleRow untuk whitelist tampilan gabungan
type RuleRow struct {
    Kind string
    Name string
}

// WhitelistRow untuk tampilan gabungan (kolom Source/Marketing/Validation)
type WhitelistRow struct {
    Source     string
    Marketing  string
    Validation string
}

// RedirectApp sesuai kode.go
type RedirectApp struct {
    ID           uint      `gorm:"primaryKey"`
    PackageName  string    `gorm:"size:255;not null"`
    RedirectURL  string    `gorm:"size:1024"`
    Status       string    `gorm:"size:64"` // enabled | disabled
    CreatedAt    time.Time
}

// MajorAd sesuai kode.go (AdMob)
type MajorAd struct {
    ID                 uint      `gorm:"primaryKey"`
    AdmobPublisherID   string    `gorm:"size:255"`
    BannerUnitID       string    `gorm:"size:255"`
    InterstitialUnitID string    `gorm:"size:255"`
    NativeUnitID       string    `gorm:"size:255"`
    AppOpenUnitID      string    `gorm:"size:255"`
    CreatedAt          time.Time
}

// MinorAd sesuai kode.go (Ad Manager)
type MinorAd struct {
    ID                            uint      `gorm:"primaryKey"`
    AdManagerBannerAdUnitID       string    `gorm:"size:255"`
    AdManagerInterstitialAdUnitID string    `gorm:"size:255"`
    AdManagerNativeAdUnitID       string    `gorm:"size:255"`
    AdManagerAppOpenAdUnitID      string    `gorm:"size:255"`
    CreatedAt                     time.Time
}

type AdNetworkSetting struct {
    ID                              uint      `gorm:"primaryKey"`
    BannerOnHomepage                bool
    InterstitialOnLink              bool
    NativeOnHomepage                bool
    NativeOnExitDialog              bool
    AppOpenOnStart                  bool
    InterstitialLinkIntervalEnabled bool
    InterstitialLinkInterval        int
    Version                         int
    CreatedAt                       time.Time
    UpdatedAt                       time.Time
}

// APIToken digunakan untuk memvalidasi akses API privat berbasis JWT.
// Token disimpan utuh agar dapat direvoke dengan menghapus record.
type APIToken struct {
    ID        uint      `gorm:"primaryKey"`
    Token     string    `gorm:"size:4096;uniqueIndex"`
    CreatedAt time.Time
    ExpiresAt time.Time
}
package services

import (
    "context"
    "time"

    "lite/internal/models"
    "lite/internal/utils"
    "gorm.io/gorm"
)

// advertisersDTO memastikan urutan key JSON di dalam advertisers.
// DTOs untuk menyembunyikan CreatedAt dari JSON publik
type HomepageDTO struct {
    ID       uint   `json:"id"`
    Category string `json:"category"`
    Title    string `json:"title"`
    Icon     string `json:"icon"`
    URL      string `json:"url"`
}

type ExtensionDTO struct {
    ID    uint   `json:"id"`
    Name  string `json:"name"`
    ExtID string `json:"extId"`
    URL   string `json:"url"`
}

type MajorAdDTO struct {
    ID                 uint   `json:"id"`
    AdmobPublisherID   string `json:"admobPublisherId"`
    BannerUnitID       string `json:"bannerUnitId"`
    InterstitialUnitID string `json:"interstitialUnitId"`
    NativeUnitID       string `json:"nativeUnitId"`
    AppOpenUnitID      string `json:"appOpenUnitId"`
}

type MinorAdDTO struct {
    ID                            uint   `json:"id"`
    AdManagerBannerAdUnitID       string `json:"adManagerBannerAdUnitId"`
    AdManagerInterstitialAdUnitID string `json:"adManagerInterstitialAdUnitId"`
    AdManagerNativeAdUnitID       string `json:"adManagerNativeAdUnitId"`
    AdManagerAppOpenAdUnitID      string `json:"adManagerAppOpenAdUnitId"`
}

type RedirectAppDTO struct {
    ID          uint   `json:"id"`
    PackageName string `json:"packageName"`
    RedirectURL string `json:"redirectUrl"`
    Status      string `json:"status"`
}

type AdNetworkSettingDTO struct {
    ID                              uint `json:"id"`
    BannerOnHomepage                bool `json:"bannerOnHomepage"`
    InterstitialOnLink              bool `json:"interstitialOnLink"`
    NativeOnHomepage                bool `json:"nativeOnHomepage"`
    NativeOnExitDialog              bool `json:"nativeOnExitDialog"`
    AppOpenOnStart                  bool `json:"appOpenOnStart"`
    InterstitialLinkIntervalEnabled bool `json:"interstitialLinkIntervalEnabled"`
    InterstitialLinkInterval        int  `json:"interstitialLinkInterval"`
}

type advertisersDTO struct {
    Major  []MajorAdDTO        `json:"major"`
    Minor  []MinorAdDTO        `json:"minor"`
    Config AdNetworkSettingDTO `json:"config"`
}

// ResponseDTO struktur utama response API.
type ResponseDTO struct {
    Type        string             `json:"type"`
    Version     int                `json:"version"`
    Status      string             `json:"status"`
    Core        []HomepageDTO      `json:"core"` // slice hasil sanitasi
    Advertisers advertisersDTO     `json:"advertisers"`
    Extensions  []ExtensionDTO     `json:"extensions"`
    Settings    []RedirectAppDTO   `json:"settings"`
}

// AppService berisi logika utama aplikasi.
type AppService struct {
    db *gorm.DB
}

func NewAppService(db *gorm.DB) *AppService { return &AppService{db: db} }

// BuildCoreResponse membentuk response utama API berdasarkan referrer.
func (s *AppService) BuildCoreResponse(referrer string) (ResponseDTO, error) {
    if referrer == "" {
        referrer = "utm_source=unknown&utm_medium=organic&utm_campaign=none"
    }

    // Batasi waktu total operasi I/O DB untuk respons inti (sedikit lebih longgar untuk menghindari timeout saat ada write lock)
    ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
    defer cancel()

    src, mkt, val := utils.ParseReferrer(referrer)

    var sr models.Source
    var mk models.Marketing
    var vl models.Validation

    // Cek whitelist secara paralel
    errCh := make(chan error, 3)
    doneCh := make(chan struct{}, 3)

    go func() {
        err := s.db.WithContext(ctx).Where("name = ?", src).First(&sr).Error
        if err != nil && err != gorm.ErrRecordNotFound { errCh <- err }; doneCh <- struct{}{}
    }()
    go func() {
        err := s.db.WithContext(ctx).Where("name = ?", mkt).First(&mk).Error
        if err != nil && err != gorm.ErrRecordNotFound { errCh <- err }; doneCh <- struct{}{}
    }()
    go func() {
        err := s.db.WithContext(ctx).Where("name = ?", val).First(&vl).Error
        if err != nil && err != gorm.ErrRecordNotFound { errCh <- err }; doneCh <- struct{}{}
    }()
    // Tunggu ketiganya selesai atau error pertama
    for i := 0; i < 3; i++ {
        select {
        case <-doneCh:
        case <-errCh:
            // Bila timeout atau error lain, teruskan dengan asumsi tidak lolos whitelist (kategori primary)
        case <-ctx.Done():
            // Timeout: lanjutkan dengan kategori default
        }
    }
    okSource := sr.ID != 0
    okMarketing := mk.ID != 0
    okValidation := vl.ID != 0

    category := "primary"
    if okSource && okMarketing && okValidation {
        category = "secondary"
    }

    // Ambil semua core sesuai kategori (urut sesuai waktu input)
    var coreList []models.Homepage
    _ = s.db.WithContext(ctx).Where("category = ?", category).Order("created_at asc").Find(&coreList).Error

    // Ambil data pendukung
    var exts []models.Extension
    var majors []models.MajorAd
    var minors []models.MinorAd
    var adConfig models.AdNetworkSetting
    var redirectApps []models.RedirectApp

    // Urutkan data pendukung mengikuti urutan input.
    // Ambil data pendukung secara SEKUENSIAL agar stabil di bawah SQLite (hindari read timeout saat ada operasi write).
    // Bila terjadi error pada context (misal timeout karena busy lock), lakukan fallback tanpa context.
    _ = s.db.WithContext(ctx).Order("created_at asc").Find(&exts).Error
    if err := s.db.WithContext(ctx).Order("created_at asc").Find(&majors).Error; err != nil {
        _ = s.db.Order("created_at asc").Find(&majors).Error
    }
    if err := s.db.WithContext(ctx).Order("created_at asc").Find(&minors).Error; err != nil {
        _ = s.db.Order("created_at asc").Find(&minors).Error
    }
    if err := s.db.WithContext(ctx).FirstOrCreate(&adConfig, models.AdNetworkSetting{ID: 1}).Error; err != nil {
        _ = s.db.FirstOrCreate(&adConfig, models.AdNetworkSetting{ID: 1}).Error
    }
    if err := s.db.WithContext(ctx).Order("created_at asc").Find(&redirectApps).Error; err != nil {
        _ = s.db.Order("created_at asc").Find(&redirectApps).Error
    }

    // Simpan log async
    go func() {
        logCtx, cancelLog := context.WithTimeout(context.Background(), 500*time.Millisecond)
        defer cancelLog()
        _ = s.db.WithContext(logCtx).Create(&models.InstallLog{
            Referrer:   referrer,
            Source:     src,
            Marketing:  mkt,
            Validation: val,
            Type:       map[bool]string{true: "referral", false: "organic"}[okSource && okMarketing && okValidation],
        }).Error
    }()

    // Mapping ke DTO tanpa CreatedAt
    coreDTO := make([]HomepageDTO, len(coreList))
    for i, h := range coreList {
        coreDTO[i] = HomepageDTO{ID: h.ID, Category: h.Category, Title: h.Title, Icon: h.Icon, URL: h.URL}
    }
    majorDTO := make([]MajorAdDTO, len(majors))
    for i, m := range majors {
        majorDTO[i] = MajorAdDTO{ID: m.ID, AdmobPublisherID: m.AdmobPublisherID, BannerUnitID: m.BannerUnitID, InterstitialUnitID: m.InterstitialUnitID, NativeUnitID: m.NativeUnitID, AppOpenUnitID: m.AppOpenUnitID}
    }
    minorDTO := make([]MinorAdDTO, len(minors))
    for i, n := range minors {
        minorDTO[i] = MinorAdDTO{ID: n.ID, AdManagerBannerAdUnitID: n.AdManagerBannerAdUnitID, AdManagerInterstitialAdUnitID: n.AdManagerInterstitialAdUnitID, AdManagerNativeAdUnitID: n.AdManagerNativeAdUnitID, AdManagerAppOpenAdUnitID: n.AdManagerAppOpenAdUnitID}
    }
    extDTO := make([]ExtensionDTO, len(exts))
    for i, e := range exts {
        extDTO[i] = ExtensionDTO{ID: e.ID, Name: e.Name, ExtID: e.ExtID, URL: e.URL}
    }
    settingsDTO := make([]RedirectAppDTO, len(redirectApps))
    for i, r := range redirectApps {
        settingsDTO[i] = RedirectAppDTO{ID: r.ID, PackageName: r.PackageName, RedirectURL: r.RedirectURL, Status: r.Status}
    }
    cfgDTO := AdNetworkSettingDTO{
        ID:                              adConfig.ID,
        BannerOnHomepage:                adConfig.BannerOnHomepage,
        InterstitialOnLink:              adConfig.InterstitialOnLink,
        NativeOnHomepage:                adConfig.NativeOnHomepage,
        NativeOnExitDialog:              adConfig.NativeOnExitDialog,
        AppOpenOnStart:                  adConfig.AppOpenOnStart,
        InterstitialLinkIntervalEnabled: adConfig.InterstitialLinkIntervalEnabled,
        InterstitialLinkInterval:        adConfig.InterstitialLinkInterval,
    }

    return ResponseDTO{
        Version: adConfig.Version,
        Status:  "success",
        Type:    category,
        Core:    coreDTO,
        Advertisers: advertisersDTO{
            Major:  majorDTO,
            Minor:  minorDTO,
            Config: cfgDTO,
        },
        Extensions: extDTO,
        Settings:   settingsDTO,
    }, nil
}

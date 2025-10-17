package services

import (
    "fmt"
    "strconv"
    "strings"
    "time"
    "crypto/rand"
    "encoding/hex"

    jwt "github.com/golang-jwt/jwt/v5"

    "lite/internal/models"
    "lite/internal/repositories"
)

type AdminService struct {
    repo repositories.AdminRepository
}

func NewAdminService(repo repositories.AdminRepository) *AdminService { return &AdminService{repo: repo} }

// Settings
func (s *AdminService) GetAdSettings() models.AdNetworkSetting { return s.repo.GetAdNetworkSetting() }
func (s *AdminService) ToggleAdSetting(key string, v bool) error {
    column := ""
    switch key {
    case "BannerOnHomepage":
        column = "banner_on_homepage"
    case "InterstitialOnLink":
        column = "interstitial_on_link"
    case "NativeOnHomepage":
        column = "native_on_homepage"
    case "NativeOnExitDialog":
        column = "native_on_exit_dialog"
    case "AppOpenOnStart":
        column = "app_open_on_start"
    case "InterstitialLinkIntervalEnabled":
        column = "interstitial_link_interval_enabled"
    default:
        return fmt.Errorf("invalid key")
    }
    return s.repo.UpdateAdSetting(column, v)
}
func (s *AdminService) SaveInterstitialInterval(ivStr string) error {
    iv, err := strconv.Atoi(ivStr)
    if err != nil || iv < 0 { iv = 0 }
    return s.repo.UpdateInterstitialInterval(iv)
}

func (s *AdminService) SaveVersion(verStr string) error {
    v, err := strconv.Atoi(verStr)
    if err != nil || v < 0 { v = 0 }
    return s.repo.UpdateVersion(v)
}
// Dashboard
func (s *AdminService) GetDashboardCounts() (organic, referral, total int64) {
    o, _ := s.repo.CountInstallLogsByType("organic")
    r, _ := s.repo.CountInstallLogsByType("referral")
    t, _ := s.repo.CountTotalInstallLogs()
    return o, r, t
}
func (s *AdminService) GetRecentLogs(limit int) []models.InstallLog {
    logs, _ := s.repo.GetRecentInstallLogs(limit)
    return logs
}
func (s *AdminService) ClearInstallLogs() error { return s.repo.ClearInstallLogs() }

// Homepage
func (s *AdminService) GetHomepageLists() (prim, sec []models.Homepage) {
    hps, _ := s.repo.GetAllHomepages()
    for _, h := range hps {
        if h.Category == "secondary" { sec = append(sec, h) } else { prim = append(prim, h) }
    }
    return
}
func (s *AdminService) CreateHomepage(category, title, icon, url string) error {
    title = strings.TrimSpace(title)
    icon = strings.TrimSpace(icon)
    url = strings.TrimSpace(url)
    if title == "" { return nil }
    return s.repo.CreateHomepage(models.Homepage{Category: category, Title: title, Icon: icon, URL: url})
}
func (s *AdminService) DeleteHomepage(id string) error { return s.repo.DeleteHomepageByID(id) }
func (s *AdminService) ClearHomepages() error { return s.repo.ClearHomepages() }
func (s *AdminService) UpdateHomepage(id, title, icon, url string) error {
    if strings.TrimSpace(id) == "" { return nil }
    fields := map[string]any{}
    if strings.TrimSpace(title) != "" { fields["title"] = strings.TrimSpace(title) }
    if strings.TrimSpace(icon) != "" { fields["icon"] = strings.TrimSpace(icon) }
    if strings.TrimSpace(url) != "" { fields["url"] = strings.TrimSpace(url) }
    if len(fields) == 0 { return nil }
    return s.repo.UpdateHomepageByID(id, fields)
}

// Whitelist
func (s *AdminService) GetWhitelistRows() []models.WhitelistRow {
    sources, _ := s.repo.GetSources()
    marketings, _ := s.repo.GetMarketings()
    validations, _ := s.repo.GetValidations()
    max := func(a, b, c int) int { m := a; if b > m { m = b }; if c > m { m = c }; return m }(len(sources), len(marketings), len(validations))
    rows := make([]models.WhitelistRow, 0, max)
    for i := 0; i < max; i++ {
        var sr, mk, vl string
        if i < len(sources) { sr = sources[i].Name }
        if i < len(marketings) { mk = marketings[i].Name }
        if i < len(validations) { vl = validations[i].Name }
        rows = append(rows, models.WhitelistRow{Source: sr, Marketing: mk, Validation: vl})
    }
    return rows
}
func (s *AdminService) AddWhitelistBulk(source, marketing, validation string) error {
    source = strings.TrimSpace(source)
    marketing = strings.TrimSpace(marketing)
    validation = strings.TrimSpace(validation)
    if source != "" { _ = s.repo.FirstOrCreateSource(source) }
    if marketing != "" { _ = s.repo.FirstOrCreateMarketing(marketing) }
    if validation != "" { _ = s.repo.FirstOrCreateValidation(validation) }
    return nil
}
func (s *AdminService) AddWhitelist(kind, name string) error {
    name = strings.TrimSpace(name)
    switch kind {
    case "source":
        if name != "" { return s.repo.FirstOrCreateSource(name) }
    case "marketing":
        if name != "" { return s.repo.FirstOrCreateMarketing(name) }
    case "validation":
        if name != "" { return s.repo.FirstOrCreateValidation(name) }
    }
    return nil
}
func (s *AdminService) ClearWhitelist() error { return s.repo.ClearWhitelist() }

// Whitelist mutations


// Extensions
func (s *AdminService) GetExtensions() []models.Extension { xs, _ := s.repo.GetExtensions(); return xs }
func (s *AdminService) CreateExtension(name, extID, url string) error {
    name = strings.TrimSpace(name)
    extID = strings.TrimSpace(extID)
    url = strings.TrimSpace(url)
    if name == "" || extID == "" { return nil }
    return s.repo.CreateExtension(models.Extension{Name: name, ExtID: extID, URL: url})
}
func (s *AdminService) DeleteExtension(id string) error { return s.repo.DeleteExtensionByID(id) }
func (s *AdminService) ClearExtensions() error { return s.repo.ClearExtensions() }
func (s *AdminService) UpdateExtension(id, name, extID, url string) error {
    if strings.TrimSpace(id) == "" { return nil }
    fields := map[string]any{}
    if strings.TrimSpace(name) != "" { fields["name"] = strings.TrimSpace(name) }
    if strings.TrimSpace(extID) != "" { fields["ext_id"] = strings.TrimSpace(extID) }
    if strings.TrimSpace(url) != "" { fields["url"] = strings.TrimSpace(url) }
    if len(fields) == 0 { return nil }
    return s.repo.UpdateExtensionByID(id, fields)
}

// Redirect Apps
func (s *AdminService) GetRedirectApps() []models.RedirectApp { xs, _ := s.repo.GetRedirectApps(); return xs }
func (s *AdminService) CreateRedirectApp(packageName, redirectURL, status string) error {
    packageName = strings.TrimSpace(packageName)
    redirectURL = strings.TrimSpace(redirectURL)
    status = strings.TrimSpace(status)
    if packageName == "" { return nil }
    return s.repo.CreateRedirectApp(models.RedirectApp{PackageName: packageName, RedirectURL: redirectURL, Status: status})
}
func (s *AdminService) DeleteRedirectApp(id string) error { return s.repo.DeleteRedirectAppByID(id) }
func (s *AdminService) ClearRedirectApps() error { return s.repo.ClearRedirectApps() }
func (s *AdminService) UpdateRedirectApp(id, packageName, redirectURL, status string) error {
    if strings.TrimSpace(id) == "" { return nil }
    fields := map[string]any{}
    if strings.TrimSpace(packageName) != "" { fields["package_name"] = strings.TrimSpace(packageName) }
    if strings.TrimSpace(redirectURL) != "" { fields["redirect_url"] = strings.TrimSpace(redirectURL) }
    if strings.TrimSpace(status) != "" { fields["status"] = strings.TrimSpace(status) }
    if len(fields) == 0 { return nil }
    return s.repo.UpdateRedirectAppByID(id, fields)
}

// Advertisers
func (s *AdminService) GetAdvertisers() (majors []models.MajorAd, minors []models.MinorAd) {
    majors, _ = s.repo.GetMajorAds()
    minors, _ = s.repo.GetMinorAds()
    return
}

// Advertisers mutations
func (s *AdminService) CreateMajorAd(admobPublisherID, bannerUnitID, interstitialUnitID, nativeUnitID, appOpenUnitID string) error {
    m := models.MajorAd{
        AdmobPublisherID:   strings.TrimSpace(admobPublisherID),
        BannerUnitID:       strings.TrimSpace(bannerUnitID),
        InterstitialUnitID: strings.TrimSpace(interstitialUnitID),
        NativeUnitID:       strings.TrimSpace(nativeUnitID),
        AppOpenUnitID:      strings.TrimSpace(appOpenUnitID),
    }
    return s.repo.CreateMajorAd(m)
}
func (s *AdminService) DeleteMajorAd(id string) error { return s.repo.DeleteMajorAdByID(id) }
func (s *AdminService) ClearMajorAds() error { return s.repo.ClearMajorAds() }
func (s *AdminService) CreateMinorAd(bannerID, interstitialID, nativeID, appOpenID string) error {
    n := models.MinorAd{
        AdManagerBannerAdUnitID:       strings.TrimSpace(bannerID),
        AdManagerInterstitialAdUnitID: strings.TrimSpace(interstitialID),
        AdManagerNativeAdUnitID:       strings.TrimSpace(nativeID),
        AdManagerAppOpenAdUnitID:      strings.TrimSpace(appOpenID),
    }
    return s.repo.CreateMinorAd(n)
}
func (s *AdminService) DeleteMinorAd(id string) error { return s.repo.DeleteMinorAdByID(id) }
func (s *AdminService) ClearMinorAds() error { return s.repo.ClearMinorAds() }

// Update actions
func (s *AdminService) UpdateMajorAd(id, admobPublisherID, bannerUnitID, interstitialUnitID, nativeUnitID, appOpenUnitID string) error {
    fields := map[string]any{}
    if admobPublisherID != "" { fields["admob_publisher_id"] = strings.TrimSpace(admobPublisherID) }
    if bannerUnitID != "" { fields["banner_unit_id"] = strings.TrimSpace(bannerUnitID) }
    if interstitialUnitID != "" { fields["interstitial_unit_id"] = strings.TrimSpace(interstitialUnitID) }
    if nativeUnitID != "" { fields["native_unit_id"] = strings.TrimSpace(nativeUnitID) }
    if appOpenUnitID != "" { fields["app_open_unit_id"] = strings.TrimSpace(appOpenUnitID) }
    if len(fields) == 0 { return nil }
    return s.repo.UpdateMajorAdByID(id, fields)
}

func (s *AdminService) UpdateMinorAd(id, bannerID, interstitialID, nativeID, appOpenID string) error {
    fields := map[string]any{}
    if bannerID != "" { fields["ad_manager_banner_ad_unit_id"] = strings.TrimSpace(bannerID) }
    if interstitialID != "" { fields["ad_manager_interstitial_ad_unit_id"] = strings.TrimSpace(interstitialID) }
    if nativeID != "" { fields["ad_manager_native_ad_unit_id"] = strings.TrimSpace(nativeID) }
    if appOpenID != "" { fields["ad_manager_app_open_ad_unit_id"] = strings.TrimSpace(appOpenID) }
    if len(fields) == 0 { return nil }
    return s.repo.UpdateMinorAdByID(id, fields)
}

// --- API Tokens ---
func (s *AdminService) GetTokens() []models.APIToken { xs, _ := s.repo.GetTokens(); return xs }

// GenerateToken membuat JWT baru dengan TTL dalam hari dan menyimpannya.
func (s *AdminService) GenerateToken(secret string, ttlDays int) (models.APIToken, error) {
    if ttlDays <= 0 { ttlDays = 365 }
    // Buat JTI acak
    var buf [16]byte
    _, _ = rand.Read(buf[:])
    jti := hex.EncodeToString(buf[:])

    now := time.Now()
    exp := now.Add(time.Duration(ttlDays) * 24 * time.Hour)

    // Buat JWT
    claims := jwt.MapClaims{
        "jti": jti,
        "iat": now.Unix(),
        "nbf": now.Unix(),
        "exp": exp.Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    signed, err := token.SignedString([]byte(secret))
    if err != nil {
        return models.APIToken{}, err
    }

    rec := models.APIToken{Token: signed, CreatedAt: now, ExpiresAt: exp}
    if err := s.repo.CreateToken(rec); err != nil {
        return models.APIToken{}, err
    }
    return rec, nil
}

func (s *AdminService) DeleteToken(id string) error { return s.repo.DeleteTokenByID(id) }
package utils

import (
    "net/url"
    "strings"
)

// ParseReferrer mengekstrak nilai utm_source (source), utm_medium (marketing), dan utm_campaign (validation)
// dari string referrer yang bisa berupa URL penuh, query string mentah, atau nested install referrer (referrer=...).
// Selaras dengan parseReferrer di kode.go, namun lebih toleran terhadap variasi input dan click IDs.
func ParseReferrer(raw string) (source, marketing, validation string) {
    decoded, _ := url.QueryUnescape(strings.TrimSpace(raw))
    raw = decoded

    var params url.Values
    u, err := url.Parse(raw)
    if err == nil && u.Scheme != "" && u.Host != "" {
        params = u.Query()
        if rv := params.Get("referrer"); rv != "" {
            nested, _ := url.QueryUnescape(rv)
            nestedParams, _ := url.ParseQuery(nested)
            for k, vs := range nestedParams {
                lk := strings.ToLower(k)
                for _, v := range vs {
                    params.Add(lk, v)
                }
            }
        }
    } else {
        params, _ = url.ParseQuery(raw)
    }

    get := func(keys ...string) string {
        for _, k := range keys {
            if v := params.Get(k); v != "" {
                return strings.ToLower(strings.TrimSpace(v))
            }
        }
        return ""
    }

    source = get("utm_source", "source", "src")
    marketing = get("utm_medium", "medium", "channel")
    validation = get("utm_campaign", "campaign", "validation")

    host := ""
    if err == nil && u.Host != "" {
        host = strings.ToLower(u.Host)
    }
    if source == "" {
        if strings.Contains(host, "google") {
            source = "google"
        } else if strings.Contains(host, "facebook") {
            source = "facebook"
        } else if strings.Contains(host, "tiktok") {
            source = "tiktok"
        } else if strings.Contains(host, "bing") || strings.Contains(host, "microsoft") {
            source = "bing"
        } else if strings.Contains(host, "twitter") || strings.Contains(host, "x.com") {
            source = "twitter"
        } else if host != "" {
            parts := strings.Split(host, ".")
            if len(parts) >= 2 {
                source = parts[len(parts)-2]
            } else {
                source = host
            }
        }
    }

    if params.Get("gclid") != "" && (source == "" || source == "google") {
        source = "google"
        if marketing == "" {
            marketing = "cpc"
        }
    }
    if params.Get("fbclid") != "" && (source == "" || source == "facebook") {
        source = "facebook"
        if marketing == "" {
            marketing = "paid"
        }
    }
    if params.Get("msclkid") != "" && (source == "" || source == "bing") {
        source = "bing"
        if marketing == "" {
            marketing = "cpc"
        }
    }
    if params.Get("ttclid") != "" && (source == "" || source == "tiktok") {
        source = "tiktok"
        if marketing == "" {
            marketing = "paid"
        }
    }

    if source == "" {
        source = "unknown"
    }
    if marketing == "" {
        marketing = "none"
    }
    if validation == "" {
        validation = "none"
    }

    return
}
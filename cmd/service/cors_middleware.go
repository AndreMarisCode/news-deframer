package main

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/AndreMarisCode/news-deframer/pkg/config"
)

// corsRule is one entry of CORS_ALLOWED_ORIGINS.
type corsRule struct {
	scheme   string // empty: any scheme
	host     string // exact host (with port, if given)
	wildcard bool   // host is a suffix: "*.example.org" matches every subdomain
}

// parseCORSOrigins reads a comma separated list such as
// "https://rudulin.org, https://*.rudulin.org". A "*" entry allows every origin.
// Entries without a scheme ("*.rudulin.org") match http and https.
func parseCORSOrigins(raw string) (rules []corsRule, allowAll bool) {
	for _, entry := range strings.Split(raw, ",") {
		entry = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(entry), "/"))
		if entry == "" {
			continue
		}
		if entry == "*" {
			return nil, true
		}
		rule := corsRule{}
		if scheme, rest, ok := strings.Cut(entry, "://"); ok {
			rule.scheme, entry = scheme, rest
		}
		if strings.HasPrefix(entry, "*.") {
			rule.wildcard = true
			entry = entry[1:] // keep the leading dot
		}
		rule.host = entry
		rules = append(rules, rule)
	}
	return rules, false
}

func corsOriginAllowed(origin string, rules []corsRule) bool {
	u, err := url.Parse(strings.ToLower(origin))
	if err != nil || u.Host == "" {
		return false
	}
	for _, rule := range rules {
		if rule.scheme != "" && rule.scheme != u.Scheme {
			continue
		}
		if rule.wildcard {
			// A port after the host is fine: compare against the bare hostname.
			if strings.HasSuffix(u.Hostname(), rule.host) {
				return true
			}
			continue
		}
		if u.Host == rule.host || u.Hostname() == rule.host {
			return true
		}
	}
	return false
}

func corsMiddleware(next http.Handler) http.Handler {
	cfg, err := config.Load()
	if err != nil || strings.TrimSpace(cfg.CORSAllowedOrigins) == "" {
		// If cors_allowed is empty, do nothing.
		return next
	}
	return newCORSMiddleware(cfg.CORSAllowedOrigins, next)
}

func newCORSMiddleware(allowedOrigins string, next http.Handler) http.Handler {
	rules, allowAll := parseCORSOrigins(allowedOrigins)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Add("Vary", "Origin")
		switch {
		case allowAll:
			w.Header().Set("Access-Control-Allow-Origin", "*")
		case corsOriginAllowed(origin, rules):
			w.Header().Set("Access-Control-Allow-Origin", origin)
		default:
			// Unknown origin: answer without CORS headers, the browser blocks the response.
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS,HEAD")
		w.Header().Set("Access-Control-Allow-Headers", r.Header.Get("Access-Control-Request-Headers"))

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

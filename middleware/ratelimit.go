package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"goitech/limiter"
)

type KeyFunc func(r *http.Request) string

func KeyByIP() KeyFunc {
	return func(r *http.Request) string {
		if v := r.Header.Get("X-Forwarded-For"); v != "" {
			ip := v
			if i := strings.IndexByte(v, ','); i >= 0 {
				ip = strings.TrimSpace(v[:i])
			}
			return "global:ip:" + ip
		}
		if v := r.Header.Get("X-Real-IP"); v != "" {
			return "global:ip:" + v
		}
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || host == "" {
			return "global:ip:" + r.RemoteAddr
		}
		return "global:ip:" + host
	}
}

// per-IP per-path (supaya bucket tiap endpoint beda)
func KeyByIPPath() KeyFunc {
	base := KeyByIP()
	return func(r *http.Request) string {
		return base(r) + ":path:" + r.URL.Path
	}
}

// KeyByUser allows per-user limiting; fallback to IP if unauthenticated.
func KeyByUser(getUserID func(*http.Request) string) KeyFunc {
	return func(r *http.Request) string {
		uid := getUserID(r)
		if uid == "" {
			return "global:anon:" + clientIP(r)
		}
		return "global:user:" + uid
	}
}

func clientIP(r *http.Request) string {
	// naive: take host from RemoteAddr; adjust if you have proxy headers processed elsewhere
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	// fallback: try common headers (ONLY if you trust the proxy layer)
	hdrs := []string{"X-Forwarded-For", "X-Real-IP"}
	for _, h := range hdrs {
		if v := r.Header.Get(h); v != "" {
			parts := strings.Split(v, ",")
			return strings.TrimSpace(parts[0])
		}
	}
	return r.RemoteAddr
}

type RateLimitOptions struct {
	Limiter    *limiter.TokenBucketLimiter
	Key        KeyFunc
	PolicyName string // for headers
	Limit      int64  // capacity for headers
}

// RateLimit returns an http middleware compatible with Adapt(...).
func RateLimit(o RateLimitOptions) func(http.Handler) http.Handler {
	if o.Key == nil {
		o.Key = KeyByIP()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := o.Key(r)
			allowed, remaining, retryAfter, err := o.Limiter.Allow(r.Context(), key)
			if err != nil {
				// fail-open: allow traffic if Redis has issues
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Set("X-RateLimit-Limit", strconv.FormatInt(o.Limit, 10))
			w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(remaining, 10))
			if retryAfter > 0 {
				// standard seconds
				sec := int64((retryAfter + time.Second - 1) / time.Second)
				w.Header().Set("Retry-After", strconv.FormatInt(sec, 10))
			}
			if o.PolicyName != "" {
				w.Header().Set("X-RateLimit-Policy", o.PolicyName)
			}

			if !allowed {
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

package web

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

var authMu sync.Mutex
var authWindows = map[string]rateWindow{}

func (s *Site) storeGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.config.StorePass == "" || r.URL.Path == "/healthz" || r.URL.Path == "/unlock" ||
			strings.HasPrefix(r.URL.Path, "/static/") || strings.HasPrefix(r.URL.Path, "/admin") {
			next.ServeHTTP(w, r)
			return
		}
		if cookie, err := r.Cookie("shop_store"); err == nil && s.validCookie(cookie.Value, "store") {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/api/offers" {
			http.Error(w, "Unlock the wishlist before sending an offer.", http.StatusUnauthorized)
			return
		}
		nextPath := url.QueryEscape(r.URL.RequestURI())
		http.Redirect(w, r, "/unlock?next="+nextPath, http.StatusSeeOther)
	})
}

func (s *Site) unlockPage(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Next  string
		Error bool
	}{Next: safeNext(r.URL.Query().Get("next")), Error: r.URL.Query().Get("error") == "1"}
	s.render(w, "unlock.html", data)
}

func (s *Site) unlock(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		http.Error(w, "Origin check failed.", http.StatusForbidden)
		return
	}
	if !allowAuth(r) {
		http.Error(w, "Too many attempts. Wait a minute and try again.", http.StatusTooManyRequests)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form.", http.StatusBadRequest)
		return
	}
	password := r.FormValue("password")
	if subtle.ConstantTimeCompare([]byte(password), []byte(s.config.StorePass)) != 1 {
		http.Redirect(w, r, "/unlock?error=1&next="+url.QueryEscape(safeNext(r.FormValue("next"))), http.StatusSeeOther)
		return
	}
	s.setCookie(w, r, "shop_store", s.signedValue("store"))
	http.Redirect(w, r, safeNext(r.FormValue("next")), http.StatusSeeOther)
}

func safeNext(value string) string {
	if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") {
		return value
	}
	return "/"
}

func allowAuth(r *http.Request) bool {
	host := r.RemoteAddr
	if parsed, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		host = parsed
	}
	now := time.Now()
	authMu.Lock()
	defer authMu.Unlock()
	for key, window := range authWindows {
		if now.Sub(window.start) > time.Minute {
			delete(authWindows, key)
		}
	}
	window, ok := authWindows[host]
	if !ok || now.Sub(window.start) >= time.Minute {
		window = rateWindow{start: now}
	}
	if window.count >= 8 {
		authWindows[host] = window
		return false
	}
	window.count++
	authWindows[host] = window
	return true
}

package controllers

import (
	"net/http"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
)

// setAccessCookie writes the access token as an HttpOnly cookie. It must be
// called before the response header is written.
func setAccessCookie(w http.ResponseWriter, token string, ttl time.Duration, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.AccessCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(ttl.Seconds()),
	})
}

// clearAccessCookie expires the access cookie using the same attributes it was
// set with, so the browser matches and removes it.
func clearAccessCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.AccessCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

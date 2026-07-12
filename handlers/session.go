package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
)

var (
	sessions      = make(map[string]int)
	sessionsMutex sync.Mutex
)

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func createSession(w http.ResponseWriter, r *http.Request, userID int) {
	token := generateToken()

	sessionsMutex.Lock()
	sessions[token] = userID
	sessionsMutex.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		// Secure is only set when the request actually arrived over HTTPS.
		// On plain http://localhost this stays false so the cookie still
		// gets sent; once you deploy behind HTTPS it will be true automatically.
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

func getUserID(r *http.Request) (int, bool) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return 0, false
	}

	sessionsMutex.Lock()
	userID, ok := sessions[cookie.Value]
	sessionsMutex.Unlock()

	return userID, ok
}

func clearSession(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err == nil {
		sessionsMutex.Lock()
		delete(sessions, cookie.Value)
		sessionsMutex.Unlock()
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

func RequireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, ok := getUserID(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func Logout(w http.ResponseWriter, r *http.Request) {
	clearSession(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

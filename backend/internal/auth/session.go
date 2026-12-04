package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

const sessionCookieName = "framelog_session"
const sessionLifetime = 24 * time.Hour

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func LoginHandler(db *pgxpool.Pool, secureCookie bool) http.HandlerFunc {
	hashSlots := make(chan struct{}, 2)

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			writeError(w, http.StatusUnsupportedMediaType, "INVALID_CONTENT_TYPE", "Send application/json.")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		var input loginRequest
		if err := decoder.Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid login payload.")
			return
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			writeError(w, http.StatusBadRequest, "INVALID_JSON", "Expected a single JSON object.")
			return
		}

		input.Email = strings.ToLower(strings.TrimSpace(input.Email))
		if input.Email == "" || len(input.Email) > 254 ||
			strings.ContainsRune(input.Email, '\x00') ||
			input.Password == "" || utf8.RuneCountInString(input.Password) > 128 {
			writeError(w, http.StatusBadRequest, "INVALID_LOGIN_PAYLOAD", "Enter a valid email and password.")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		var user registerResponse
		var storedHash string
		err = db.QueryRow(ctx, `
			SELECT id, username, display_name, password_hash
			FROM public.users
			WHERE LOWER(email) = $1
		`, input.Email).Scan(&user.ID, &user.Username, &user.DisplayName, &storedHash)

		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			sessionError(w, "read user", err)
			return
		}
		userFound := err == nil

		select {
		case hashSlots <- struct{}{}:
		default:
			writeError(w, http.StatusServiceUnavailable, "TRY_AGAIN", "Try again in a moment.")
			return
		}

		passwordMatches := verifyPassword(input.Password, storedHash)
		<-hashSlots

		if !userFound || !passwordMatches {
			writeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email or password is incorrect.")
			return
		}

		token := make([]byte, 32)
		if _, err := rand.Read(token); err != nil {
			sessionError(w, "generate session token", err)
			return
		}
		tokenHash := sha256.Sum256(token)

		_, err = db.Exec(ctx, `
			INSERT INTO public.sessions (token_hash, user_id, expires_at)
			VALUES ($1, $2, NOW() + INTERVAL '24 hours')
		`, tokenHash[:], user.ID)
		if err != nil {
			sessionError(w, "save session", err)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     sessionCookieName,
			Value:    base64.RawURLEncoding.EncodeToString(token),
			Path:     "/api",
			MaxAge:   int(sessionLifetime / time.Second),
			HttpOnly: true,
			Secure:   secureCookie,
			SameSite: http.SameSiteLaxMode,
		})
		writeJSON(w, http.StatusOK, user)
	}
}

func MeHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		cookie, err := r.Cookie(sessionCookieName)
		if err != nil || len(cookie.Value) != base64.RawURLEncoding.EncodedLen(32) {
			writeError(w, http.StatusUnauthorized, "SESSION_REQUIRED", "Sign in to continue.")
			return
		}

		token, err := base64.RawURLEncoding.DecodeString(cookie.Value)
		if err != nil || len(token) != 32 {
			writeError(w, http.StatusUnauthorized, "SESSION_REQUIRED", "Sign in to continue.")
			return
		}
		tokenHash := sha256.Sum256(token)

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		var user registerResponse
		err = db.QueryRow(ctx, `
			SELECT u.id, u.username, u.display_name
			FROM public.sessions AS s
			JOIN public.users AS u ON u.id = s.user_id
			WHERE s.token_hash = $1 AND s.expires_at > NOW()
		`, tokenHash[:]).Scan(&user.ID, &user.Username, &user.DisplayName)

		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "SESSION_REQUIRED", "Sign in to continue.")
			return
		}
		if err != nil {
			sessionError(w, "read session", err)
			return
		}

		writeJSON(w, http.StatusOK, user)
	}
}

func verifyPassword(password, storedHash string) bool {
	// Match the Argon2id format and parameters used by register.go.
	parts := strings.Split(storedHash, "$")
	salt := make([]byte, 16)
	expected := make([]byte, 32)
	valid := false

	if len(parts) == 6 && parts[0] == "" && parts[1] == "argon2id" &&
		parts[2] == "v=19" && parts[3] == "m=19456,t=2,p=1" {
		decodedSalt, saltErr := base64.RawStdEncoding.DecodeString(parts[4])
		decodedKey, keyErr := base64.RawStdEncoding.DecodeString(parts[5])
		if saltErr == nil && keyErr == nil &&
			len(decodedSalt) == 16 && len(decodedKey) == 32 {
			salt, expected, valid = decodedSalt, decodedKey, true
		}
	}

	// Run Argon2id even when the account was not found.
	actual := argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
	matches := subtle.ConstantTimeCompare(actual, expected) == 1
	return valid && matches
}

func sessionError(w http.ResponseWriter, operation string, err error) {
	log.Printf("Auth: could not %s: %T", operation, err)
	writeError(w, http.StatusInternalServerError, "AUTH_UNAVAILABLE", "Could not complete the request.")
}

func LogoutHandler(db *pgxpool.Pool, secureCookie bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		cookie, err := r.Cookie(sessionCookieName)
		if err == nil && len(cookie.Value) == base64.RawURLEncoding.EncodedLen(32) {
			token, decodeErr := base64.RawURLEncoding.DecodeString(cookie.Value)
			if decodeErr == nil && len(token) == 32 {
				tokenHash := sha256.Sum256(token)

				ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
				defer cancel()

				_, err = db.Exec(ctx, `
					DELETE FROM public.sessions WHERE token_hash = $1
				`, tokenHash[:])
				if err != nil {
					sessionError(w, "delete session", err)
					return
				}
			}
		}

		http.SetCookie(w, &http.Cookie{
			Name:     sessionCookieName,
			Value:    "",
			Path:     "/api",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   secureCookie,
			SameSite: http.SameSiteLaxMode,
		})
		w.WriteHeader(http.StatusNoContent)
	}
}

func SessionUserID(ctx context.Context, db *pgxpool.Pool, r *http.Request) (int64, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || len(cookie.Value) != base64.RawURLEncoding.EncodedLen(32) {
		return 0, pgx.ErrNoRows
	}

	token, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil || len(token) != 32 {
		return 0, pgx.ErrNoRows
	}

	hash := sha256.Sum256(token)
	var userID int64
	err = db.QueryRow(ctx, `
		SELECT user_id FROM public.sessions
		WHERE token_hash = $1 AND expires_at > NOW()
	`, hash[:]).Scan(&userID)

	return userID, err
}

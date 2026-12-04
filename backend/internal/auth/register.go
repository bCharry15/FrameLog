package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)

type registerRequest struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
}

type registerResponse struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

func RegisterHandler(db *pgxpool.Pool) http.HandlerFunc {
	hashSlots := make(chan struct{}, 2)

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		var input registerRequest
		if err := decoder.Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid registration payload.")
			return
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			writeError(w, http.StatusBadRequest, "INVALID_JSON", "Expected a single JSON object.")
			return
		}

		input.Username = strings.TrimSpace(input.Username)
		input.DisplayName = strings.TrimSpace(input.DisplayName)
		input.Email = strings.ToLower(strings.TrimSpace(input.Email))

		if !usernamePattern.MatchString(input.Username) {
			writeError(w, http.StatusBadRequest, "INVALID_USERNAME", "Use 3–30 letters, digits, or underscores.")
			return
		}

		if input.DisplayName == "" || utf8.RuneCountInString(input.DisplayName) > 80 ||
			strings.ContainsRune(input.DisplayName, '\x00') {
			writeError(w, http.StatusBadRequest, "INVALID_DISPLAY_NAME", "Enter a display name of 1–80 characters.")
			return
		}

		address, err := mail.ParseAddress(input.Email)
		if err != nil || address.Address != input.Email || len(input.Email) > 254 {
			writeError(w, http.StatusBadRequest, "INVALID_EMAIL", "Enter a valid email address.")
			return
		}

		passwordLength := utf8.RuneCountInString(input.Password)
		if passwordLength < 15 || passwordLength > 128 {
			writeError(w, http.StatusBadRequest, "INVALID_PASSWORD", "Use a password of 15–128 characters.")
			return
		}

		select {
		case hashSlots <- struct{}{}:
		default:
			writeError(w, http.StatusServiceUnavailable, "TRY_AGAIN", "Try again in a moment.")
			return
		}
		hash, err := hashPassword(input.Password)
		<-hashSlots

		if err != nil {
			log.Print("Failed to generate password hash")
			writeError(w, http.StatusInternalServerError, "REGISTRATION_FAILED", "Could not create the account.")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		var user registerResponse
		err = db.QueryRow(ctx, `
			INSERT INTO public.users (username, display_name, email, password_hash)
			VALUES ($1, $2, $3, $4)
			RETURNING id, username, display_name
		`, input.Username, input.DisplayName, input.Email, hash).Scan(
			&user.ID, &user.Username, &user.DisplayName,
		)

		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				writeError(w, http.StatusConflict, "ACCOUNT_EXISTS", "Username or email is already in use.")
				return
			}

			log.Printf("User insert failed: %T", err)
			writeError(w, http.StatusInternalServerError, "REGISTRATION_FAILED", "Could not create the account.")
			return
		}

		writeJSON(w, http.StatusCreated, user)
	}
}

func hashPassword(password string) (string, error) {
	const memory = 19 * 1024
	const iterations = 2
	const parallelism = 1

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	key := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, 32)
	encoding := base64.RawStdEncoding

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memory, iterations, parallelism,
		encoding.EncodeToString(salt), encoding.EncodeToString(key),
	), nil
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]map[string]string{
		"error": {"code": code, "message": message},
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Print("Failed to encode registration response")
	}
}

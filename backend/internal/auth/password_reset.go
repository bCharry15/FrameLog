package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type resetRateEntry struct {
	count   int
	expires time.Time
}

type PasswordResetHandler struct {
	db           *pgxpool.Pool
	baseURL      string
	mailUsername string
	mailPassword string
	queue        chan string
	hashSlots    chan struct{}
	mu           sync.Mutex
	rates        map[string]resetRateEntry
}

func NewPasswordResetHandler(
	db *pgxpool.Pool,
) (*PasswordResetHandler, error) {
	baseURL := strings.TrimSpace(os.Getenv("APP_BASE_URL"))

	if baseURL == "" {
		baseURL = strings.TrimSpace(
			os.Getenv("RENDER_EXTERNAL_URL"),
		)
	}

	baseURL = strings.TrimRight(baseURL, "/")

	sender := strings.TrimSpace(os.Getenv("MAIL_FROM"))
	apiKey := strings.TrimSpace(os.Getenv("BREVO_API_KEY"))

	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, errors.New("APP_BASE_URL is invalid")
	}

	localHost := parsedURL.Hostname() == "localhost" ||
		parsedURL.Hostname() == "127.0.0.1" ||
		parsedURL.Hostname() == "::1"

	if parsedURL.Host == "" ||
		parsedURL.User != nil ||
		parsedURL.RawQuery != "" ||
		parsedURL.Fragment != "" ||
		parsedURL.Path != "" ||
		(parsedURL.Scheme != "https" &&
			!(parsedURL.Scheme == "http" && localHost)) {
		return nil, errors.New(
			"APP_BASE_URL must be an HTTPS origin or a local HTTP origin",
		)
	}

	address, err := mail.ParseAddress(sender)
	if err != nil || address.Address != sender {
		return nil, errors.New(
			"MAIL_FROM must be a valid verified sender email",
		)
	}

	if apiKey == "" {
		return nil, errors.New("BREVO_API_KEY is required")
	}

	handler := &PasswordResetHandler{
		db:      db,
		baseURL: baseURL,

		// Keep existing fields to preserve the rest of the handler.
		mailUsername: sender,
		mailPassword: apiKey,

		queue:     make(chan string, 32),
		hashSlots: make(chan struct{}, 2),
		rates:     make(map[string]resetRateEntry),
	}

	go handler.processRequests()

	return handler, nil
}

func (h *PasswordResetHandler) allow(
	key string,
	limit int,
) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := time.Now()

	entry, exists := h.rates[key]
	if exists && now.Before(entry.expires) {
		if entry.count >= limit {
			return false
		}

		entry.count++
		h.rates[key] = entry
		return true
	}

	if len(h.rates) >= 10000 {
		for existingKey, existingEntry := range h.rates {
			if !now.Before(existingEntry.expires) {
				delete(h.rates, existingKey)
			}
		}

		if len(h.rates) >= 10000 {
			return false
		}
	}

	h.rates[key] = resetRateEntry{
		count:   1,
		expires: now.Add(15 * time.Minute),
	}

	return true
}

func resetRemoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func decodeResetInput(
	w http.ResponseWriter,
	r *http.Request,
	target any,
) bool {
	w.Header().Set("Cache-Control", "no-store")

	mediaType, _, err := mime.ParseMediaType(
		r.Header.Get("Content-Type"),
	)
	if err != nil || mediaType != "application/json" {
		writeError(
			w,
			http.StatusUnsupportedMediaType,
			"INVALID_CONTENT_TYPE",
			"Send application/json.",
		)
		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_JSON",
			"Invalid request.",
		)
		return false
	}

	if decoder.Decode(new(any)) != io.EOF {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_JSON",
			"Send one JSON object.",
		)
		return false
	}

	return true
}

func (h *PasswordResetHandler) Forgot(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input struct {
		Email string `json:"email"`
	}

	if !decodeResetInput(w, r, &input) {
		return
	}

	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	address, err := mail.ParseAddress(input.Email)

	if err != nil ||
		address.Address != input.Email ||
		len(input.Email) > 254 {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_EMAIL",
			"Enter a valid email.",
		)
		return
	}

	if !h.allow("forgot-ip:"+resetRemoteIP(r), 10) {
		writeError(
			w,
			http.StatusTooManyRequests,
			"TOO_MANY_REQUESTS",
			"Try again later.",
		)
		return
	}

	// Apply the same email limit whether or not an account exists.
	if h.allow("forgot-email:"+input.Email, 3) {
		select {
		case h.queue <- input.Email:
		default:
			writeError(
				w,
				http.StatusServiceUnavailable,
				"TRY_AGAIN",
				"Try again later.",
			)
			return
		}
	}

	writeJSON(w, http.StatusAccepted, map[string]string{
		"message": "If the account exists, a reset email will be sent.",
	})
}

func (h *PasswordResetHandler) processRequests() {
	for email := range h.queue {
		if err := h.createAndSend(email); err != nil {
			var apiError *resetEmailAPIError

			if errors.As(err, &apiError) {
				log.Printf(
					"Password recovery email API failed: status=%d",
					apiError.StatusCode,
				)
			} else {
				log.Printf(
					"Password recovery failed: %T",
					err,
				)
			}
		}
	}
}

func (h *PasswordResetHandler) createAndSend(email string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return err
	}

	tokenHash := sha256.Sum256(token)

	var userID int64

	err := h.db.QueryRow(ctx, `
		INSERT INTO public.password_reset_tokens
			(user_id, token_hash, expires_at)
		SELECT id, $2, NOW() + INTERVAL '15 minutes'
		FROM public.users
		WHERE LOWER(email) = $1
		ON CONFLICT (user_id) DO UPDATE SET
			token_hash = EXCLUDED.token_hash,
			created_at = NOW(),
			expires_at = EXCLUDED.expires_at
		WHERE public.password_reset_tokens.created_at
			< NOW() - INTERVAL '60 seconds'
		RETURNING user_id
	`, email, tokenHash[:]).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	encodedToken := base64.RawURLEncoding.EncodeToString(token)
	resetURL := h.baseURL + "/#reset_token=" + encodedToken

	err = sendResetEmail(
		ctx,
		h.mailUsername,
		h.mailPassword,
		email,
		resetURL,
	)

	if err != nil {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			3*time.Second,
		)
		defer cleanupCancel()

		_, _ = h.db.Exec(cleanupCtx, `
			DELETE FROM public.password_reset_tokens
			WHERE user_id = $1 AND token_hash = $2
		`, userID, tokenHash[:])
	}

	return err
}

func (h *PasswordResetHandler) Reset(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}

	if !decodeResetInput(w, r, &input) {
		return
	}

	if !h.allow("reset-ip:"+resetRemoteIP(r), 20) {
		writeError(
			w,
			http.StatusTooManyRequests,
			"TOO_MANY_REQUESTS",
			"Try again later.",
		)
		return
	}

	passwordLength := utf8.RuneCountInString(input.Password)
	if passwordLength < 15 || passwordLength > 128 {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_PASSWORD",
			"Use a password of 15–128 characters.",
		)
		return
	}

	token, err := base64.RawURLEncoding.DecodeString(input.Token)
	if err != nil || len(token) != 32 {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_RESET_TOKEN",
			"The reset link is invalid or expired.",
		)
		return
	}

	select {
	case h.hashSlots <- struct{}{}:
		defer func() { <-h.hashSlots }()
	default:
		writeError(
			w,
			http.StatusServiceUnavailable,
			"TRY_AGAIN",
			"Try again in a moment.",
		)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	tx, err := h.db.Begin(ctx)
	if err != nil {
		sessionError(w, "start password reset", err)
		return
	}
	defer tx.Rollback(ctx)

	tokenHash := sha256.Sum256(token)
	var userID int64

	err = tx.QueryRow(ctx, `
		SELECT user_id
		FROM public.password_reset_tokens
		WHERE token_hash = $1 AND expires_at > NOW()
		FOR UPDATE
	`, tokenHash[:]).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_RESET_TOKEN",
			"The reset link is invalid or expired.",
		)
		return
	}
	if err != nil {
		sessionError(w, "validate password reset", err)
		return
	}

	passwordHash, err := hashPassword(input.Password)
	if err != nil {
		sessionError(w, "hash new password", err)
		return
	}

	if _, err := tx.Exec(ctx, `
		UPDATE public.users
		SET password_hash = $1, updated_at = NOW()
		WHERE id = $2
	`, passwordHash, userID); err != nil {
		sessionError(w, "update password", err)
		return
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM public.sessions WHERE user_id = $1
	`, userID); err != nil {
		sessionError(w, "revoke sessions", err)
		return
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM public.password_reset_tokens WHERE user_id = $1
	`, userID); err != nil {
		sessionError(w, "consume reset token", err)
		return
	}

	if err := tx.Commit(ctx); err != nil {
		sessionError(w, "commit password reset", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

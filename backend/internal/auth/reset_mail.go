package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type resetEmailAPIError struct {
	StatusCode int
}

func (e *resetEmailAPIError) Error() string {
	return fmt.Sprintf(
		"email provider returned HTTP %d",
		e.StatusCode,
	)
}

var resetEmailHTTPClient = &http.Client{
	Timeout: 8 * time.Second,

	// Do not forward the API key through redirects.
	CheckRedirect: func(
		req *http.Request,
		via []*http.Request,
	) error {
		return http.ErrUseLastResponse
	},
}

func sendResetEmail(
	ctx context.Context,
	sender string,
	apiKey string,
	recipient string,
	resetURL string,
) error {
	type address struct {
		Name  string `json:"name,omitempty"`
		Email string `json:"email"`
	}

	payload := struct {
		Sender      address   `json:"sender"`
		To          []address `json:"to"`
		Subject     string    `json:"subject"`
		TextContent string    `json:"textContent"`
	}{
		Sender: address{
			Name:  "FrameLog",
			Email: sender,
		},
		To: []address{
			{Email: recipient},
		},
		Subject: "Restablece tu acceso a FrameLog",
		TextContent: fmt.Sprintf(
			"Recibimos una solicitud para cambiar tu contraseña de FrameLog.\n"+
				"\n"+
				"Abre este enlace en los próximos 15 minutos:\n"+
				"%s\n"+
				"\n"+
				"El enlace solo se puede usar una vez.\n"+
				"Si no solicitaste este cambio, ignora este correo.\n"+
				"Tu contraseña actual sigue funcionando hasta que completes el cambio.\n",
			resetURL,
		),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode recovery email: %w", err)
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://api.brevo.com/v3/smtp/email",
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("create recovery email request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("api-key", apiKey)

	response, err := resetEmailHTTPClient.Do(request)
	if err != nil {
		return fmt.Errorf("request recovery email: %w", err)
	}
	defer response.Body.Close()

	// Drain a limited response without logging email content or tokens.
	_, _ = io.Copy(
		io.Discard,
		io.LimitReader(response.Body, 64*1024),
	)

	if response.StatusCode != http.StatusCreated {
		return &resetEmailAPIError{
			StatusCode: response.StatusCode,
		}
	}

	return nil
}

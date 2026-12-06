package auth

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"time"
)

func sendResetEmail(
	ctx context.Context,
	username string,
	password string,
	recipient string,
	resetURL string,
) error {
	const host = "smtp.gmail.com"

	connection, err := (&net.Dialer{
		Timeout: 5 * time.Second,
	}).DialContext(ctx, "tcp", host+":587")
	if err != nil {
		return err
	}
	defer connection.Close()

	deadline := time.Now().Add(10 * time.Second)
	if contextDeadline, ok := ctx.Deadline(); ok &&
		contextDeadline.Before(deadline) {
		deadline = contextDeadline
	}

	if err := connection.SetDeadline(deadline); err != nil {
		return err
	}

	client, err := smtp.NewClient(connection, host)
	if err != nil {
		return err
	}
	defer client.Close()

	if err := client.StartTLS(&tls.Config{
		ServerName: host,
		MinVersion: tls.VersionTLS12,
	}); err != nil {
		return err
	}

	if err := client.Auth(
		smtp.PlainAuth("", username, password, host),
	); err != nil {
		return err
	}

	if err := client.Mail(username); err != nil {
		return err
	}

	if err := client.Rcpt(recipient); err != nil {
		return err
	}

	writer, err := client.Data()
	if err != nil {
		return err
	}

	message := fmt.Sprintf(
		"From: FrameLog <%s>\r\n"+
			"To: %s\r\n"+
			"Subject: Restablece tu acceso a FrameLog\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=UTF-8\r\n"+
			"\r\n"+
			"Recibimos una solicitud para cambiar tu clave de FrameLog.\r\n"+
			"\r\n"+
			"Abre este enlace en los proximos 15 minutos:\r\n"+
			"%s\r\n"+
			"\r\n"+
			"El enlace solo se puede usar una vez.\r\n"+
			"Si no solicitaste este cambio, ignora este correo.\r\n"+
			"Tu clave actual sigue funcionando hasta que completes el cambio.\r\n",
		username,
		recipient,
		resetURL,
	)

	if _, err := writer.Write([]byte(message)); err != nil {
		_ = writer.Close()
		return err
	}

	if err := writer.Close(); err != nil {
		return err
	}

	// The server has accepted the message after Data.Close succeeds.
	_ = client.Quit()
	return nil
}

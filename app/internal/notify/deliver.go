package notify

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"mime"
	"net"
	"net/http"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/settings"
)

const (
	// deliveryTimeout bounds one email or webhook delivery, start to end.
	deliveryTimeout = 30 * time.Second
	dialTimeout     = 10 * time.Second
)

// sendEmail mails a notification to the configured address. With no host
// or no recipient there is nothing to do.
func sendEmail(ctx context.Context, cfg settings.NotifyConfig, n Notification) error {
	if cfg.SMTPHost == "" || cfg.SMTPToAddr == "" {
		return nil
	}
	from := cfg.SMTPFromAddr
	if from == "" {
		from = cfg.SMTPUsername
	}
	from, to := headerValue(from), headerValue(cfg.SMTPToAddr)
	addr := net.JoinHostPort(cfg.SMTPHost, strconv.Itoa(cfg.SMTPPort))

	ctx, cancel := context.WithTimeout(ctx, deliveryTimeout)
	defer cancel()
	conn, err := (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("dial %s: %w", addr, err)
	}
	defer conn.Close()
	// The deadline ends a server that stops answering; the watcher ends
	// the conversation when the dispatcher closes.
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	defer stop()

	tlsConfig := &tls.Config{ServerName: cfg.SMTPHost}
	if cfg.SMTPTLS {
		secured := tls.Client(conn, tlsConfig)
		if err := secured.HandshakeContext(ctx); err != nil {
			return fmt.Errorf("tls: %w", err)
		}
		conn = secured
	}
	client, err := smtp.NewClient(conn, cfg.SMTPHost)
	if err != nil {
		return fmt.Errorf("smtp: %w", err)
	}
	defer client.Close()
	if !cfg.SMTPTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsConfig); err != nil {
				return fmt.Errorf("starttls: %w", err)
			}
		}
	}
	if cfg.SMTPUsername != "" {
		if err := client.Auth(smtp.PlainAuth("", cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPHost)); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("smtp mail: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("smtp rcpt: %w", err)
	}
	body, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	if _, err := body.Write(emailMessage(from, to, n)); err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}
	if err := body.Close(); err != nil {
		return fmt.Errorf("smtp close: %w", err)
	}
	return client.Quit()
}

// emailMessage is the mail itself. The subject is a card's title, which
// anyone who can edit a card chooses: like the addresses it is kept to
// one line, and it is encoded, so it can never add a header.
func emailMessage(from, to string, n Notification) []byte {
	var msg bytes.Buffer
	fmt.Fprintf(&msg, "From: %s\r\n", headerValue(from))
	fmt.Fprintf(&msg, "To: %s\r\n", headerValue(to))
	fmt.Fprintf(&msg, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", headerValue(n.Title)))
	fmt.Fprintf(&msg, "Date: %s\r\n", n.CreatedAt.Format(time.RFC1123Z))
	msg.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n")
	msg.WriteString(strings.ReplaceAll(strings.ReplaceAll(n.Body, "\r\n", "\n"), "\n", "\r\n"))
	msg.WriteString("\r\n")
	return msg.Bytes()
}

// headerValue is text made safe for one header line.
func headerValue(text string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' {
			return ' '
		}
		return r
	}, text))
}

// sendWebhook posts a notification as JSON to the configured URL. With
// no URL there is nothing to do.
func sendWebhook(ctx context.Context, cfg settings.NotifyConfig, n Notification) error {
	if cfg.WebhookURL == "" {
		return nil
	}
	payload, err := json.Marshal(map[string]any{
		"title":      n.Title,
		"body":       n.Body,
		"source":     n.Source,
		"repo_id":    n.RepoID,
		"card_id":    n.CardID,
		"card_title": n.CardTitle,
		"timestamp":  n.CreatedAt.Format(time.RFC3339),
	})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, deliveryTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.WebhookURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "BRUV")
	if cfg.WebhookAuthHeader != "" {
		req.Header.Set("Authorization", cfg.WebhookAuthHeader)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("the webhook answered %s", resp.Status)
	}
	return nil
}

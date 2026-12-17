package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

func Send(ctx context.Context, message string) error {
	webhook := strings.TrimSpace(os.Getenv("DISCORD_WEBHOOK_URL"))
	host := strings.TrimSpace(os.Getenv("SMTP_HOST"))
	owner := strings.TrimSpace(os.Getenv("OWNER_EMAIL"))
	emailReady := host != "" && owner != "" && strings.TrimSpace(os.Getenv("SMTP_FROM")) != ""
	if webhook == "" && !emailReady {
		return errors.New("configure DISCORD_WEBHOOK_URL or SMTP_HOST, SMTP_FROM, and OWNER_EMAIL")
	}
	delivered := false
	var failures []string
	if webhook != "" {
		if err := sendDiscord(ctx, webhook, message); err != nil {
			failures = append(failures, "Discord: "+err.Error())
		} else {
			delivered = true
		}
	}
	if emailReady {
		if err := sendEmail(host, owner, message); err != nil {
			failures = append(failures, "email: "+err.Error())
		} else {
			delivered = true
		}
	}
	if delivered {
		return nil
	}
	return errors.New(strings.Join(failures, "; "))
}

func sendDiscord(ctx context.Context, webhook, message string) error {
	if !strings.HasPrefix(webhook, "https://") {
		return errors.New("webhook URL must use HTTPS")
	}
	body, _ := json.Marshal(map[string]string{"content": message})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 8 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("webhook returned %s", res.Status)
	}
	return nil
}

func sendEmail(host, owner, message string) error {
	if _, err := mail.ParseAddress(owner); err != nil {
		return errors.New("OWNER_EMAIL is not a valid email address")
	}
	port := strings.TrimSpace(os.Getenv("SMTP_PORT"))
	if port == "" {
		port = "587"
	}
	addr := net.JoinHostPort(host, port)
	from := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	fromAddress, err := mail.ParseAddress(from)
	if err != nil {
		return errors.New("SMTP_FROM is not a valid email address")
	}
	var auth smtp.Auth
	username, password := os.Getenv("SMTP_USERNAME"), os.Getenv("SMTP_PASSWORD")
	if username != "" || password != "" {
		auth = smtp.PlainAuth("", username, password, host)
	}
	body := "From: " + fromAddress.String() + "\r\nTo: " + owner + "\r\nSubject: New wishlist offer\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + message
	return smtp.SendMail(addr, auth, fromAddress.Address, []string{owner}, []byte(body))
}

func Configured() bool {
	return os.Getenv("DISCORD_WEBHOOK_URL") != "" || (os.Getenv("SMTP_HOST") != "" && os.Getenv("OWNER_EMAIL") != "" && os.Getenv("SMTP_FROM") != "")
}

func Port(value string) string {
	if value == "" {
		return strconv.Itoa(587)
	}
	return value
}

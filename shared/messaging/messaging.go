// Package messaging is the shared email + SMS client for all Perla services.
// It loads credentials from config/messaging.json (found by walking up from the
// working directory), so every app sends mail/SMS the same way.
//
//	m, _ := messaging.Load("")          // auto-find config/messaging.json
//	m.SendEmail("a@b.com", "נושא", "<p>שלום</p>")
//	m.SendSMS("972501234567", "הודעת בדיקה")
package messaging

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type SMTPConfig struct {
	Host           string `json:"host"`
	Port           int    `json:"port"`
	Domain         string `json:"domain"`
	Username       string `json:"username"`
	Password       string `json:"password"`
	Authentication string `json:"authentication"`
	STARTTLS       bool   `json:"starttls"`
	FromEmail      string `json:"from_email"`
	FromName       string `json:"from_name"`
}

type SMSConfig struct {
	Provider     string `json:"provider"`
	Endpoint     string `json:"endpoint"`
	Username     string `json:"username"`
	Token        string `json:"token"`
	Sender       string `json:"sender"`
	Signature    string `json:"signature"`
	MessageParam string `json:"message_param"`
}

type Config struct {
	SMTP SMTPConfig `json:"smtp"`
	SMS  SMSConfig  `json:"sms"`
}

// Load reads the messaging config. If path is empty it searches for
// "config/messaging.json" from the current dir upward (repo root).
func Load(path string) (*Config, error) {
	if path == "" {
		var err error
		path, err = find("config/messaging.json")
		if err != nil {
			return nil, err
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("messaging: read config: %w", err)
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("messaging: parse config: %w", err)
	}
	return &c, nil
}

func find(rel string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		p := filepath.Join(dir, rel)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("messaging: %s not found (searched up from working dir)", rel)
		}
		dir = parent
	}
}

// SendEmail sends an HTML email via the configured SMTP server (STARTTLS).
func (c *Config) SendEmail(to, subject, htmlBody string) error {
	s := c.SMTP
	if s.Host == "" {
		return errors.New("messaging: smtp host not configured")
	}
	from := s.FromEmail
	headers := map[string]string{
		"From":         fmt.Sprintf("%s <%s>", s.FromName, s.FromEmail),
		"To":           to,
		"Subject":      subject,
		"MIME-Version": "1.0",
		"Content-Type": `text/html; charset="UTF-8"`,
	}
	var msg strings.Builder
	for k, v := range headers {
		fmt.Fprintf(&msg, "%s: %s\r\n", k, v)
	}
	msg.WriteString("\r\n")
	msg.WriteString(htmlBody)

	addr := fmt.Sprintf("%s:%d", s.Host, s.Port)
	auth := smtp.PlainAuth("", s.Username, s.Password, s.Host)
	// net/smtp.SendMail upgrades to STARTTLS automatically when the server advertises it.
	return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg.String()))
}

// SendSMS sends an SMS via the configured provider (upsend / inforu gateway).
// Returns the raw provider response body.
func (c *Config) SendSMS(phone, message string) (string, error) {
	s := c.SMS
	if s.Endpoint == "" {
		return "", errors.New("messaging: sms endpoint not configured")
	}
	// keep only digits and commas (phone may contain RTL/format marks)
	var clean strings.Builder
	for _, r := range phone {
		if (r >= '0' && r <= '9') || r == ',' {
			clean.WriteRune(r)
		}
	}
	param := s.MessageParam
	if param == "" {
		param = "MessageString"
	}
	q := url.Values{}
	q.Set("UserName", s.Username)
	q.Set("sender", s.Sender)
	q.Set("ApiToken", s.Token)
	q.Set("CellNumber", clean.String())
	q.Set(param, message+s.Signature)

	resp, err := http.Get(s.Endpoint + "?" + q.Encode())
	if err != nil {
		return "", fmt.Errorf("messaging: sms request: %w", err)
	}
	defer resp.Body.Close()
	buf := make([]byte, 4096)
	n, _ := resp.Body.Read(buf)
	body := string(buf[:n])
	if resp.StatusCode >= 400 {
		return body, fmt.Errorf("messaging: sms http %d", resp.StatusCode)
	}
	return body, nil
}

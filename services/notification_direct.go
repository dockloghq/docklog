package services

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"docklog/models"
	"docklog/secrets"
)

// Channels that are no webhook: email, Telegram and ntfy.

const (
	defaultNtfyServer = "https://ntfy.sh"
	mailTimeout       = 20 * time.Second
)

// telegramAPI is changed by the tests.
var telegramAPI = "https://api.telegram.org"

// plainMessage is a notification as plain text, for channels without cards.
type plainMessage struct {
	Title, Text string
	// Priority is 2 (good news), 3 or 5, as in ntfy.
	Priority int
}

func auditMessage(event models.AuditNotificationEvent) plainMessage {
	title, _ := notificationPresentation(event)
	message := plainMessage{Title: title, Text: event.Message, Priority: 3}
	if message.Text == "" {
		message.Text = fmt.Sprintf("%s: %s", event.Action, event.Status)
	}
	return message
}

func alertMessage(alert models.AlertNotification) plainMessage {
	lines := []string{alert.Message, ""}
	if alert.Source != models.AlertSourceHost {
		lines = append(lines, "Container: "+alert.Container)
	}
	lines = append(lines, "Host: "+alert.Host, "Severity: "+alert.Severity, "Rule: "+alert.RuleID, alert.Timestamp.UTC().Format("2006-01-02 15:04:05 UTC"))
	subject := alert.Container
	if subject == "" {
		subject = alert.Host
	}
	message := plainMessage{Title: fmt.Sprintf("%s alert: %s", alert.Severity, subject), Text: strings.Join(lines, "\n"), Priority: 3}
	message.Title = strings.ToUpper(message.Title[:1]) + message.Title[1:]
	switch {
	case alert.Recovery:
		message.Title, message.Priority = "Recovered: "+subject, 2
	case alert.Severity == models.AlertSeverityCritical:
		message.Priority = 5
	}
	return message
}

// sendPlain delivers over a channel that is no webhook.
func (s *NotificationService) sendPlain(channelType string, config map[string]string, message plainMessage) error {
	switch channelType {
	case models.ChannelTypeEmail:
		return sendMail(config, message)
	case models.ChannelTypeTelegram:
		// Telegram refuses a text over 4096 characters.
		text := []rune(message.Title + "\n\n" + message.Text)
		return s.postJSON(telegramAPI+"/bot"+config["bot_token"]+"/sendMessage", "", map[string]any{
			"chat_id": config["chat_id"], "text": string(text[:min(len(text), 4000)]), "link_preview_options": map[string]any{"is_disabled": true},
		})
	case models.ChannelTypeNtfy:
		server := config["server_url"]
		if server == "" {
			server = defaultNtfyServer
		}
		return s.postJSON(server, config["access_token"], map[string]any{
			"topic": config["topic"], "title": message.Title, "message": message.Text, "priority": message.Priority,
		})
	}
	return fmt.Errorf("channel type %q is not available yet", channelType)
}

// postJSON sends a message. Its errors never contain the address, which can
// hold a secret, but the reason that the service gives.
func (s *NotificationService) postJSON(address, token string, payload map[string]any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	request, err := http.NewRequest(http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		return errors.New("the address is not valid")
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := s.httpClient.Do(request)
	if err != nil {
		return withoutAddress(err)
	}
	defer response.Body.Close()
	if response.StatusCode/100 == 2 {
		return nil
	}
	var answer struct {
		Description string `json:"description"` // Telegram
		Error       string `json:"error"`       // ntfy
	}
	_ = json.NewDecoder(http.MaxBytesReader(nil, response.Body, 16<<10)).Decode(&answer)
	if reason := answer.Description + answer.Error; reason != "" {
		return fmt.Errorf("refused: %s", reason)
	}
	return fmt.Errorf("the service answered with status %d", response.StatusCode)
}

func withoutAddress(err error) error {
	var wrapped *url.Error
	if errors.As(err, &wrapped) {
		return wrapped.Err
	}
	return err
}

func sendMail(config map[string]string, message plainMessage) error {
	port := config["smtp_port"]
	if port == "" {
		port = "587"
	}
	from, err := mail.ParseAddress(config["from_address"])
	if err != nil {
		return errors.New("the From address is not valid")
	}
	to, err := mail.ParseAddressList(config["to_addresses"])
	if err != nil {
		return errors.New("the recipients are not valid")
	}

	host := config["smtp_host"]
	ctx, cancel := context.WithTimeout(context.Background(), mailTimeout)
	defer cancel()
	encryption := &tls.Config{ServerName: host}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(mailTimeout))
	if port == "465" {
		conn = tls.Client(conn, encryption)
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if offered, _ := client.Extension("STARTTLS"); offered && port != "465" {
		if err := client.StartTLS(encryption); err != nil {
			return err
		}
	}
	if user := config["smtp_user"]; user != "" {
		// PlainAuth refuses to send the password without encryption.
		if err := client.Auth(smtp.PlainAuth("", user, config["smtp_password"], host)); err != nil {
			return err
		}
	}
	if err := client.Mail(from.Address); err != nil {
		return err
	}
	recipients := []string{}
	for _, address := range to {
		if err := client.Rcpt(address.Address); err != nil {
			return err
		}
		recipients = append(recipients, address.String())
	}
	body, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := body.Write(mailText(from.String(), strings.Join(recipients, ", "), message, time.Now())); err != nil {
		return err
	}
	if err := body.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func mailText(from, to string, message plainMessage, now time.Time) []byte {
	var out bytes.Buffer
	subject := strings.Join(strings.Fields("DockLog: "+message.Title), " ")
	fmt.Fprintf(&out, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\n", from, to, mime.QEncoding.Encode("utf-8", subject), now.Format(time.RFC1123Z))
	out.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\nAuto-Submitted: auto-generated\r\n\r\n")
	text := quotedprintable.NewWriter(&out)
	_, _ = text.Write([]byte(strings.ReplaceAll(message.Text, "\n", "\r\n") + "\r\n"))
	_ = text.Close()
	return out.Bytes()
}

var (
	telegramToken = regexp.MustCompile(`^[0-9]+:[A-Za-z0-9_-]+$`)
	telegramChat  = regexp.MustCompile(`^(-?[0-9]+|@[A-Za-z0-9_]+)$`)
	ntfyTopic     = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

// validateDirectChannel checks the fields that are filled in.
func validateDirectChannel(channelType string, config map[string]string) error {
	invalid := func(key string, valid func(string) bool) bool { return config[key] != "" && !valid(config[key]) }
	switch channelType {
	case models.ChannelTypeEmail:
		switch {
		case invalid("smtp_host", func(v string) bool { return !strings.ContainsAny(v, "/: \t") || net.ParseIP(v) != nil }):
			return errors.New("enter only the name of the SMTP server, such as smtp.example.com")
		case invalid("smtp_port", func(v string) bool { n, err := strconv.Atoi(v); return err == nil && n > 0 && n < 65536 }):
			return errors.New("the SMTP port is not valid")
		case invalid("from_address", func(v string) bool { _, err := mail.ParseAddress(v); return err == nil }):
			return errors.New("the From address is not valid")
		case invalid("to_addresses", func(v string) bool { _, err := mail.ParseAddressList(v); return err == nil }):
			return errors.New("the recipients are not valid. Separate them with commas")
		}
	case models.ChannelTypeTelegram:
		switch {
		case invalid("bot_token", telegramToken.MatchString):
			return errors.New("this does not look like a bot token from @BotFather")
		case invalid("chat_id", telegramChat.MatchString):
			return errors.New("the chat ID is a number, or @name for a public channel")
		}
	case models.ChannelTypeNtfy:
		switch {
		case invalid("topic", ntfyTopic.MatchString):
			return errors.New("the topic may have up to 64 letters, digits, - and _")
		case invalid("server_url", func(v string) bool {
			u, err := url.Parse(v)
			return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil
		}):
			return errors.New("the server address must start with https:// or http://")
		}
	}
	return nil
}

// sealedPrefix marks a secret that is encrypted in the database.
const sealedPrefix = "sealed:"

// sealChannelSecrets returns the values as they are saved.
func sealChannelSecrets(channelType string, config map[string]string) (map[string]string, error) {
	if !directChannel(channelType) {
		return config, nil
	}
	saved := maps.Clone(config)
	for _, key := range []string{"smtp_password", "bot_token", "access_token"} {
		if config[key] == "" {
			continue
		}
		sealed, err := secrets.Seal([]byte(config[key]), "channel "+key)
		if err != nil {
			return nil, err
		}
		saved[key] = sealedPrefix + sealed
	}
	return saved, nil
}

// openChannelSecret returns a saved value as it was entered, or "" if SECRET_KEY
// has changed since.
func openChannelSecret(key, value string) string {
	sealed, ok := strings.CutPrefix(value, sealedPrefix)
	if !ok {
		return value
	}
	secret, err := secrets.Open(sealed, "channel "+key)
	if err != nil {
		log.Printf("Notifications: the saved %s cannot be read, because SECRET_KEY has changed. Enter it again", key)
		return ""
	}
	return string(secret)
}

package services

import (
	"bufio"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"docklog/models"
)

func TestTelegramAndNtfy(t *testing.T) {
	var path, auth string
	var body map[string]any
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, auth, body = r.URL.Path, r.Header.Get("Authorization"), nil
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"description":"chat not found"}`)
	}))
	defer server.Close()
	old := telegramAPI
	telegramAPI = server.URL
	defer func() { telegramAPI = old }()

	service := NewNotificationService(nil)
	alert := models.AlertNotification{Severity: "critical", Container: "web", Host: "nas", Message: "web is down"}
	if err := service.deliverAlert("ntfy", map[string]string{"server_url": server.URL, "topic": "ops", "access_token": "tk"}, alert); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer tk" || body["topic"] != "ops" || body["priority"] != 5.0 || body["title"] != "Critical alert: web" {
		t.Errorf("ntfy got %q %v", auth, body)
	}

	telegram := map[string]string{"bot_token": "1:secret", "chat_id": "42"}
	if err := service.deliverAlert("telegram", telegram, alert); err != nil {
		t.Fatal(err)
	}
	if path != "/bot1:secret/sendMessage" || body["chat_id"] != "42" || !strings.Contains(body["text"].(string), "web is down") {
		t.Errorf("telegram got %q %v", path, body)
	}
	status = http.StatusBadRequest
	if err := service.deliverAlert("telegram", telegram, alert); err == nil || err.Error() != "refused: chat not found" {
		t.Errorf("got %v", err)
	}
	server.Close()
	if err := service.deliverAlert("telegram", telegram, alert); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("the error must not hold the token: %v", err)
	}
}

func TestMail(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	received := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		_, _ = io.WriteString(conn, "220 test\r\n")
		lines, all, data := bufio.NewScanner(conn), "", false
		for lines.Scan() {
			line := lines.Text()
			all += line + "\n"
			switch {
			case data && line == ".":
				data = false
				_, _ = io.WriteString(conn, "250 ok\r\n")
			case data:
			case line == "DATA":
				data = true
				_, _ = io.WriteString(conn, "354 go\r\n")
			case line == "QUIT":
				_, _ = io.WriteString(conn, "221 bye\r\n")
				received <- all
				return
			default:
				_, _ = io.WriteString(conn, "250 ok\r\n")
			}
		}
	}()
	host, port, _ := net.SplitHostPort(listener.Addr().String())
	err = sendMail(map[string]string{"smtp_host": host, "smtp_port": port, "from_address": "DockLog <d@example.com>", "to_addresses": "a@example.com, b@example.com"},
		plainMessage{Title: "web\r\nBcc: evil@example.com", Text: "größer"})
	if err != nil {
		t.Fatal(err)
	}
	got := <-received
	for _, want := range []string{"RCPT TO:<a@example.com>", "RCPT TO:<b@example.com>", "Subject: DockLog: web Bcc: evil@example.com\n", "gr=C3=B6=C3=9Fer"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestSecretsOfDirectChannelsAreSealed(t *testing.T) {
	saved, err := sealChannelSecrets("telegram", map[string]string{"bot_token": "1:secret", "chat_id": "42"})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(saved)
	if strings.Contains(string(data), "secret") {
		t.Errorf("saved as %s", data)
	}
	config, err := parseChannelConfig(string(data))
	if err != nil || config["bot_token"] != "1:secret" || config["chat_id"] != "42" {
		t.Errorf("read %v, %v", config, err)
	}
	service := NewNotificationService(nil)
	if !service.channelIsConfigured("telegram", config) || service.channelIsConfigured("telegram", map[string]string{"chat_id": "42"}) {
		t.Error("a channel is ready only with all required values")
	}
	if masked := service.maskChannelConfig("telegram", config); strings.Contains(masked["bot_token"], "1") || masked["chat_id"] != "42" {
		t.Errorf("shown as %v", masked)
	}
}

package notify

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

var ctx = context.Background()
var msg = Message{To: "C123", Subject: "Test", Text: "hello"}

func server(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s.URL
}

func TestSlack(t *testing.T) {
	var auth string
	var body map[string]any
	slackURL = server(t, func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = io.WriteString(w, `{"ok":true}`)
	})
	if err := Send(ctx, "slack", Config{}, "xoxb-1", msg); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer xoxb-1" || body["channel"] != "C123" || !strings.Contains(fmt.Sprint(body["text"]), "hello") {
		t.Fatalf("auth=%q body=%v", auth, body)
	}
	slackURL = server(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"ok":false,"error":"channel_not_found"}`)
	})
	if err := Send(ctx, "slack", Config{}, "xoxb-1", msg); err == nil || !strings.Contains(err.Error(), "channel_not_found") {
		t.Fatalf("err = %v", err)
	}
}

func TestTelegramHidesTheToken(t *testing.T) {
	var path string
	telegramURL = server(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(401)
	})
	err := Send(ctx, "telegram", Config{}, "123:SECRET", msg)
	if path != "/bot123:SECRET/sendMessage" || err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("path=%q err=%v", path, err)
	}
	telegramURL = "http://127.0.0.1:1"
	if err := Send(ctx, "telegram", Config{}, "123:SECRET", msg); err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("network err = %v", err)
	}
}

func TestWebhookSignsTheBodyAndDoesNotFollowRedirects(t *testing.T) {
	var signature string
	var body []byte
	url := server(t, func(w http.ResponseWriter, r *http.Request) {
		signature = r.Header.Get("X-Seriema-Signature")
		body, _ = io.ReadAll(r.Body)
	})
	if err := Send(ctx, "webhook", Config{URL: url}, "k", msg); err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte("k"))
	mac.Write(body)
	if signature != "sha256="+hex.EncodeToString(mac.Sum(nil)) {
		t.Fatalf("signature = %q", signature)
	}
	moved := server(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, url, 302) })
	if err := Send(ctx, "webhook", Config{URL: moved}, "k", msg); err == nil {
		t.Fatal("followed a redirect")
	}
}

func TestBlocksLinkLocal(t *testing.T) {
	err := Send(ctx, "webhook", Config{URL: "http://169.254.169.254/latest"}, "k", msg)
	if err == nil || !strings.Contains(err.Error(), "blocked address") {
		t.Fatalf("err = %v", err)
	}
}

// A minimal SMTP server that records the DATA section.
func smtpServer(t *testing.T) (int, <-chan string) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	got := make(chan string, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := bufio.NewReader(c)
		reply := func(s string) { _, _ = io.WriteString(c, s+"\r\n") }
		reply("220 ok")
		data, inData := strings.Builder{}, false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			switch {
			case inData && line == ".\r\n":
				inData = false
				got <- data.String()
				reply("250 ok")
			case inData:
				data.WriteString(line)
			case strings.HasPrefix(line, "DATA"):
				inData = true
				reply("354 go")
			case strings.HasPrefix(line, "QUIT"):
				reply("221 bye")
				return
			default:
				reply("250 ok")
			}
		}
	}()
	_, port, _ := net.SplitHostPort(l.Addr().String())
	n, _ := strconv.Atoi(port)
	return n, got
}

func TestSMTP(t *testing.T) {
	port, got := smtpServer(t)
	cfg := Config{Host: "127.0.0.1", Port: port, TLS: "none", From: "oncall@example.com"}
	if err := Send(ctx, "smtp", cfg, "", Message{To: "ana@example.com", Subject: "Alerta é", Text: "hello"}); err != nil {
		t.Fatal(err)
	}
	data := <-got
	if !strings.Contains(data, "To: ana@example.com") || !strings.Contains(data, "hello") {
		t.Fatalf("data = %q", data)
	}
	if err := Send(ctx, "smtp", cfg, "", Message{To: "a@b.test\r\nBcc: x@y.test", Text: "x"}); err == nil {
		t.Fatal("header injection accepted")
	}
}

func TestValidate(t *testing.T) {
	for kind, bad := range map[string]Config{
		"webhook": {URL: "file:///etc/passwd"},
		"smtp":    {Host: "mail", Port: 0, TLS: "starttls", From: "a@b.test"},
		"fax":     {},
	} {
		if Validate(kind, bad) == nil {
			t.Errorf("%s accepted %+v", kind, bad)
		}
	}
}

func TestResend(t *testing.T) {
	var auth string
	var body map[string]any
	resendURL = server(t, func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&body)
	})
	cfg := Config{From: "Seriema <oncall@example.com>"}
	to := Message{To: "ana@example.com", Subject: "Test", Text: "hello"}
	if err := Send(ctx, "resend", cfg, "re_123456789", to); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer re_123456789" || body["from"] != cfg.From || body["text"] != "hello" ||
		body["to"].([]any)[0] != "ana@example.com" {
		t.Fatalf("auth=%q body=%v", auth, body)
	}
	resendURL = server(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(403)
		_, _ = io.WriteString(w, `{"message":"The example.com domain is not verified"}`)
	})
	if err := Send(ctx, "resend", cfg, "re_123456789", to); err == nil || !strings.Contains(err.Error(), "not verified") {
		t.Fatalf("err = %v", err)
	}
	if Validate("resend", Config{}) == nil {
		t.Fatal("sender is required")
	}
}

// For these the webhook address is the secret.
func TestChatWebhooks(t *testing.T) {
	var body string
	url := server(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = io.WriteString(w, `{"success":true}`)
	}) + "/hooks/SECRET-TOKEN"
	for kind, want := range map[string]string{
		"discord":    `"allowed_mentions":{"parse":[]}`,
		"rocketchat": `"text":"*Test*\nhello"`,
		"teams":      `"contentType":"application/vnd.microsoft.card.adaptive"`,
	} {
		if err := Send(ctx, kind, Config{}, url, msg); err != nil {
			t.Fatal(kind, err)
		}
		if !strings.Contains(body, want) || !strings.Contains(body, "hello") {
			t.Errorf("%s sent %s", kind, body)
		}
		err := Send(ctx, kind, Config{}, "http://127.0.0.1:1/hooks/SECRET-TOKEN", msg)
		if err == nil || strings.Contains(err.Error(), "SECRET") {
			t.Errorf("%s leaks the address: %v", kind, err)
		}
		if ValidateSecret(kind, "file:///etc/passwd") == nil {
			t.Errorf("%s accepted a file address", kind)
		}
	}
	refused := server(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"success":false}`)
	})
	if Send(ctx, "rocketchat", Config{}, refused, msg) == nil {
		t.Error("rocket.chat refusal ignored")
	}
	long := Message{Subject: "s", Text: strings.Repeat("é", 3000)}
	if err := Send(ctx, "discord", Config{}, url, long); err != nil || strings.Count(body, "é") > 2000 {
		t.Errorf("discord limit: %v, %d", err, strings.Count(body, "é"))
	}
}

// Package notify delivers one message through a provider.
package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var ErrInvalid = errors.New("invalid provider configuration")

var Kinds = []string{"slack", "telegram", "smtp", "resend", "discord", "rocketchat", "teams", "webhook", "twilio"}

// Variables so tests can point them at fake servers.
var (
	slackURL    = "https://slack.com/api/chat.postMessage"
	telegramURL = "https://api.telegram.org"
	resendURL   = "https://api.resend.com/emails"
)

type Config struct {
	Host string `json:"host,omitempty"`
	Port int    `json:"port,omitempty"`
	TLS  string `json:"tls,omitempty"` // starttls, tls or none
	User string `json:"user,omitempty"`
	From string `json:"from,omitempty"`
	URL  string `json:"url,omitempty"`
	// Buttons turns on acknowledge and close inside Slack and Telegram.
	Buttons bool `json:"buttons,omitempty"`
}

type Message struct {
	To, Subject, Text string
	Buttons           []Button
	// Lang and Callback are for calls: the voice used and where a key goes.
	Lang, Callback string
}

const timeout = 10 * time.Second

// Private networks are allowed (the install is self-hosted); link-local is
// not, because cloud metadata services live there.
var dialer = &net.Dialer{Timeout: timeout, Control: func(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.IsLinkLocalUnicast() || ip.IsMulticast() || ip.IsUnspecified() {
		return errors.New("blocked address")
	}
	return nil
}}

var client = &http.Client{
	Timeout:       timeout,
	Transport:     &http.Transport{DialContext: dialer.DialContext},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func Validate(kind string, c Config) error {
	ok := slices.Contains(Kinds, kind)
	switch kind {
	case "twilio":
		ok = accountSID.MatchString(c.User) && phone.MatchString(c.From)
	case "resend":
		_, err := mail.ParseAddress(c.From)
		ok = err == nil
	case "webhook":
		u, err := url.Parse(c.URL)
		ok = err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
	case "smtp":
		_, err := mail.ParseAddress(c.From)
		ok = err == nil && c.Host != "" && c.Port > 0 && c.Port < 65536 &&
			slices.Contains([]string{"starttls", "tls", "none"}, c.TLS)
	}
	if !ok {
		return ErrInvalid
	}
	return nil
}

// secretURL lists the providers whose secret is the webhook address itself.
var secretURL = []string{"discord", "rocketchat", "teams"}

func webURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// ValidateSecret checks a secret before it is saved.
func ValidateSecret(kind, secret string) error {
	if slices.Contains(secretURL, kind) && !webURL(secret) {
		return ErrInvalid
	}
	return nil
}

func Send(ctx context.Context, kind string, c Config, secret string, m Message) error {
	_, err := Post(ctx, kind, c, secret, m)
	return err
}

// Post is Send that also returns a reference to the chat message, so that it
// can be edited later. The secret never appears in the returned error.
func Post(ctx context.Context, kind string, c Config, secret string, m Message) (string, error) {
	// One Twilio account serves both texts and calls; a test sends a text.
	if kind == "sms" || kind == "voice" || kind == "twilio" {
		if err := Validate("twilio", c); err != nil {
			return "", err
		}
		return twilioSend(ctx, kind, c, secret, m)
	}
	if err := Validate(kind, c); err != nil {
		return "", err
	}
	if err := ValidateSecret(kind, secret); err != nil {
		return "", err
	}
	var err error
	var ref string
	switch kind {
	case "slack":
		var channel, ts string
		if channel, ts, err = slackCall(ctx, slackURL, secret, slackPayload(m.To, m)); ts != "" {
			ref = channel + "/" + ts
		}
	case "telegram":
		p := map[string]any{"chat_id": m.To, "text": m.Subject + "\n" + m.Text}
		if len(m.Buttons) > 0 {
			p["reply_markup"] = telegramMarkup(m.Buttons)
		}
		var res telegramResult
		if res, err = telegramCall(ctx, secret, "sendMessage", p); res.Result.MessageID != 0 {
			ref = fmt.Sprintf("%d/%d", res.Result.Chat.ID, res.Result.MessageID)
		}
	case "webhook":
		_, err = post(ctx, c.URL, map[string]string{"subject": m.Subject, "text": m.Text},
			func(h http.Header, body []byte) {
				mac := hmac.New(sha256.New, []byte(secret))
				mac.Write(body)
				h.Set("X-Seriema-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
			})
	case "discord", "rocketchat", "teams":
		err = sendChat(ctx, kind, secret, m)
	case "resend":
		err = sendResend(ctx, c, secret, m)
	case "smtp":
		err = sendSMTP(ctx, c, secret, m)
	}
	// Short strings are not masked: replacing them would garble the message.
	if err != nil && len(secret) >= 8 {
		return "", errors.New(strings.ReplaceAll(err.Error(), secret, "***"))
	}
	return ref, err
}

func post(ctx context.Context, target string, payload any, sign func(http.Header, []byte)) ([]byte, error) {
	return postWith(ctx, client, target, payload, sign)
}

func postWith(ctx context.Context, hc *http.Client, target string, payload any, sign func(http.Header, []byte)) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("invalid address")
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if sign != nil {
		sign(req.Header, body)
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return out, fmt.Errorf("unexpected status %d", res.StatusCode)
	}
	return out, nil
}

// Discord rejects longer messages.
const discordLimit = 2000

func sendChat(ctx context.Context, kind, target string, m Message) error {
	var payload any
	switch kind {
	case "discord":
		content := []rune("**" + m.Subject + "**\n" + m.Text)
		content = content[:min(len(content), discordLimit)]
		// Text from an alert must not be able to ping everyone.
		payload = map[string]any{"content": string(content), "allowed_mentions": map[string]any{"parse": []string{}}}
	case "rocketchat":
		payload = map[string]string{"text": "*" + m.Subject + "*\n" + m.Text}
	case "teams":
		// The Adaptive Card message that Teams workflow webhooks expect.
		block := func(text, weight string) map[string]any {
			return map[string]any{"type": "TextBlock", "text": text, "weight": weight, "wrap": true}
		}
		payload = map[string]any{"type": "message", "attachments": []any{map[string]any{
			"contentType": "application/vnd.microsoft.card.adaptive",
			"content": map[string]any{"type": "AdaptiveCard", "version": "1.4",
				"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
				"body":    []any{block(m.Subject, "Bolder"), block(m.Text, "Default")}},
		}}}
	}
	out, err := post(ctx, target, payload, nil)
	// The address carries the token, so it is dropped from network errors.
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	if err != nil {
		return err
	}
	var res struct{ Success *bool }
	if kind == "rocketchat" && json.Unmarshal(out, &res) == nil && res.Success != nil && !*res.Success {
		return errors.New("rocket.chat refused the message")
	}
	return nil
}

func sendResend(ctx context.Context, c Config, key string, m Message) error {
	out, err := post(ctx, resendURL,
		map[string]any{"from": c.From, "to": []string{m.To}, "subject": m.Subject, "text": m.Text},
		func(h http.Header, _ []byte) { h.Set("Authorization", "Bearer "+key) })
	// The reason (an unverified domain, say) is what the administrator needs.
	var res struct{ Message string }
	if err != nil && json.Unmarshal(out, &res) == nil && res.Message != "" {
		return fmt.Errorf("resend: %s", res.Message)
	}
	return err
}

func sendSMTP(ctx context.Context, c Config, password string, m Message) error {
	from, err := mail.ParseAddress(c.From)
	if err != nil {
		return ErrInvalid
	}
	to, err := mail.ParseAddress(m.To)
	if err != nil || strings.ContainsAny(m.To+m.Subject, "\r\n") {
		return errors.New("invalid recipient or subject")
	}
	address := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))
	tlsConfig := &tls.Config{ServerName: c.Host}
	if c.TLS == "tls" {
		conn = tls.Client(conn, tlsConfig)
	}
	cl, err := smtp.NewClient(conn, c.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer cl.Close()
	if c.TLS == "starttls" {
		if err := cl.StartTLS(tlsConfig); err != nil {
			return err
		}
	}
	if c.User != "" {
		if err := cl.Auth(smtp.PlainAuth("", c.User, password, c.Host)); err != nil {
			return err
		}
	}
	if err := cl.Mail(from.Address); err != nil {
		return err
	}
	if err := cl.Rcpt(to.Address); err != nil {
		return err
	}
	w, err := cl.Data()
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\n"+
		"Content-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
		from.String(), to.Address, mime.QEncoding.Encode("utf-8", m.Subject),
		time.Now().Format(time.RFC1123Z), m.Text)
	if err := w.Close(); err != nil {
		return err
	}
	return cl.Quit()
}

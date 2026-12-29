package notify

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

var twilioURL = "https://api.twilio.com"

var (
	accountSID = regexp.MustCompile(`^AC[0-9a-zA-Z]{32}$`)
	phone      = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
)

// Phone reports whether s is a number in international format.
func Phone(s string) bool { return phone.MatchString(s) }

// Voices maps the interface language to the one that reads the call.
func voiceLanguage(lang string) string {
	switch {
	case strings.HasPrefix(lang, "pt"):
		return "pt-BR"
	case strings.HasPrefix(lang, "es"):
		return "es-ES"
	}
	return "en-US"
}

// TwiML builds what Twilio says on a call. With an action address it also
// waits for a key.
func TwiML(lang, text, action string) string {
	esc := func(s string) string {
		var b strings.Builder
		_ = xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	say := `<Say language="` + voiceLanguage(lang) + `">` + esc(text) + `</Say>`
	if action != "" {
		// Said twice, so that someone who was asleep can still follow.
		say = `<Gather numDigits="1" timeout="8" action="` + esc(action) + `">` + say + `<Pause length="2"/>` + say + `</Gather>`
	}
	return `<?xml version="1.0" encoding="UTF-8"?><Response>` + say + `</Response>`
}

// TwilioSignature is what Twilio sends in X-Twilio-Signature.
func TwilioSignature(token, address string, form url.Values) string {
	keys := make([]string, 0, len(form))
	for k := range form {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	mac := hmac.New(sha1.New, []byte(token))
	mac.Write([]byte(address))
	for _, k := range keys {
		for _, v := range form[k] {
			mac.Write([]byte(k + v))
		}
	}
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// twilioSend texts or calls a number. It returns what a reply will refer to:
// the number for SMS, the call for voice.
func twilioSend(ctx context.Context, kind string, c Config, token string, m Message) (string, error) {
	if !phone.MatchString(m.To) {
		return "", fmt.Errorf("twilio: %q is not a number like +5511999998888", m.To)
	}
	resource, form := "Messages.json", url.Values{"To": {m.To}, "From": {c.From}}
	if kind == "voice" {
		resource = "Calls.json"
		form.Set("Twiml", TwiML(m.Lang, m.Text, m.Callback))
	} else {
		form.Set("Body", m.Text)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		twilioURL+"/2010-04-01/Accounts/"+c.User+"/"+resource, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(c.User, token)
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("twilio: %w", err)
	}
	defer res.Body.Close()
	var out struct {
		SID     string `json:"sid"`
		Message string `json:"message"`
	}
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	_ = json.Unmarshal(body, &out)
	if res.StatusCode >= 300 {
		return "", fmt.Errorf("twilio: %d %s", res.StatusCode, out.Message)
	}
	if kind == "voice" {
		return out.SID, nil
	}
	return m.To, nil
}

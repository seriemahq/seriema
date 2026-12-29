package api

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/seriemahq/seriema/internal/notify"
)

func TestSMSReply(t *testing.T) {
	for body, want := range map[string]bool{"12a": true, " 12 C ": true, "a": false, "12": false, "12x": false} {
		if got := smsReply.MatchString(body); got != want {
			t.Errorf("%q: %v", body, got)
		}
	}
}

func TestTextedReplyAcknowledges(t *testing.T) {
	a, _, serviceID, _ := withService(t)
	me := a.expect(200, "GET", "/api/me", nil)["id"].(string)
	id := a.expect(201, "POST", "/api/alerts",
		map[string]any{"serviceId": serviceID, "title": "Help", "priority": 2})["id"].(string)
	a.expect(204, "PUT", "/api/settings", map[string]any{"organization": "Acme", "publicUrl": "https://seriema.example.com",
		"language": "en", "timezone": "UTC", "emailProvider": ""})
	a.expect(204, "PUT", "/api/providers/twilio", map[string]any{"enabled": true, "secret": "token",
		"config": map[string]any{"user": "AC" + strings.Repeat("0", 32), "from": "+15550001111"}})
	var code string
	ctx, number := context.Background(), "+5511999998888"
	if _, err := a.pool.Exec(ctx, `INSERT INTO contact_methods (user_id, kind, address, verified_at)
		VALUES ($1, 'sms', $2, now())`, me, number); err != nil {
		t.Fatal(err)
	}
	if err := a.pool.QueryRow(ctx, `INSERT INTO notifications (alert_id, user_id, kind, provider, address, lang, run_at, status, external_ref)
		VALUES ($1, $2, 'alert', 'sms', $3, 'en', now(), 'sent', $3) RETURNING code::text`, id, me, number).Scan(&code); err != nil {
		t.Fatal(err)
	}
	send := func(body, signature string) (int, string) {
		form := url.Values{"From": {number}, "Body": {body}}
		if signature == "" {
			signature = notify.TwilioSignature("token", "https://seriema.example.com/api/twilio/sms", form)
		}
		req, _ := http.NewRequest("POST", a.url+"/api/twilio/sms", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-Twilio-Signature", signature)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(out)
	}
	status := func() any { return a.expect(200, "GET", "/api/alerts/"+id, nil)["alert"].(map[string]any)["status"] }

	if got, _ := send(code+"a", "forged"); got != 403 || status() != "open" {
		t.Fatal("a forged request was accepted", got)
	}
	if got, out := send(code+"a", ""); got != 200 || status() != "acked" {
		t.Fatal(got, out, status())
	}
	send("STOP", "")
	var stopped bool
	if err := a.pool.QueryRow(ctx, "SELECT stopped_at IS NOT NULL FROM contact_methods WHERE address = $1", number).Scan(&stopped); err != nil || !stopped {
		t.Fatal("STOP ignored", err)
	}
}

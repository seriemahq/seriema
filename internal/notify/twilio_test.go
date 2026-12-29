package notify

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestTwilio(t *testing.T) {
	var path, body, user string
	twilioURL = server(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		user, _, _ = r.BasicAuth()
		_ = r.ParseForm()
		body = r.PostForm.Get("Body") + r.PostForm.Get("Twiml")
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"sid":"CA1"}`))
	})
	sid := "AC" + strings.Repeat("0", 32)
	c := Config{User: sid, From: "+15550001111"}
	ctx := context.Background()

	ref, err := Post(ctx, "sms", c, "token", Message{To: "+5511999998888", Text: "disk full"})
	if err != nil || ref != "+5511999998888" || body != "disk full" || user != sid || !strings.HasSuffix(path, "/Messages.json") {
		t.Fatal(ref, err, body, path)
	}
	ref, err = Post(ctx, "voice", c, "token", Message{To: "+5511999998888", Text: "a < b", Lang: "pt-BR", Callback: "https://x/api?n=1"})
	if err != nil || ref != "CA1" || !strings.Contains(body, `language="pt-BR">a &lt; b</Say>`) || !strings.Contains(body, "<Gather") {
		t.Fatal(ref, err, body)
	}
	if _, err := Post(ctx, "sms", c, "token", Message{To: "11999998888"}); err == nil {
		t.Fatal("a local number was accepted")
	}
}

func TestTwilioSignature(t *testing.T) {
	// The example published in Twilio's request validation guide.
	form := url.Values{"CallSid": {"CA1234567890ABCDE"}, "Caller": {"+14158675309"}, "Digits": {"1234"},
		"From": {"+14158675309"}, "To": {"+18005551212"}}
	got := TwilioSignature("12345", "https://mycompany.com/myapp.php?foo=1&bar=2", form)
	if got != "RSOYDt4T1cUTdK1PDd93/VVr8B8=" {
		t.Fatal(got)
	}
}

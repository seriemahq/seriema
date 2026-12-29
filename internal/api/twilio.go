package api

import (
	"context"
	"crypto/subtle"
	"encoding/xml"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/seriemahq/seriema/internal/chat"
	"github.com/seriemahq/seriema/internal/notify"
)

var (
	smsReply = regexp.MustCompile(`(?i)^\s*([0-9]{1,9})\s*([ac])\s*$`)
	stopping = []string{"STOP", "STOPALL", "UNSUBSCRIBE", "CANCEL", "END", "QUIT"}
	starting = []string{"START", "UNSTOP", "YES"}
)

// fromTwilio checks the signature, which covers the public address and the form.
func (s *server) fromTwilio(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		return errInvalid
	}
	g, err := s.Settings.General(r.Context())
	if err != nil {
		return err
	}
	token, err := s.Settings.TwilioToken(r.Context())
	if err != nil || token == "" || g.PublicURL == "" {
		return errForbidden
	}
	want := notify.TwilioSignature(token, strings.TrimRight(g.PublicURL, "/")+r.URL.RequestURI(), r.PostForm)
	if subtle.ConstantTimeCompare([]byte(want), []byte(r.Header.Get("X-Twilio-Signature"))) != 1 {
		return errForbidden
	}
	return nil
}

func (s *server) say(ctx context.Context, lang, key string) string {
	return s.Catalog.T(lang, "msg.reply."+key)
}

// languageOf is the language of whoever owns the number.
func (s *server) languageOf(ctx context.Context, number string) string {
	lang, err := s.Contacts.Language(ctx, number)
	if err != nil || lang == "" {
		return s.DefaultLanguage
	}
	return lang
}

func twiml(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	_, _ = w.Write([]byte(body))
}

func message(w http.ResponseWriter, text string) {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(text))
	twiml(w, `<?xml version="1.0" encoding="UTF-8"?><Response><Message>`+b.String()+`</Message></Response>`)
}

func (s *server) smsReceived(w http.ResponseWriter, r *http.Request) error {
	if err := s.fromTwilio(w, r); err != nil {
		return err
	}
	ctx, from, body := r.Context(), r.PostForm.Get("From"), r.PostForm.Get("Body")
	lang := s.languageOf(ctx, from)
	word := strings.ToUpper(strings.TrimSpace(body))
	if stop := slices.Contains(stopping, word); stop || slices.Contains(starting, word) {
		if err := s.Contacts.Stop(ctx, "sms", from, stop); err != nil {
			return err
		}
		key := "started"
		if stop {
			key = "stopped"
		}
		message(w, s.say(ctx, lang, key))
		return nil
	}
	m := smsReply.FindStringSubmatch(body)
	if m == nil {
		message(w, s.say(ctx, lang, "sms_help"))
		return nil
	}
	id, err := s.Queue.ByCode(ctx, "sms", from, m[1])
	if err != nil {
		return err
	}
	action := map[string]string{"a": "ack", "c": "close"}[strings.ToLower(m[2])]
	message(w, s.Actions.Do(ctx, chat.Press{Provider: "sms", User: from, Ref: from, ID: id, Action: action}))
	return nil
}

func (s *server) keyPressed(w http.ResponseWriter, r *http.Request) error {
	if err := s.fromTwilio(w, r); err != nil {
		return err
	}
	ctx, number := r.Context(), r.PostForm.Get("To")
	lang := s.languageOf(ctx, number)
	var text string
	switch digit := r.PostForm.Get("Digits"); digit {
	case "4", "6":
		action := map[string]string{"4": "ack", "6": "close"}[digit]
		text = s.Actions.Do(ctx, chat.Press{Provider: "voice", User: number,
			Ref: r.PostForm.Get("CallSid"), ID: r.URL.Query().Get("n"), Action: action})
	case "9":
		if err := s.Contacts.Stop(ctx, "voice", number, true); err != nil {
			return err
		}
		text = s.say(ctx, lang, "stopped_voice")
	default:
		text = s.say(ctx, lang, "failed")
	}
	twiml(w, notify.TwiML(lang, text, ""))
	return nil
}

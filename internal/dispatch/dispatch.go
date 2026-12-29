// Package dispatch writes the message for a queued item and sends it.
package dispatch

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/seriemahq/seriema/internal/ack"
	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/i18n"
	"github.com/seriemahq/seriema/internal/notify"
	"github.com/seriemahq/seriema/internal/outbox"
	"github.com/seriemahq/seriema/internal/settings"
)

type Dispatcher struct {
	Queue           *outbox.Store
	Settings        *settings.Store
	Alerts          *alert.Store
	Links           *ack.Signer // nil without a secret key
	Catalog         *i18n.Catalog
	DefaultLanguage string
}

func (d *Dispatcher) text(lang, key string, pairs ...string) string {
	return strings.NewReplacer(pairs...).Replace(d.Catalog.T(lang, key))
}

// Run sends everything that is due, then brings chat messages up to date.
func (d *Dispatcher) Run(ctx context.Context, now time.Time) error {
	for {
		job, ok, err := d.Queue.Claim(ctx, now)
		if err != nil {
			return err
		}
		if !ok {
			return d.edits(ctx, now)
		}
		var ref string
		m, err := d.message(ctx, job, now)
		if err == nil {
			ref, err = d.Settings.Deliver(ctx, job.Provider, m)
		}
		if err == nil && ref != "" {
			if err := d.Queue.SetRef(ctx, job.ID, ref); err != nil {
				return err
			}
		}
		if err := d.Queue.Finish(ctx, now, job, err); err != nil {
			return err
		}
	}
}

func (d *Dispatcher) message(ctx context.Context, j outbox.Job, now time.Time) (notify.Message, error) {
	g, err := d.Settings.General(ctx)
	if err != nil {
		return notify.Message{}, err
	}
	base := strings.TrimRight(g.PublicURL, "/")
	link := func(path string) string {
		if base == "" {
			return ""
		}
		return "\n" + base + path
	}
	m := notify.Message{To: j.Address, Lang: j.Lang}
	voice := j.Provider == "voice"
	if j.Kind == "oncall" {
		m.Subject, m.Text = j.Body, j.Body
		return m, nil
	}
	if n := len(j.Also) + 1; n > 1 {
		m.Subject = d.text(j.Lang, "msg.summary", "{count}", strconv.Itoa(n))
		m.Text = m.Subject
		if !voice {
			m.Text += link("/alerts")
		}
		return m, nil
	}
	a, _, err := d.Alerts.Get(ctx, j.AlertID)
	if err != nil {
		return m, err
	}
	pairs := []string{"{title}", a.Title, "{priority}", strconv.Itoa(a.Priority), "{service}", a.ServiceName, "{team}", a.TeamName}
	if j.Kind == "change" {
		m.Subject = d.text(j.Lang, "msg."+a.Status, pairs...)
		m.Text = m.Subject + link("/alerts/"+a.ID)
		return m, nil
	}
	m.Subject = d.text(j.Lang, "msg.alert.subject", pairs...)
	path := "/alerts/" + a.ID
	if j.UserID != "" && d.Links != nil {
		path = "/a/" + d.Links.Sign(a.ID, j.UserID, now.Add(24*time.Hour))
	}
	m.Text = d.text(j.Lang, "msg.alert.text", pairs...) + link(path)
	switch {
	case voice:
		// A call reads words, not addresses.
		m.Text = d.text(j.Lang, "msg.voice.alert", pairs...)
		if base != "" && a.Status != "closed" {
			m.Callback = base + "/api/twilio/voice?n=" + j.ID
			m.Text += " " + d.text(j.Lang, "msg.voice.prompt")
		}
	case j.Provider == "sms" && base != "" && a.Status != "closed":
		m.Text += "\n" + d.text(j.Lang, "msg.sms.reply", "{code}", strconv.Itoa(j.Code))
	}
	m.Buttons = d.buttons(j.Lang, j.ID, a.Status)
	return m, nil
}

// SendCode delivers a verification code right away.
func (d *Dispatcher) SendCode(ctx context.Context, kind, address, code, lang string) error {
	if kind == "voice" {
		code = strings.Join(strings.Split(code, ""), ". ") + "." // read digit by digit
	}
	_, err := d.Settings.Deliver(ctx, kind, notify.Message{To: address, Lang: lang,
		Subject: d.text(lang, "msg.code.subject"), Text: d.text(lang, "msg.code.text", "{code}", code)})
	return err
}

func (d *Dispatcher) buttons(lang, id, status string) []notify.Button {
	var out []notify.Button
	if status == "open" {
		out = append(out, notify.Button{Label: d.text(lang, "msg.button.ack"), Action: "ack", ID: id})
	}
	if status != "closed" {
		out = append(out, notify.Button{Label: d.text(lang, "msg.button.close"), Action: "close", ID: id})
	}
	return out
}

func (d *Dispatcher) edits(ctx context.Context, now time.Time) error {
	for {
		e, ok, err := d.Queue.ClaimEdit(ctx, now)
		if err != nil || !ok {
			return err
		}
		a, _, err := d.Alerts.Get(ctx, e.AlertID)
		if err != nil {
			return err
		}
		pairs := []string{"{title}", a.Title, "{priority}", strconv.Itoa(a.Priority), "{service}", a.ServiceName, "{team}", a.TeamName}
		subject := d.text(e.Lang, "msg.alert.subject", pairs...)
		if a.Status != "open" {
			subject = d.text(e.Lang, "msg."+a.Status, pairs...)
		}
		m := notify.Message{Subject: subject, Text: d.text(e.Lang, "msg.alert.text", pairs...), Buttons: d.buttons(e.Lang, e.ID, a.Status)}
		editErr := d.Settings.EditMessage(ctx, e.Provider, e.Ref, m)
		if err := d.Queue.Edited(ctx, e.ID, a.Status, editErr); err != nil {
			return err
		}
	}
}

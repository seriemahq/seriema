// Package ical writes the small part of RFC 5545 that calendar feeds need.
package ical

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Event struct {
	UID, Summary string
	Start, End   time.Time
	Reminders    []int32 // minutes before the start
}

var escape = strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", `\n`)

// fold breaks a line at 75 octets without splitting a character.
func fold(b *strings.Builder, line string) {
	limit := 75
	for len(line) > limit {
		cut := limit
		for !utf8.RuneStart(line[cut]) {
			cut--
		}
		b.WriteString(line[:cut] + "\r\n ")
		line = line[cut:]
		limit = 74 // the leading space counts
	}
	b.WriteString(line + "\r\n")
}

func Write(name string, now time.Time, events []Event) string {
	const stamp = "20060102T150405Z"
	var b strings.Builder
	for _, l := range []string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Seriema//On call//EN", "CALSCALE:GREGORIAN"} {
		fold(&b, l)
	}
	fold(&b, "X-WR-CALNAME:"+escape.Replace(name))
	for _, e := range events {
		fold(&b, "BEGIN:VEVENT")
		fold(&b, "UID:"+e.UID)
		fold(&b, "DTSTAMP:"+now.UTC().Format(stamp))
		fold(&b, "DTSTART:"+e.Start.UTC().Format(stamp))
		fold(&b, "DTEND:"+e.End.UTC().Format(stamp))
		fold(&b, "SUMMARY:"+escape.Replace(e.Summary))
		for _, m := range e.Reminders {
			for _, l := range []string{"BEGIN:VALARM", "ACTION:DISPLAY", "DESCRIPTION:" + escape.Replace(e.Summary),
				"TRIGGER:-PT" + strconv.Itoa(int(m)) + "M", "END:VALARM"} {
				fold(&b, l)
			}
		}
		fold(&b, "END:VEVENT")
	}
	fold(&b, "END:VCALENDAR")
	return b.String()
}

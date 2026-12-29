package ical

import (
	"strings"
	"testing"
	"time"
)

func TestWrite(t *testing.T) {
	start := time.Date(2027, 1, 4, 9, 0, 0, 0, time.FixedZone("", -3*3600))
	out := Write("Seriema", start, []Event{{UID: "1@seriema", Start: start, End: start.Add(time.Hour),
		Summary: "Plantão: a, b; c\nd " + strings.Repeat("ã", 80)}})

	for _, want := range []string{"DTSTART:20270104T120000Z\r\n", "DTEND:20270104T130000Z\r\n", `a\, b\; c\nd`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %q", want, out)
		}
	}
	for _, line := range strings.Split(out, "\r\n") {
		if len(line) > 75 {
			t.Errorf("line of %d octets", len(line))
		}
	}
	if unfolded := strings.ReplaceAll(out, "\r\n ", ""); !strings.Contains(unfolded, strings.Repeat("ã", 80)) {
		t.Error("folding broke a character")
	}
}
